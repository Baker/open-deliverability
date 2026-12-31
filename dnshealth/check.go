package dnshealth

import (
	"context"

	"app/dnsbl"
	"app/models"
)

func Check(ctx context.Context, lookup dnsbl.RecordLookup, domain string) models.DNSHealthChecks {
	return models.DNSHealthChecks{
		MX:    CheckMX(ctx, lookup, domain),
		SPF:   CheckSPF(ctx, lookup, domain),
		DMARC: CheckDMARC(ctx, lookup, domain),
	}
}
