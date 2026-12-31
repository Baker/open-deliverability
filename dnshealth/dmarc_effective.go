package dnshealth

import (
	"strings"

	"app/models"

	"github.com/emersion/go-msgauth/dmarc"
)

func finalizeDMARCForMonitored(monitored string, result models.DNSHealthDMARC) models.DNSHealthDMARC {
	if result.Parsed == nil {
		return result
	}
	monitored = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(monitored), "."))
	if monitored == "" {
		return result
	}
	if result.LookupSource == models.DMARCSourceOrganizational && result.LookupHost != "" {
		org := strings.ToLower(strings.TrimSuffix(result.LookupHost, "."))
		if monitored != org && strings.HasSuffix(monitored, "."+org) {
			applySubdomainOrgEffective(result.Parsed)
			result.Status = dmarcStatusFromEffectivePolicy(result.Parsed.EffectiveP, true)
			return result
		}
	}
	result.Parsed.EffectiveP = result.Parsed.P
	result.Parsed.EffectiveFrom = "p"
	result.Status = dmarcStatusFromEffectivePolicy(result.Parsed.EffectiveP, false)
	return result
}

func applySubdomainOrgEffective(parsed *models.DNSHealthDMARCParsed) {
	parsed.AppliesToSubdomain = true
	effective := parsed.P
	from := "p"
	if !parsed.SPDefault {
		effective = parsed.SP
		from = "sp"
	}
	parsed.EffectiveP = effective
	parsed.EffectiveFrom = from
}

func dmarcStatusFromEffectivePolicy(policy string, subdomainContext bool) string {
	switch strings.ToLower(policy) {
	case "reject", "quarantine":
		return models.DMARCStatusOK
	case "none":
		if subdomainContext {
			return models.DMARCStatusSubdomainNotEnforced
		}
		return models.DMARCStatusNone
	default:
		return models.DMARCStatusInvalid
	}
}

func dmarcNPNote(raw string) string {
	raw = strings.ToLower(raw)
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		name, val, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		if strings.TrimSpace(name) == "np" {
			val = strings.TrimSpace(val)
			if val != "" {
				return "Non-existent subdomains of the organizational domain use np=" + val + "."
			}
		}
	}
	return ""
}

func dmarcTagPresent(raw, tag string) bool {
	tag = strings.ToLower(tag)
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		name, _, ok := strings.Cut(part, "=")
		if ok && strings.EqualFold(strings.TrimSpace(name), tag) {
			return true
		}
	}
	return false
}

func dmarcParsedFromRecord(rec *dmarc.Record, raw string) (*models.DNSHealthDMARCParsed, []string) {
	if rec == nil {
		return nil, nil
	}
	pct := 100
	pctDefault := true
	if rec.Percent != nil {
		pct = *rec.Percent
		pctDefault = false
	}
	adkim := string(rec.DKIMAlignment)
	aspf := string(rec.SPFAlignment)
	adkimDefault := !dmarcTagPresent(raw, "adkim")
	aspfDefault := !dmarcTagPresent(raw, "aspf")
	if adkimDefault && adkim == "" {
		adkim = "r"
	}
	if aspfDefault && aspf == "" {
		aspf = "r"
	}
	pImplicit := !dmarcTagPresent(raw, "p")
	parsed := &models.DNSHealthDMARCParsed{
		P:            string(rec.Policy),
		PImplicit:    pImplicit,
		Pct:          pct,
		PctDefault:   pctDefault,
		Adkim:        adkim,
		AdkimDefault: adkimDefault,
		Aspf:         aspf,
		AspfDefault:  aspfDefault,
		Rua:          append([]string(nil), rec.ReportURIAggregate...),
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
