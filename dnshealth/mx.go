package dnshealth

import (
	"context"
	"log/slog"
	"net"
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
		kind, addr := mailFallback(ctx, lookup, domain)
		return models.DNSHealthMX{
			Status:       models.MXStatusNone,
			Reason:       models.MXNoneReasonNoData,
			FallbackKind: kind,
			FallbackAddr: addr,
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

func mailFallback(ctx context.Context, lookup dnsbl.RecordLookup, domain string) (kind, addr string) {
	a := lookup.LookupA(ctx, domain)
	if a.IsOK() && len(a.Addrs) > 0 {
		return models.MXFallbackA, a.Addrs[0].String()
	}
	aaaa := lookup.LookupAAAA(ctx, domain)
	if aaaa.IsOK() && len(aaaa.Addrs) > 0 {
		return models.MXFallbackAAAA, aaaa.Addrs[0].String()
	}
	return models.MXFallbackNone, ""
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
