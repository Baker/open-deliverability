package actions

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	UnsubscribeStatusPass        = "pass"
	UnsubscribeStatusWarning     = "warning"
	UnsubscribeStatusNotRecorded = "not_recorded"
	UnsubscribeStatusUnknown     = "unknown"
	UnsubscribeOneClickPostValue = "List-Unsubscribe=One-Click"
	unsubscribeBulkSenderNote    = "Gmail requires RFC 8058 one-click unsubscribe for bulk senders (5,000+ messages a day). Yahoo recommends it and also accepts mailto."
	unsubscribeRFC8058Next       = "RFC 8058: add a List-Unsubscribe header with an HTTPS URL in angle brackets, and List-Unsubscribe-Post: List-Unsubscribe=One-Click, with both headers included in a passing DKIM signature."

	// Mirror actions/seeds.go clip limits without importing clip behavior.
	seedStoredHeaderNamesCap      = 100
	seedStoredHeaderValueRunesCap = 2000
)

// SeedUnsubscribeCheck is the List-Unsubscribe / one-click diagnosis for a seed test.
type SeedUnsubscribeCheck struct {
	Status      string `json:"status"`
	Label       string `json:"label"`
	WarningCode string `json:"warning_code,omitempty"`
	Message     string `json:"message,omitempty"`
	NextStep    string `json:"next_step,omitempty"`
}

// SeedHeadersRecordedForUnsubscribe reports whether inbound headers were stored for this test.
// An optional authentication_results.headers_recorded bool can mark legacy rows; otherwise a nil header map means not recorded.
func SeedHeadersRecordedForUnsubscribe(auth map[string]any, headers map[string][]string) bool {
	if auth != nil {
		if raw, ok := auth["headers_recorded"]; ok {
			if recorded, ok := raw.(bool); ok {
				return recorded
			}
		}
	}
	return headers != nil
}

// DiagnoseSeedUnsubscribe inspects stored inbound headers and DKIM details. It never fetches URLs.
func DiagnoseSeedUnsubscribe(headers map[string][]string, auth map[string]any, headersRecorded bool) SeedUnsubscribeCheck {
	if !headersRecorded {
		return SeedUnsubscribeCheck{
			Status: UnsubscribeStatusNotRecorded,
			Label:  "Not recorded",
		}
	}

	listValues := headerValuesCI(headers, "List-Unsubscribe")
	postValues := headerValuesCI(headers, "List-Unsubscribe-Post")

	if len(listValues) == 0 {
		if storedHeaderNamesAtCap(headers) {
			return neutralUnsubscribe(
				"Couldn't check",
				"Couldn't check: too many headers were stored to be sure.",
			)
		}
		return warnUnsubscribe("absent", "List-Unsubscribe is missing.", absentNextStep())
	}

	if listUnsubscribeValuePossiblyClipped(listValues) {
		return neutralUnsubscribe(
			"Couldn't check",
			"Couldn't check: the stored List-Unsubscribe value may have been clipped.",
		)
	}

	uris := parseAngleBracketURIs(listValues)
	if len(uris) == 0 {
		return warnUnsubscribe("malformed", "List-Unsubscribe is present but has no angle-bracketed URIs.", malformedNextStep())
	}

	hasHTTPS, hasHTTP, hasMailto := classifyListUnsubscribeURIs(uris)
	if !hasHTTPS {
		if hasMailto && !hasHTTP {
			return warnUnsubscribe("mailto_only", "List-Unsubscribe only lists a mailto link.", mailtoOnlyNextStep())
		}
		if hasHTTP {
			return warnUnsubscribe("http_only", "List-Unsubscribe uses HTTP, not HTTPS.", httpOnlyNextStep())
		}
		return warnUnsubscribe("malformed", "List-Unsubscribe has no HTTPS unsubscribe URL.", malformedNextStep())
	}

	if !listUnsubscribePostOneClick(postValues) {
		return warnUnsubscribe(
			"missing_one_click",
			"List-Unsubscribe-Post is missing or not set to List-Unsubscribe=One-Click.",
			missingOneClickNextStep(),
		)
	}

	switch cov, missing := evaluateDKIMUnsubscribeCoverage(auth, "List-Unsubscribe", "List-Unsubscribe-Post"); cov {
	case dkimCoveragePass:
		return SeedUnsubscribeCheck{
			Status: UnsubscribeStatusPass,
			Label:  "One-click unsubscribe",
		}
	case dkimCoverageNoPassingSig:
		return warnUnsubscribe(
			"dkim_no_passing",
			"No passing DKIM signature, so the one-click headers aren't signed.",
			dkimNoPassingNextStep(),
		)
	case dkimCoverageHeadersSignedUnknown:
		return neutralUnsubscribe(
			"One-click headers present",
			"Couldn't confirm DKIM covers them (signed header list not recorded for this test).",
		)
	case dkimCoverageUnsigned:
		msg := fmt.Sprintf(
			"One-click headers are present, but a passing DKIM signature does not cover %s.",
			strings.Join(missing, " and "),
		)
		return warnUnsubscribe("dkim_unsigned", msg, dkimUnsignedNextStep(missing))
	default:
		return neutralUnsubscribe("One-click headers present", "Couldn't confirm DKIM covers them.")
	}
}

