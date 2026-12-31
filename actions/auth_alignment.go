package actions

import (
	"fmt"
	"net/mail"
	"strings"

	"golang.org/x/net/idna"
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
	AlignmentUnknown AlignmentMode = "unknown"
)

// SeedDKIMAlignment is one DKIM signature row on the seed test page.
type SeedDKIMAlignment struct {
	Domain             string     `json:"domain"`
	Selector           string     `json:"selector"`
	Valid              bool       `json:"valid"`
	ValidKnown         bool       `json:"valid_known"`
	Failed             bool       `json:"failed"`
	Error              string     `json:"error,omitempty"`
	Aligned            AlignState `json:"aligned"`
	Why                string     `json:"why,omitempty"`
	DomainFromHeader   bool       `json:"domain_from_header,omitempty"`
	SelectorFromHeader bool       `json:"selector_from_header,omitempty"`
}

// SeedSPFAlignment is SPF authentication and alignment with the From domain.
type SeedSPFAlignment struct {
	Result        string     `json:"result"`
	Domain        string     `json:"domain"`
	Authenticated bool       `json:"authenticated"`
	Aligned       AlignState `json:"aligned"`
	Why           string     `json:"why,omitempty"`
}

// SeedAuthenticatedAlignment is shown only when SPF or DKIM both pass and align.
type SeedAuthenticatedAlignment struct {
	SPF  bool `json:"spf"`
	DKIM bool `json:"dkim"`
}

// SeedAuthAlignment diagnoses SPF/DKIM alignment from stored inbound data (no DNS).
type SeedAuthAlignment struct {
	FromDomain         string                      `json:"from_domain"`
	FromDomainUnicode  string                      `json:"from_domain_unicode,omitempty"`
	ComparisonBasis    string                      `json:"comparison_basis"`
	SPFAlignmentMode   AlignmentMode               `json:"spf_alignment_mode"`
	DKIMAlignmentMode  AlignmentMode               `json:"dkim_alignment_mode"`
	SPF                SeedSPFAlignment            `json:"spf"`
	DKIM               []SeedDKIMAlignment         `json:"dkim"`
	AuthenticatedAlign *SeedAuthenticatedAlignment `json:"authenticated_alignment,omitempty"`
	AuthDMARCDisplay   string                      `json:"auth_dmarc_display,omitempty"`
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
	fromDomain, fromUnicode := fromDomainPresentation(fromAddress)
	if fromDomain == "" {
		out.ComparisonBasis = defaultComparisonLabel()
		return out
	}
	out.FromDomain = fromDomain
	out.FromDomainUnicode = fromUnicode

	dmarc := mapValue(auth, "dmarc")
	invalidRecord := dmarcRecordInvalid(dmarc)
	lookupFailed := dmarcLookupFailed(dmarc)
	hasRecord := dmarcHasRecord(dmarc)
	if invalidRecord {
		out.ComparisonBasis = dmarcRecordInvalidLabel()
		out.SPFAlignmentMode = AlignmentUnknown
		out.DKIMAlignmentMode = AlignmentUnknown
	} else if lookupFailed {
		out.ComparisonBasis = dmarcLookupFailedLabel()
		out.SPFAlignmentMode = AlignmentUnknown
		out.DKIMAlignmentMode = AlignmentUnknown
	} else if !hasRecord {
		out.ComparisonBasis = defaultComparisonLabel()
		out.SPFAlignmentMode = AlignmentRelaxed
		out.DKIMAlignmentMode = AlignmentRelaxed
	} else if !dmarcAlignmentTagsRecognized(dmarc) {
		out.ComparisonBasis = dmarcUnrecognizedAlignmentLabel()
		out.SPFAlignmentMode = AlignmentRelaxed
		out.DKIMAlignmentMode = AlignmentRelaxed
	} else {
		out.ComparisonBasis = comparisonBasisLabel(dmarc)
		out.SPFAlignmentMode, out.DKIMAlignmentMode = alignmentModes(dmarc, true)
	}

	out.AuthDMARCDisplay = seedAuthDMARCDisplay(dmarc, invalidRecord, lookupFailed)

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
		if sig.Failed {
			continue
		}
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
	row.Why = spfAlignmentWhy(fromDomain, row, spfMode)
	return row
}

func spfAlignmentWhy(fromDomain string, row SeedSPFAlignment, mode AlignmentMode) string {
	if row.Aligned != AlignNotAligned || row.Domain == "" {
		return ""
	}
	why := fmt.Sprintf(
		"MAIL FROM domain %s does not match From %s. Sign with your own domain, or set a custom return path.",
		row.Domain,
		fromDomain,
	)
	if mode == AlignmentStrict {
		why += " Strict alignment requires an exact match of the From domain."
	}
	return why
}

type dkimSigHeader struct {
	selector string
	domain   string
}

