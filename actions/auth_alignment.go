package actions

import (
	"net/mail"
	"strings"
)

// AlignState is whether an identifier aligns with the From domain for DMARC purposes.
type AlignState string

const (
	AlignAligned    AlignState = "aligned"
	AlignNotAligned AlignState = "not_aligned"
	AlignUnknown    AlignState = "unknown"
)

// AlignmentMode is relaxed (organizational domain) or strict (exact host).
type AlignmentMode string

const (
	AlignmentRelaxed AlignmentMode = "relaxed"
	AlignmentStrict  AlignmentMode = "strict"
)

// SeedDKIMAlignment is one DKIM signature row on the seed test page.
type SeedDKIMAlignment struct {
	Domain     string     `json:"domain"`
	Selector   string     `json:"selector"`
	Valid      bool       `json:"valid"`
	ValidKnown bool       `json:"valid_known"`
	Aligned    AlignState `json:"aligned"`
}

// SeedSPFAlignment is SPF authentication and alignment with the From domain.
type SeedSPFAlignment struct {
	Result        string     `json:"result"`
	Domain        string     `json:"domain"`
	Authenticated bool       `json:"authenticated"`
	Aligned       AlignState `json:"aligned"`
}

// SeedAuthenticatedAlignment is shown only when SPF or DKIM both pass and align.
type SeedAuthenticatedAlignment struct {
	SPF  bool `json:"spf"`
	DKIM bool `json:"dkim"`
}

// SeedAuthAlignment diagnoses SPF/DKIM alignment from stored inbound data (no DNS).
type SeedAuthAlignment struct {
	FromDomain         string                      `json:"from_domain"`
	ComparisonBasis    string                      `json:"comparison_basis"`
	SPFAlignmentMode   AlignmentMode               `json:"spf_alignment_mode"`
	DKIMAlignmentMode  AlignmentMode               `json:"dkim_alignment_mode"`
	SPF                SeedSPFAlignment            `json:"spf"`
	DKIM               []SeedDKIMAlignment         `json:"dkim"`
	AuthenticatedAlign *SeedAuthenticatedAlignment `json:"authenticated_alignment,omitempty"`
}

// DiagnoseSeedAuthAlignment derives alignment from the From address, stored auth results, and headers.
func DiagnoseSeedAuthAlignment(fromAddress string, auth map[string]any, headers map[string][]string) SeedAuthAlignment {
	out := SeedAuthAlignment{
		SPFAlignmentMode:  AlignmentRelaxed,
		DKIMAlignmentMode: AlignmentRelaxed,
		SPF: SeedSPFAlignment{
			Result:  "unknown",
			Aligned: AlignUnknown,
		},
		DKIM: []SeedDKIMAlignment{},
	}
	fromDomain := domainFromAddress(fromAddress)
	if fromDomain == "" {
		out.ComparisonBasis = defaultComparisonLabel()
		return out
	}
	out.FromDomain = fromDomain

	dmarc := mapValue(auth, "dmarc")
	hasRecord := dmarcHasRecord(dmarc)
	out.ComparisonBasis = comparisonBasisLabel(hasRecord, dmarc)
	out.SPFAlignmentMode, out.DKIMAlignmentMode = alignmentModes(dmarc, hasRecord)

	out.SPF = diagnoseSPF(fromDomain, mapValue(auth, "spf"), dmarc, out.SPFAlignmentMode)
	out.DKIM = diagnoseDKIM(fromDomain, mapValue(auth, "dkim"), headers, out.DKIMAlignmentMode)
	if out.DKIM == nil {
		out.DKIM = []SeedDKIMAlignment{}
	}

	if summary := authenticatedSummary(out.SPF, out.DKIM); summary != nil {
		out.AuthenticatedAlign = summary
	}
	return out
}

func authenticatedSummary(spf SeedSPFAlignment, dkim []SeedDKIMAlignment) *SeedAuthenticatedAlignment {
	spfOK := spf.Authenticated && spf.Aligned == AlignAligned
	dkimOK := false
	for _, sig := range dkim {
		if sig.ValidKnown && sig.Valid && sig.Aligned == AlignAligned {
			dkimOK = true
			break
		}
	}
	if !spfOK && !dkimOK {
		return nil
	}
	return &SeedAuthenticatedAlignment{SPF: spfOK, DKIM: dkimOK}
}

func diagnoseSPF(fromDomain string, spf, dmarc map[string]any, spfMode AlignmentMode) SeedSPFAlignment {
	row := SeedSPFAlignment{Result: "unknown", Aligned: AlignUnknown}
	if spf == nil {
		return row
	}
	result := strings.ToLower(strings.TrimSpace(stringField(spf, "result")))
	if result == "" {
		return row
	}
	row.Result = result
	row.Authenticated = result == "pass"
	spfDomain := stringField(dmarc, "spf_domain")
	if spfDomain == "" {
		spfDomain = domainFromAddress(stringField(spf, "sender"))
	}
	if spfDomain == "" {
		return row
	}
	row.Domain = normalizeDomainHost(spfDomain)
	row.Aligned = alignmentBetween(fromDomain, row.Domain, spfMode)
	return row
}

