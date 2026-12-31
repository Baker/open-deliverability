package actions

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"

	"app/dnsbl"
	"app/models"
	"app/services"
)

const (
	seedZenNotePBLSuffix = "|zen:pbl"
	seedZenPBLUserFacing = "Policy list (residential or dynamic IP), not a spam listing. This doesn't affect links."
)

func isZenBlocklistZone(zone string) bool {
	return strings.EqualFold(strings.Trim(strings.TrimSpace(zone), "."), "zen.spamhaus.org")
}

type seedZenCodeClass int

const (
	seedZenUnknown seedZenCodeClass = iota
	seedZenPBL
	seedZenListingSBL
	seedZenListingXBL
	seedZenListingDROP
	seedZenRefusal
)

func seedZenClassifyReturnCode(code string) seedZenCodeClass {
	addr, err := netip.ParseAddr(strings.TrimSpace(code))
	if err != nil || !addr.Is4() {
		return seedZenUnknown
	}
	ip := addr.As4()
	if ip[0] != 127 {
		return seedZenUnknown
	}
	if ip[1] == 255 && ip[2] == 255 {
		return seedZenRefusal
	}
	switch ip[3] {
	case 2, 3:
		return seedZenListingSBL
	case 4, 5, 6, 7:
		return seedZenListingXBL
	case 9:
		return seedZenListingDROP
	case 10, 11:
		return seedZenPBL
	default:
		return seedZenUnknown
	}
}

func seedZenListingPriority(class seedZenCodeClass) int {
	switch class {
	case seedZenListingSBL:
		return 4
	case seedZenListingXBL:
		return 3
	case seedZenListingDROP:
		return 2
	default:
		return 0
	}
}

func seedZenAnalyzeAddrs(addrs []netip.Addr) (listingCode string, hasPBL bool, unknownCode string, refusalCode string) {
	bestPriority := 0
	for _, addr := range addrs {
		class := seedZenClassifyReturnCode(addr.String())
		switch class {
		case seedZenPBL:
			hasPBL = true
		case seedZenListingSBL, seedZenListingXBL, seedZenListingDROP:
			if p := seedZenListingPriority(class); p > bestPriority {
				bestPriority = p
				listingCode = addr.String()
			}
		case seedZenRefusal:
			if refusalCode == "" {
				refusalCode = addr.String()
			}
		case seedZenUnknown:
			if addr.Is4() && addr.As4()[0] == 127 && unknownCode == "" {
				unknownCode = addr.String()
			}
		}
	}
	return listingCode, hasPBL, unknownCode, refusalCode
}

// seedQueryZen performs one timed DNS lookup (query_zone when set) and classifies every A record.
func seedQueryZen(ctx context.Context, resolver dnsbl.Resolver, kind string, list *models.Blocklist, target string) (dnsbl.Result, *string) {
	lookupZone := list.Zone
	if qz := strings.Trim(strings.TrimSpace(queryZoneText(list.QueryZone)), "."); qz != "" {
		lookupZone = qz
	}
	host, err := dnsbl.Host(kind, lookupZone, target)
	if err != nil {
		return dnsbl.Result{Status: dnsbl.Error, Error: "invalid target"}, nil
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	start := time.Now()
	addrs, err := resolver.Lookup(lookupCtx, host)
	duration := time.Since(start)

	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return dnsbl.Result{Status: dnsbl.Clean, Duration: duration}, nil
		}
		out := dnsbl.Result{Status: dnsbl.Error, Duration: duration}
		out.Error = seedZenLookupFailure(err)
		return out, nil
	}

	return seedPrepareZenFromAddrs(addrs, duration)
}

func seedZenLookupFailure(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timed out"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		if dnsErr.IsTimeout {
			return "timed out"
		}
	}
	return "lookup failed"
}