type dkimUnsubscribeCoverage int

const (
	dkimCoveragePass dkimUnsubscribeCoverage = iota
	dkimCoverageNoPassingSig
	dkimCoverageHeadersSignedUnknown
	dkimCoverageUnsigned
)

func neutralUnsubscribe(label, message string) SeedUnsubscribeCheck {
	return SeedUnsubscribeCheck{
		Status:  UnsubscribeStatusUnknown,
		Label:   label,
		Message: message,
	}
}

func warnUnsubscribe(code, message, next string) SeedUnsubscribeCheck {
	return SeedUnsubscribeCheck{
		Status:      UnsubscribeStatusWarning,
		Label:       "Needs attention",
		WarningCode: code,
		Message:     message,
		NextStep:    next,
	}
}

func absentNextStep() string {
	return unsubscribeRFC8058Next + " " + unsubscribeBulkSenderNote
}

func malformedNextStep() string {
	return "RFC 8058: use angle brackets around each URI, for example <https://example.com/unsub>. " + unsubscribeBulkSenderNote
}

func mailtoOnlyNextStep() string {
	return "RFC 8058: add an HTTPS URL in angle brackets for one-click unsubscribe; mailto alone does not meet Gmail's RFC 8058 bulk-sender requirement. " + unsubscribeBulkSenderNote
}

func httpOnlyNextStep() string {
	return "RFC 8058: use https:// in angle brackets, not http://. " + unsubscribeBulkSenderNote
}

func missingOneClickNextStep() string {
	return "RFC 8058: send List-Unsubscribe-Post: List-Unsubscribe=One-Click alongside the HTTPS List-Unsubscribe URL. " + unsubscribeBulkSenderNote
}

func dkimNoPassingNextStep() string {
	return "RFC 8058: sign the message with a DKIM signature that verifies (pass) and includes List-Unsubscribe and List-Unsubscribe-Post in the h= tag. " + unsubscribeBulkSenderNote
}

func dkimUnsignedNextStep(missing []string) string {
	which := strings.Join(missing, " and ")
	return fmt.Sprintf(
		"RFC 8058: include %s in the h= tag of a DKIM signature that verifies (pass). %s",
		which,
		unsubscribeBulkSenderNote,
	)
}

func storedHeaderNamesAtCap(headers map[string][]string) bool {
	return len(headers) >= seedStoredHeaderNamesCap
}

func listUnsubscribeValuePossiblyClipped(values []string) bool {
	for _, value := range values {
		if utf8.RuneCountInString(value) != seedStoredHeaderValueRunesCap {
			continue
		}
		lastOpen := strings.LastIndex(value, "<")
		if lastOpen < 0 {
			continue
		}
		if !strings.Contains(value[lastOpen:], ">") {
			return true
		}
	}
	return false
}

func headerValuesCI(headers map[string][]string, name string) []string {
	if headers == nil {
		return nil
	}
	var out []string
	for key, values := range headers {
		if !strings.EqualFold(key, name) {
			continue
		}
		out = append(out, values...)
	}
	return out
}