func diagnoseDKIM(fromDomain string, dkim map[string]any, headers map[string][]string, mode AlignmentMode) []SeedDKIMAlignment {
	empty := []SeedDKIMAlignment{}
	if dkim == nil {
		return empty
	}
	details := dkim["details"]
	list, ok := details.([]any)
	if !ok {
		return empty
	}
	selectors := dkimSelectorsByDomain(headers)
	out := make([]SeedDKIMAlignment, 0, len(list))
	for _, item := range list {
		detail, ok := item.(map[string]any)
		if !ok {
			continue
		}
		domain := normalizeDomainHost(stringField(detail, "domain"))
		if domain == "" {
			continue
		}
		valid, validKnown := boolField(detail, "valid")
		sig := SeedDKIMAlignment{
			Domain:     domain,
			Selector:   matchDKIMSelector(domain, selectors),
			Valid:      validKnown && valid,
			ValidKnown: validKnown,
			Aligned:    alignmentBetween(fromDomain, domain, mode),
		}
		out = append(out, sig)
	}
	return out
}

func alignmentBetween(fromDomain, otherDomain string, mode AlignmentMode) AlignState {
	fromDomain = normalizeDomainHost(fromDomain)
	otherDomain = normalizeDomainHost(otherDomain)
	if fromDomain == "" || otherDomain == "" {
		return AlignUnknown
	}
	if mode == AlignmentStrict {
		if fromDomain == otherDomain {
			return AlignAligned
		}
		return AlignNotAligned
	}
	fromOrg, errFrom := OrganizationalDomain(fromDomain)
	otherOrg, errOther := OrganizationalDomain(otherDomain)
	if errFrom != nil || errOther != nil {
		return AlignUnknown
	}
	if fromOrg == otherOrg {
		return AlignAligned
	}
	return AlignNotAligned
}

func alignmentModes(dmarc map[string]any, hasRecord bool) (spfMode, dkimMode AlignmentMode) {
	spfMode, dkimMode = AlignmentRelaxed, AlignmentRelaxed
	if !hasRecord {
		return spfMode, dkimMode
	}
	return parseAlignmentMode(stringField(dmarc, "spf_alignment")),
		parseAlignmentMode(stringField(dmarc, "dkim_alignment"))
}

func parseAlignmentMode(tag string) AlignmentMode {
	if strings.EqualFold(strings.TrimSpace(tag), "s") {
		return AlignmentStrict
	}
	return AlignmentRelaxed
}

func dmarcHasRecord(dmarc map[string]any) bool {
	if dmarc == nil {
		return false
	}
	if policy := strings.TrimSpace(stringField(dmarc, "policy")); policy != "" {
		return true
	}
	if details, ok := dmarc["details"].([]any); ok {
		for _, item := range details {
			detail, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if found, ok := detail["record_found"].(bool); ok && found {
				return true
			}
		}
	}
	return false
}

func comparisonBasisLabel(hasRecord bool, dmarc map[string]any) string {
	if !hasRecord || !dmarcAlignmentTagsRecognized(dmarc) {
		return defaultComparisonLabel()
	}
	spf, dkim := alignmentModes(dmarc, true)
	return "DMARC policy (SPF " + string(spf) + ", DKIM " + string(dkim) + ")"
}

func dmarcAlignmentTagsRecognized(dmarc map[string]any) bool {
	if dmarc == nil {
		return false
	}
	for _, key := range []string{"spf_alignment", "dkim_alignment"} {
		tag := strings.TrimSpace(strings.ToLower(stringField(dmarc, key)))
		if tag == "" {
			continue
		}
		if tag != "r" && tag != "s" {
			return false
		}
	}
	return true
}

func defaultComparisonLabel() string {
	return "Default comparison (relaxed)"
}

func domainFromAddress(address string) string {
	address = strings.TrimSpace(address)
	if address == "" {
		return ""
	}
	parsed, err := mail.ParseAddress(address)
	if err != nil {
		if at := strings.LastIndex(address, "@"); at >= 0 {
			return normalizeDomainHost(address[at+1:])
		}
		return ""
	}
	return normalizeDomainHost(parsed.Address)
}

func mapValue(auth map[string]any, key string) map[string]any {
	if auth == nil {
		return nil
	}
	raw, ok := auth[key]
	if !ok || raw == nil {
		return nil
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	return m
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	raw, ok := m[key]
	if !ok || raw == nil {
		return ""
	}
	switch v := raw.(type) {
	case string:
		return v
	default:
		return ""
	}
}

func boolField(m map[string]any, key string) (bool, bool) {
	if m == nil {
		return false, false
	}
	raw, ok := m[key]
	if !ok {
		return false, false
	}
	b, ok := raw.(bool)
	return b, ok
}

func dkimSelectorsByDomain(headers map[string][]string) map[string][]string {
	out := map[string][]string{}
	if headers == nil {
		return out
	}
	for key, values := range headers {
		if !strings.EqualFold(key, "DKIM-Signature") {
			continue
		}
		for _, value := range values {
			selector, domain := parseDKIMSignatureTags(value)
			domain = normalizeDomainHost(domain)
			if domain == "" {
				continue
			}
			out[domain] = append(out[domain], selector)
		}
	}
	return out
}

func parseDKIMSignatureTags(sig string) (selector, domain string) {
	for _, part := range strings.Split(sig, ";") {
		part = strings.TrimSpace(part)
		lower := strings.ToLower(part)
		if strings.HasPrefix(lower, "s=") {
			selector = strings.TrimSpace(part[2:])
		}
		if strings.HasPrefix(lower, "d=") {
			domain = strings.TrimSpace(part[2:])
		}
	}
	return selector, domain
}

func matchDKIMSelector(domain string, byDomain map[string][]string) string {
	domain = normalizeDomainHost(domain)
	selectors := byDomain[domain]
	if len(selectors) == 0 {
		return "unknown"
	}
	seen := map[string]struct{}{}
	for _, s := range selectors {
		if s == "" {
			continue
		}
		seen[s] = struct{}{}
	}
	if len(seen) != 1 {
		return "unknown"
	}
	for s := range seen {
		return s
	}
	return "unknown"
}