func seedPrepareZenFromAddrs(addrs []netip.Addr, duration time.Duration) (dnsbl.Result, *string) {
	if len(addrs) == 0 {
		return dnsbl.Result{Status: dnsbl.Clean, Duration: duration}, nil
	}

	listing, hasPBL, unknown, refusal := seedZenAnalyzeAddrs(addrs)

	if listing != "" {
		note := seedZenListingStoredNote(listing, hasPBL)
		return dnsbl.Result{Status: dnsbl.Listed, ReturnCode: listing, Duration: duration}, &note
	}
	if refusal != "" {
		return dnsbl.Result{
			Status:     dnsbl.Error,
			ReturnCode: refusal,
			Duration:   duration,
		}, nil
	}
	if unknown != "" {
		var note *string
		if hasPBL {
			n := "zen:pbl"
			note = &n
		}
		return dnsbl.Result{Status: dnsbl.Listed, ReturnCode: unknown, Duration: duration}, note
	}
	if hasPBL {
		pblCode := "127.0.0.10"
		for _, addr := range addrs {
			if seedZenClassifyReturnCode(addr.String()) == seedZenPBL {
				pblCode = addr.String()
				break
			}
		}
		note := "zen:pbl"
		return dnsbl.Result{Status: dnsbl.Clean, ReturnCode: pblCode, Duration: duration}, &note
	}

	code := addrs[0].String()
	return dnsbl.Result{Status: dnsbl.Error, ReturnCode: code, Duration: duration}, nil
}

func seedZenListingStoredNote(listingCode string, pblCompanion bool) string {
	note := seedZenListingMeaning(listingCode)
	if pblCompanion {
		return note + seedZenNotePBLSuffix
	}
	return note
}

func seedZenListingMeaning(code string) string {
	switch seedZenClassifyReturnCode(code) {
	case seedZenListingSBL:
		return "spam source (SBL/CSS)"
	case seedZenListingXBL:
		return "compromised or exploited host (XBL)"
	case seedZenListingDROP:
		return "hijacked network (DROP)"
	default:
		return strings.TrimSpace(code)
	}
}

func seedLinkRowZenHasPBL(row models.SeedLinkListing) bool {
	if row.Blocklist == nil || !isZenBlocklistZone(row.Blocklist.Zone) {
		return false
	}
	if row.Note != nil {
		if *row.Note == "zen:pbl" || strings.Contains(*row.Note, seedZenNotePBLSuffix) {
			return true
		}
	}
	return row.Status == dnsbl.Clean && row.ReturnCode != nil && seedZenClassifyReturnCode(*row.ReturnCode) == seedZenPBL
}

func seedLinkRowCountsAsSpamListing(row models.SeedLinkListing) bool {
	if row.Status != dnsbl.Listed {
		return false
	}
	if row.Blocklist != nil && isZenBlocklistZone(row.Blocklist.Zone) {
		if row.ReturnCode == nil {
			return false
		}
		class := seedZenClassifyReturnCode(*row.ReturnCode)
		switch class {
		case seedZenListingSBL, seedZenListingXBL, seedZenListingDROP:
			return true
		case seedZenUnknown:
			return true
		default:
			return false
		}
	}
	return true
}

type seedLinkListResult struct {
	outcome  dnsbl.Result
	seedNote *string
}

func querySeedLinkLists(ctx context.Context, kind, target string, lists []models.Blocklist) []seedLinkListResult {
	results := make([]seedLinkListResult, len(lists))
	if len(lists) == 0 {
		return results
	}
	resolver := services.From(ctx).DNS
	slots := make(chan struct{}, lookupParallelism)
	var group sync.WaitGroup
	for i := range lists {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			list := lists[i]
			if isZenBlocklistZone(list.Zone) {
				outcome, note := seedQueryZen(ctx, resolver, kind, &list, target)
				results[i] = seedLinkListResult{outcome: outcome, seedNote: note}
				return
			}
			outcome := dnsbl.Query(ctx, resolver, kind, list.Zone, queryZoneText(list.QueryZone), target)
			outcome = normalizeSeedLinkListOutcome(list.Zone, outcome)
			results[i] = seedLinkListResult{outcome: outcome}
		}(i)
	}
	group.Wait()
	return results
}
