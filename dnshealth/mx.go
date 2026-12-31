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
	case dnsbl.OutcomeTimeout, dnsbl.OutcomeError: // includes invalid DNS names from RecordLookup
		logMXLookupFailure(ctx, domain, answer)
		return models.DNSHealthMX{Status: models.MXStatusError}
	case dnsbl.OutcomeNXDomain, dnsbl.OutcomeNoData:
		return models.DNSHealthMX{Status: models.MXStatusNone}
	case dnsbl.OutcomeOK:
		if nullMX(answer.Records) {
			return models.DNSHealthMX{Status: models.MXStatusNullMX}
		}
		records := mxHosts(answer.Records)
		return models.DNSHealthMX{Status: models.MXStatusOK, Records: records}
	default:
		logMXLookupFailure(ctx, domain, answer)
		return models.DNSHealthMX{Status: models.MXStatusError}
	}
}

func logMXLookupFailure(ctx context.Context, domain string, answer dnsbl.MXAnswer) {
	slog.InfoContext(ctx, "MX DNS health check failed.", "domain", domain, "outcome", answer.Outcome, "reason", answer.ErrReason)
}

func nullMX(records []*net.MX) bool {
	if len(records) != 1 {
		return false
	}
	host := strings.TrimSuffix(strings.TrimSpace(records[0].Host), ".")
	return host == "" || host == "."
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