func diagnoseDKIM(fromDomain string, dkim map[string]any, headers map[string][]string, mode AlignmentMode) []SeedDKIMAlignment {
	empty := []SeedDKIMAlignment{}
	if dkim == nil {
		return empty
	}
	list, ok := dkim["details"].([]any)
	if !ok {
		return empty
	}
	headerSigs := orderedDKIMSignatures(headers)
	usedHeader := make([]bool, len(headerSigs))
	byDomain := dkimSelectorsByDomain(headers)
	out := make([]SeedDKIMAlignment, 0, len(list))
	for _, item := range list {
		detail, ok := item.(map[string]any)
		if !ok {
			continue
		}
		valid, validKnown := boolField(detail, "valid")
		errText := strings.TrimSpace(stringField(detail, "error"))
		domain := normalizeDomainHost(stringField(detail, "domain"))
		failed := errText != "" || (validKnown && !valid && stringField(detail, "domain") == "")
		if failed {
			validKnown = true
			valid = false
		}
		aligned := AlignUnknown
		if domain != "" {
			aligned = alignmentBetween(fromDomain, domain, mode)
		}
		out = append(out, SeedDKIMAlignment{
			Domain:     domain,
			Selector:   "unknown",
			Valid:      validKnown && valid,
			ValidKnown: validKnown,
			Failed:     failed,
			Error:      errText,
			Aligned:    aligned,
		})
	}

	for i := range out {
		if out[i].Failed || out[i].Domain == "" {
			continue
		}
		if sel, idx, ok := matchDKIMHeaderForDomain(out[i].Domain, headerSigs, usedHeader); ok {
			out[i].Selector = sel
			usedHeader[idx] = true
		} else if out[i].Selector == "unknown" {
			out[i].Selector = matchDKIMSelector(out[i].Domain, byDomain)
		}
	}

	for i := range out {
		if !out[i].Failed || out[i].Domain == "" {
			continue
		}
		if sel, idx, ok := matchDKIMHeaderForDomain(out[i].Domain, headerSigs, usedHeader); ok {
			out[i].Selector = sel
			out[i].SelectorFromHeader = true
			usedHeader[idx] = true
		} else if out[i].Selector == "unknown" {
			out[i].Selector = matchDKIMSelector(out[i].Domain, byDomain)
		}
	}

	var failedNeedHeader []int
	for i := range out {
		if out[i].Failed && out[i].Domain == "" {
			failedNeedHeader = append(failedNeedHeader, i)
		}
	}
	unused := unusedHeaderIndexes(usedHeader)
	if len(failedNeedHeader) == 1 && len(unused) == 1 {
		i := failedNeedHeader[0]
		h := headerSigs[unused[0]]
		if h.domain != "" {
			out[i].Domain = h.domain
			out[i].DomainFromHeader = true
			out[i].Aligned = alignmentBetween(fromDomain, h.domain, mode)
		}
		if h.selector != "" {
			out[i].Selector = h.selector
			out[i].SelectorFromHeader = true
		}
		usedHeader[unused[0]] = true
	}

	for i := range out {
		out[i].Why = dkimAlignmentWhy(fromDomain, out[i], mode)
	}
	return out
}

func unusedHeaderIndexes(used []bool) []int {
	var out []int
	for i := range used {
		if !used[i] {
			out = append(out, i)
		}
	}
	return out
}

func matchDKIMHeaderForDomain(domain string, headers []dkimSigHeader, used []bool) (selector string, headerIndex int, ok bool) {
	domain = normalizeDomainHost(domain)
	if domain == "" {
		return "", -1, false
	}
	var matches []int
	for i, h := range headers {
		if used[i] || normalizeDomainHost(h.domain) != domain || h.selector == "" {
			continue
		}
		matches = append(matches, i)
	}
	if len(matches) != 1 {
		return "", -1, false
	}
	return headers[matches[0]].selector, matches[0], true
}

func dkimAlignmentWhy(fromDomain string, sig SeedDKIMAlignment, mode AlignmentMode) string {
	if sig.Aligned != AlignNotAligned || sig.Domain == "" {
		return ""
	}
	why := fmt.Sprintf(
		"DKIM signed by %s, which doesn't match From %s. Sign with your From domain, or use a DKIM key for that domain.",
		sig.Domain,
		fromDomain,
	)
	if mode == AlignmentStrict {
		why += " Strict alignment requires an exact match of the From domain."
	}
	return why
}

