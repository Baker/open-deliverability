package dnshealth

import (
	"context"
	"log/slog"
	"net"
	"net/netip"
	"sort"
	"strings"

	"app/dnsbl"
	"app/models"
)

func CheckMX(ctx context.Context, lookup dnsbl.RecordLookup, domain string) models.DNSHealthMX {
	answer := lookup.LookupMX(ctx, domain)
	switch answer.Outcome {
	case dnsbl.OutcomeTimeout, dnsbl.OutcomeError:
		logMXLookupFailure(ctx, domain, answer)
		return models.DNSHealthMX{Status: models.MXStatusError}
	case dnsbl.OutcomeNXDomain:
		return models.DNSHealthMX{Status: models.MXStatusNone, Reason: models.MXNoneReasonNXDomain}
	case dnsbl.OutcomeNoData:
		fallback := mailFallback(ctx, lookup, domain)
		return models.DNSHealthMX{
			Status:   models.MXStatusNone,
			Reason:   models.MXNoneReasonNoData,
			Fallback: &fallback,
		}
	case dnsbl.OutcomeOK:
		return classifyMXRecords(answer.Records)
	default:
		logMXLookupFailure(ctx, domain, answer)
		return models.DNSHealthMX{Status: models.MXStatusError}
	}
}

func logMXLookupFailure(ctx context.Context, domain string, answer dnsbl.MXAnswer) {
	slog.InfoContext(ctx, "MX DNS health check failed.", "domain", domain, "outcome", answer.Outcome, "reason", answer.ErrReason)
}

func logMailFallbackFailure(ctx context.Context, domain string, a dnsbl.AAnswer, aaaa dnsbl.AAAAAnswer) {
	slog.InfoContext(ctx, "MX no-data fallback check failed.",
		"domain", domain,
		"a_outcome", a.Outcome, "a_reason", a.ErrReason,
		"aaaa_outcome", aaaa.Outcome, "aaaa_reason", aaaa.ErrReason,
	)
}

func classifyMXRecords(records []*net.MX) models.DNSHealthMX {
	var nullish, real int
	invalidNull := false
	for _, mx := range records {
		if isNullMXHost(mx.Host) {
			nullish++
			if mx.Pref != 0 {
				invalidNull = true
			}
		} else {
			real++
		}
	}
	if nullish > 0 && real > 0 {
		return models.DNSHealthMX{Status: models.MXStatusError, Reason: models.MXErrorReasonMixedNullMX}
	}
	if invalidNull || nullish > 1 {
		return models.DNSHealthMX{Status: models.MXStatusError, Reason: models.MXErrorReasonInvalidNullMX}
	}
	if nullish == 1 {
		return models.DNSHealthMX{Status: models.MXStatusNullMX}
	}
	hosts := mxHosts(records)
	if len(hosts) == 0 {
		return models.DNSHealthMX{Status: models.MXStatusError}
	}
	for _, h := range hosts {
		if h.Host == "" {
			return models.DNSHealthMX{Status: models.MXStatusError, Reason: models.MXErrorReasonInvalidNullMX}
		}
	}
	return models.DNSHealthMX{Status: models.MXStatusOK, Records: hosts}
}

func isNullMXHost(host string) bool {
	host = strings.TrimSuffix(strings.TrimSpace(host), ".")
	return host == "" || host == "."
}

func mailFallback(ctx context.Context, lookup dnsbl.RecordLookup, domain string) models.DNSHealthMXFallback {
	a := lookup.LookupA(ctx, domain)
	aaaa := lookup.LookupAAAA(ctx, domain)
	fb := models.DNSHealthMXFallback{
		A:    fallbackFamilyFromA(a),
		AAAA: fallbackFamilyFromAAAA(aaaa),
	}
	if fb.A.State == models.FallbackFamilyUnchecked || fb.AAAA.State == models.FallbackFamilyUnchecked {
		logMailFallbackFailure(ctx, domain, a, aaaa)
	}
	return fb
}

func fallbackFamilyFromA(a dnsbl.AAnswer) models.DNSHealthMXFallbackFamily {
	if a.IsOK() && len(a.Addrs) > 0 {
		return models.DNSHealthMXFallbackFamily{
			State: models.FallbackFamilyPresent,
			Addrs: addrStrings(a.Addrs),
		}
	}
	if recordLookupAbsent(a) {
		return models.DNSHealthMXFallbackFamily{State: models.FallbackFamilyAbsent}
	}
	return models.DNSHealthMXFallbackFamily{State: models.FallbackFamilyUnchecked}
}

func fallbackFamilyFromAAAA(a dnsbl.AAAAAnswer) models.DNSHealthMXFallbackFamily {
	if a.IsOK() && len(a.Addrs) > 0 {
		return models.DNSHealthMXFallbackFamily{
			State: models.FallbackFamilyPresent,
			Addrs: addrStrings(a.Addrs),
		}
	}
	if recordLookupAbsent6(a) {
		return models.DNSHealthMXFallbackFamily{State: models.FallbackFamilyAbsent}
	}
	return models.DNSHealthMXFallbackFamily{State: models.FallbackFamilyUnchecked}
}

func addrStrings(addrs []netip.Addr) []string {
	if len(addrs) == 0 {
		return nil
	}
	out := make([]string, len(addrs))
	for i, addr := range addrs {
		out[i] = addr.String()
	}
	return out
}

func recordLookupAbsent(a dnsbl.AAnswer) bool {
	if a.IsNXDomain() || a.IsNoData() {
		return true
	}
	return a.IsOK() && len(a.Addrs) == 0
}

func recordLookupAbsent6(a dnsbl.AAAAAnswer) bool {
	if a.IsNXDomain() || a.IsNoData() {
		return true
	}
	return a.IsOK() && len(a.Addrs) == 0
}

func mxHosts(records []*net.MX) []models.DNSHealthMXHost {
	out := make([]models.DNSHealthMXHost, 0, len(records))
	for _, mx := range records {
		out = append(out, models.DNSHealthMXHost{
			Host:     strings.TrimSuffix(strings.TrimSpace(mx.Host), "."),
			Priority: mx.Pref,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority < out[j].Priority
		}
		return out[i].Host < out[j].Host
	})
	return out
}