func parseAngleBracketURIs(values []string) []string {
	var uris []string
	for _, value := range values {
		remaining := value
		for {
			start := strings.Index(remaining, "<")
			if start < 0 {
				break
			}
			end := strings.Index(remaining[start:], ">")
			if end < 0 {
				break
			}
			end += start
			uri := strings.TrimSpace(remaining[start+1 : end])
			if uri != "" {
				uris = append(uris, uri)
			}
			remaining = remaining[end+1:]
		}
	}
	return uris
}

func classifyListUnsubscribeURIs(uris []string) (hasHTTPS, hasHTTP, hasMailto bool) {
	for _, uri := range uris {
		lower := strings.ToLower(strings.TrimSpace(uri))
		switch {
		case strings.HasPrefix(lower, "https://"):
			hasHTTPS = true
		case strings.HasPrefix(lower, "http://"):
			hasHTTP = true
		case strings.HasPrefix(lower, "mailto:"):
			hasMailto = true
		}
	}
	return hasHTTPS, hasHTTP, hasMailto
}

func listUnsubscribePostOneClick(values []string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), UnsubscribeOneClickPostValue) {
			return true
		}
	}
	return false
}

func evaluateDKIMUnsubscribeCoverage(auth map[string]any, required ...string) (dkimUnsubscribeCoverage, []string) {
	passing := passingDKIMDetails(auth)
	if len(passing) == 0 {
		return dkimCoverageNoPassingSig, nil
	}

	var (
		anyRecorded   bool
		anyUnrecorded bool
		bestMissing   []string
		bestCovered   = -1
	)

	for _, detail := range passing {
		if !dkimDetailHasHeadersSignedKey(detail) {
			anyUnrecorded = true
			continue
		}
		anyRecorded = true
		missing := dkimDetailMissingHeaders(detail, required...)
		covered := len(required) - len(missing)
		if len(missing) == 0 {
			return dkimCoveragePass, nil
		}
		if covered > bestCovered {
			bestCovered = covered
			bestMissing = missing
		}
	}

	if !anyRecorded {
		return dkimCoverageHeadersSignedUnknown, nil
	}
	if anyUnrecorded {
		// Some passing signatures lack headers_signed; an unlisted signature might cover both.
		return dkimCoverageHeadersSignedUnknown, nil
	}
	return dkimCoverageUnsigned, bestMissing
}

func dkimDetailSignedSet(detail map[string]any) map[string]struct{} {
	set := map[string]struct{}{}
	for _, raw := range dkimDetailHeadersSigned(detail) {
		set[strings.ToLower(strings.TrimSpace(raw))] = struct{}{}
	}
	return set
}

func dkimDetailMissingHeaders(detail map[string]any, required ...string) []string {
	signed := dkimDetailSignedSet(detail)
	var missing []string
	for _, name := range required {
		if _, ok := signed[strings.ToLower(name)]; !ok {
			missing = append(missing, name)
		}
	}
	return missing
}

func passingDKIMDetails(auth map[string]any) []map[string]any {
	var out []map[string]any
	if auth == nil {
		return out
	}
	dkim, ok := auth["dkim"].(map[string]any)
	if !ok {
		return out
	}
	list, ok := dkim["details"].([]any)
	if !ok {
		return out
	}
	for _, item := range list {
		detail, ok := item.(map[string]any)
		if !ok {
			continue
		}
		valid, validKnown := boolField(detail, "valid")
		errText := strings.TrimSpace(stringField(detail, "error"))
		if errText != "" || (validKnown && !valid) || !validKnown {
			continue
		}
		out = append(out, detail)
	}
	return out
}

func dkimDetailHasHeadersSignedKey(detail map[string]any) bool {
	raw, ok := detail["headers_signed"]
	return ok && raw != nil
}

func dkimDetailHeadersSigned(detail map[string]any) []string {
	raw, ok := detail["headers_signed"]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []any:
		var names []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				names = append(names, splitDKIMHeaderNames(s)...)
			}
		}
		return names
	case []string:
		var names []string
		for _, s := range v {
			names = append(names, splitDKIMHeaderNames(s)...)
		}
		return names
	default:
		return nil
	}
}

func splitDKIMHeaderNames(token string) []string {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	parts := strings.Split(token, ":")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