func alignmentBetween(fromDomain, otherDomain string, mode AlignmentMode) AlignState {
	if mode == AlignmentUnknown {
		return AlignUnknown
	}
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

func dmarcLookupFailed(dmarc map[string]any) bool {
	if dmarc == nil {
		return false
	}
	if dmarcRecordFoundAnywhere(dmarc) {
		return false
	}
	result := strings.ToLower(strings.TrimSpace(stringField(dmarc, "result")))
	if result == "pass" || result == "fail" {
		return false
	}
	if result == "temperror" || result == "permerror" {
		return true
	}
	if dmarcErrorLookupFailed(stringField(dmarc, "error")) {
		return true
	}
	return dmarcDetailErrorsCount(dmarc)
}

func dmarcDetailErrorsCount(dmarc map[string]any) bool {
	result := strings.ToLower(strings.TrimSpace(stringField(dmarc, "result")))
	if result == "pass" || result == "fail" {
		return false
	}
	details, ok := dmarc["details"].([]any)
	if !ok {
		return false
	}
	for _, item := range details {
		detail, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if dmarcErrorLookupFailed(stringField(detail, "error")) {
			return true
		}
	}
	return false
}

func dmarcErrorLookupFailed(err string) bool {
	err = strings.TrimSpace(err)
	if err == "" || isDMARCNotFoundError(err) || isDMARCRecordInvalidError(err) {
		return false
	}
	return true
}

func dmarcRecordInvalid(dmarc map[string]any) bool {
	if dmarc == nil {
		return false
	}
	if isDMARCRecordInvalidError(stringField(dmarc, "error")) {
		return true
	}
	details, ok := dmarc["details"].([]any)
	if !ok {
		return false
	}
	for _, item := range details {
		detail, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if isDMARCRecordInvalidError(stringField(detail, "error")) {
			return true
		}
	}
	return false
}

// isDMARCRecordInvalidError matches go-msgauth DMARC parse errors (record present but unusable).
func isDMARCRecordInvalidError(err string) bool {
	err = strings.TrimSpace(err)
	if err == "" {
		return false
	}
	for _, exact := range dmarcGoMsgauthInvalidErrors() {
		if err == exact {
			return true
		}
	}
	for _, prefix := range dmarcGoMsgauthInvalidErrorPrefixes() {
		if strings.HasPrefix(err, prefix) {
			return true
		}
	}
	return false
}

func dmarcGoMsgauthInvalidErrors() []string {
	return []string{
		"dmarc: unsupported DMARC version",
		"dmarc: record is missing a 'p' parameter",
		"record is missing a 'p' parameter",
		"dmarc: invalid policy for parameter 'p'",
		"dmarc: invalid policy for parameter 'sp'",
		"dmarc: invalid alignment mode for parameter 'adkim'",
		"dmarc: invalid alignment mode for parameter 'aspf'",
		"dmarc: invalid parameter 'rf'",
		"dmarc: invalid failure option in parameter 'fo'",
		"dmarc: malformed params",
	}
}

func dmarcGoMsgauthInvalidErrorPrefixes() []string {
	return []string{
		"dmarc: invalid parameter 'pct':",
		"dmarc: invalid parameter 'ri':",
	}
}

func seedAuthDMARCDisplay(dmarc map[string]any, invalidRecord, lookupFailed bool) string {
	if lookupFailed {
		return "lookup failed"
	}
	if invalidRecord {
		return "invalid"
	}
	if dmarc == nil {
		return ""
	}
	if r := strings.TrimSpace(stringField(dmarc, "result")); r != "" {
		return r
	}
	return ""
}

func dmarcRecordFoundAnywhere(dmarc map[string]any) bool {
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

// isDMARCNotFoundError matches Inbound Parse's benign DMARC lookup error phrases only.
func isDMARCNotFoundError(err string) bool {
	err = strings.ToLower(strings.TrimSpace(err))
	if err == "" {
		return false
	}
	for _, phrase := range []string{
		"not found",
		"no policy found",
		"no such host",
		"nxdomain",
		"no data",
	} {
		if strings.Contains(err, phrase) {
			return true
		}
	}
	return false
}

func dmarcHasRecord(dmarc map[string]any) bool {
	if dmarc == nil || dmarcLookupFailed(dmarc) {
		return false
	}
	return dmarcRecordFoundAnywhere(dmarc)
}

func comparisonBasisLabel(dmarc map[string]any) string {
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
	return "No DMARC record found, so relaxed alignment (organizational domain) is used."
}

func dmarcUnrecognizedAlignmentLabel() string {
	return "DMARC record found, alignment setting not recognized, so relaxed alignment is used."
}

func dmarcLookupFailedLabel() string {
	return "DMARC lookup failed, alignment mode unknown"
}

func dmarcRecordInvalidLabel() string {
	return "DMARC record is invalid, alignment mode unknown"
}

func fromDomainPresentation(address string) (canonical, unicodeLabel string) {
	raw := domainFromAddress(address)
	if raw == "" {
		return "", ""
	}
	ascii, err := idna.ToASCII(raw)
	if err != nil {
		return raw, ""
	}
	canonical = strings.Trim(strings.ToLower(ascii), ".")
	uni, err := idna.ToUnicode(canonical)
	if err != nil {
		return canonical, ""
	}
	uni = strings.Trim(uni, ".")
	if !strings.EqualFold(uni, canonical) {
		unicodeLabel = uni
	}
	return canonical, unicodeLabel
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

func orderedDKIMSignatures(headers map[string][]string) []dkimSigHeader {
	var out []dkimSigHeader
	if headers == nil {
		return out
	}
	for key, values := range headers {
		if !strings.EqualFold(key, "DKIM-Signature") {
			continue
		}
		for _, value := range values {
			selector, domain := parseDKIMSignatureTags(value)
			out = append(out, dkimSigHeader{
				selector: selector,
				domain:   normalizeDomainHost(domain),
			})
		}
	}
	return out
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
