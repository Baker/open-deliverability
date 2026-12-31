package actions

import (
	"context"
	"net/netip"
	"strings"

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
		return seedZenUnknown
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

func seedZenClassifyAddrs(addrs []netip.Addr) (listingCode string, hasPBL bool) {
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
		}
	}
	return listingCode, hasPBL
}

func seedZenLookupAddrs(ctx context.Context, kind, zone, target string) []netip.Addr {
	host, err := dnsbl.Host(kind, zone, target)
	if err != nil {
		return nil
	}
	addrs, err := services.From(ctx).DNS.Lookup(ctx, host)
	if err != nil {
		return nil
	}
	return addrs
}

func seedPrepareZenFromAddrs(outcome dnsbl.Result, addrs []netip.Addr) (dnsbl.Result, *string) {
	if outcome.Status == dnsbl.Error {
		return outcome, nil
	}
	listing, hasPBL := seedZenClassifyAddrs(addrs)
	if listing == "" && !hasPBL && outcome.Status == dnsbl.Listed {
		switch seedZenClassifyReturnCode(outcome.ReturnCode) {
		case seedZenPBL:
			hasPBL = true
		case seedZenListingSBL, seedZenListingXBL, seedZenListingDROP:
			listing = outcome.ReturnCode
		}
	}
	if listing == "" && !hasPBL {
		return dnsbl.Result{Status: dnsbl.Clean, Duration: outcome.Duration}, nil
	}
	if listing != "" {
		note := seedZenListingStoredNote(listing, hasPBL)
		return dnsbl.Result{Status: dnsbl.Listed, ReturnCode: listing, Duration: outcome.Duration}, &note
	}
	pblCode := "127.0.0.10"
	for _, addr := range addrs {
		if seedZenClassifyReturnCode(addr.String()) == seedZenPBL {
			pblCode = addr.String()
			break
		}
	}
	note := "zen:pbl"
	return dnsbl.Result{Status: dnsbl.Clean, ReturnCode: pblCode, Duration: outcome.Duration}, &note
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
		return class == seedZenListingSBL || class == seedZenListingXBL || class == seedZenListingDROP
	}
	return true
}
