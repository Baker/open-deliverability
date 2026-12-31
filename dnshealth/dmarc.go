package dnshealth

import (
	"context"
	"log/slog"
	"strings"

	"golang.org/x/net/publicsuffix"

	"app/dnsbl"
	"app/models"

	"github.com/emersion/go-msgauth/dmarc"
)

const dmarcVersionPrefix = "v=DMARC1"

func CheckDMARC(ctx context.Context, lookup dnsbl.RecordLookup, domain string) models.DNSHealthDMARC {
	domain = strings.TrimSuffix(strings.TrimSpace(domain), ".")
	if domain == "" {
		return models.DNSHealthDMARC{Status: models.DMARCStatusError, Reason: models.DMARCErrorReasonLookup}
	}

	status := evaluateDMARCAt(ctx, lookup, domain)
	if status.Status == models.DMARCStatusError {
		return status
	}
	if status.Status != models.DMARCStatusMissing {
		status.LookupHost = domain
		status.LookupSource = models.DMARCSourceMonitored
		return status
	}

	org, ok := organizationalDomain(domain)
	if !ok || strings.EqualFold(org, domain) {
		status.LookupHost = domain
		status.LookupSource = models.DMARCSourceMonitored
		return status
	}

	orgStatus := evaluateDMARCAt(ctx, lookup, org)
	if orgStatus.Status == models.DMARCStatusError {
		return orgStatus
	}
	if orgStatus.Status == models.DMARCStatusMissing {
		orgStatus.LookupHost = domain
		orgStatus.LookupSource = models.DMARCSourceMonitored
		return orgStatus
	}
	orgStatus.LookupHost = org
	orgStatus.LookupSource = models.DMARCSourceOrganizational
	return orgStatus
}

func organizationalDomain(domain string) (string, bool) {
	org, err := publicsuffix.EffectiveTLDPlusOne(strings.ToLower(domain))
	if err != nil || org == "" {
		return "", false
	}
	return org, true
}

func dmarcLookupName(domain string) string {
	return "_dmarc." + strings.TrimSuffix(strings.TrimSpace(domain), ".")
}

func evaluateDMARCAt(ctx context.Context, lookup dnsbl.RecordLookup, domain string) models.DNSHealthDMARC {
	qname := dmarcLookupName(domain)
	txt := lookup.LookupTXT(ctx, qname)
	if txt.Outcome == dnsbl.OutcomeTimeout {
		logDMARCLookupFailure(ctx, qname, txt)
		return models.DNSHealthDMARC{Status: models.DMARCStatusError, Reason: models.DMARCErrorReasonTimeout}
	}
	if txt.Outcome == dnsbl.OutcomeError {
		logDMARCLookupFailure(ctx, qname, txt)
		return models.DNSHealthDMARC{Status: models.DMARCStatusError, Reason: models.DMARCErrorReasonLookup}
	}
	if txt.Outcome == dnsbl.OutcomeNXDomain || txt.Outcome == dnsbl.OutcomeNoData {
		return models.DNSHealthDMARC{Status: models.DMARCStatusMissing}
	}

	records := dmarcRecordsFromTXT(txt.Records)
	if len(records) == 0 {
		return models.DNSHealthDMARC{Status: models.DMARCStatusMissing}
	}
	if len(records) > 1 {
		return models.DNSHealthDMARC{
			Status:      models.DMARCStatusMultiple,
			Record:      records[0],
			RecordCount: len(records),
		}
	}

	record := records[0]
	rec, reason := ParseDMARCRecord(record)
	if reason != "" {
		return models.DNSHealthDMARC{
			Status: models.DMARCStatusInvalid,
			Reason: reason,
			Record: record,
		}
	}

	parsed, warnings := dmarcParsedFromRecord(rec)
	status := dmarcStatusFromPolicy(rec.Policy)
	return models.DNSHealthDMARC{
		Status:   status,
		Record:   record,
		Parsed:   parsed,
		Warnings: warnings,
	}
}

func dmarcRecordsFromTXT(txts []string) []string {
	var out []string
	for _, raw := range txts {
		s := strings.TrimSpace(raw)
		if len(s) >= len(dmarcVersionPrefix) && strings.EqualFold(s[:len(dmarcVersionPrefix)], dmarcVersionPrefix) {
			out = append(out, s)
		}
	}
	return out
}

func dmarcParsedFromRecord(rec *dmarc.Record) (*models.DNSHealthDMARCParsed, []string) {
	if rec == nil {
		return nil, nil
	}
	pct := 100
	pctDefault := true
	if rec.Percent != nil {
		pct = *rec.Percent
		pctDefault = false
	}
	parsed := &models.DNSHealthDMARCParsed{
		P:          string(rec.Policy),
		Pct:        pct,
		PctDefault: pctDefault,
		Adkim:      string(rec.DKIMAlignment),
		Aspf:       string(rec.SPFAlignment),
		Rua:        append([]string(nil), rec.ReportURIAggregate...),
	}
	var warnings []string
	if rec.SubdomainPolicy != "" {
		parsed.SP = string(rec.SubdomainPolicy)
	} else {
		parsed.SPDefault = true
	}
	if !pctDefault && pct < 100 {
		warnings = append(warnings, models.DMARCWarnPartialPct)
	}
	if rec.SubdomainPolicy != "" && policyWeaker(rec.SubdomainPolicy, rec.Policy) {
		warnings = append(warnings, models.DMARCWarnWeakSubdomainPolicy)
	}
	return parsed, warnings
}

func policyWeaker(sp, p dmarc.Policy) bool {
	return policyRank(sp) < policyRank(p)
}

func policyRank(p dmarc.Policy) int {
	switch p {
	case dmarc.PolicyReject:
		return 3
	case dmarc.PolicyQuarantine:
		return 2
	case dmarc.PolicyNone:
		return 1
	default:
		return 0
	}
}

func dmarcStatusFromPolicy(p dmarc.Policy) string {
	switch p {
	case dmarc.PolicyQuarantine, dmarc.PolicyReject:
		return models.DMARCStatusOK
	case dmarc.PolicyNone:
		return models.DMARCStatusNone
	default:
		return models.DMARCStatusInvalid
	}
}

func logDMARCLookupFailure(ctx context.Context, qname string, answer dnsbl.TXTAnswer) {
	slog.WarnContext(ctx, "dns health dmarc lookup failed",
		"qname", qname,
		"outcome", answer.Outcome,
		"err", answer.Err,
	)
}
