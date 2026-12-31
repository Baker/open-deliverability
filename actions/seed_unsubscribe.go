package actions

import (
	"fmt"
	"strings"
)

const (
	UnsubscribeStatusPass        = "pass"
	UnsubscribeStatusWarning     = "warning"
	UnsubscribeStatusNotRecorded = "not_recorded"
	UnsubscribeOneClickPostValue = "List-Unsubscribe=One-Click"
	unsubscribeBulkSenderNote    = "Gmail and Yahoo require a one-click unsubscribe (RFC 8058) for bulk senders who deliver 5,000 or more messages per day."
	unsubscribeRFC8058Next       = "RFC 8058: add a List-Unsubscribe header with an HTTPS URL in angle brackets, and List-Unsubscribe-Post: List-Unsubscribe=One-Click, with both headers included in a passing DKIM signature."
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
		return warnUnsubscribe("absent", "List-Unsubscribe is missing.", absentNextStep())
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

	if missing := dkimUnsignedUnsubscribeHeaders(auth, "List-Unsubscribe", "List-Unsubscribe-Post"); len(missing) > 0 {
		msg := fmt.Sprintf(
			"One-click headers are present, but a passing DKIM signature does not cover %s.",
			strings.Join(missing, " and "),
		)
		return warnUnsubscribe("dkim_unsigned", msg, dkimUnsignedNextStep(missing))
	}

	return SeedUnsubscribeCheck{
		Status: UnsubscribeStatusPass,
		Label:  "One-click unsubscribe",
	}
}

func warnUnsubscribe(code, message, next string) SeedUnsubscribeCheck {
	return SeedUnsubscribeCheck{
		Status:      UnsubscribeStatusWarning,
		Label:       "List-Unsubscribe",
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
	return "RFC 8058: add an HTTPS URL in angle brackets for one-click unsubscribe; mailto alone does not meet the Gmail/Yahoo bulk-sender requirement. " + unsubscribeBulkSenderNote
}

func httpOnlyNextStep() string {
	return "RFC 8058: use https:// in angle brackets, not http://. " + unsubscribeBulkSenderNote
}

func missingOneClickNextStep() string {
	return "RFC 8058: send List-Unsubscribe-Post: List-Unsubscribe=One-Click alongside the HTTPS List-Unsubscribe URL. " + unsubscribeBulkSenderNote
}

func dkimUnsignedNextStep(missing []string) string {
	which := strings.Join(missing, " and ")
	return fmt.Sprintf(
		"RFC 8058: include %s in the h= tag of a DKIM signature that verifies (pass). %s",
		which,
		unsubscribeBulkSenderNote,
	)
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
		if strings.TrimSpace(value) == UnsubscribeOneClickPostValue {
			return true
		}
	}
	return false
}

func dkimUnsignedUnsubscribeHeaders(auth map[string]any, required ...string) []string {
	signed := passingDKIMHeadersSigned(auth)
	if len(signed) == 0 {
		return required
	}
	want := make(map[string]struct{}, len(required))
	for _, name := range required {
		want[strings.ToLower(name)] = struct{}{}
	}
	covered := map[string]struct{}{}
	for name := range signed {
		if _, ok := want[name]; ok {
			covered[name] = struct{}{}
		}
	}
	var missing []string
	for _, name := range required {
		if _, ok := covered[strings.ToLower(name)]; !ok {
			missing = append(missing, name)
		}
	}
	return missing
}

func passingDKIMHeadersSigned(auth map[string]any) map[string]struct{} {
	out := map[string]struct{}{}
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
		if errText != "" || (validKnown && !valid) {
			continue
		}
		if validKnown && !valid {
			continue
		}
		if !validKnown {
			continue
		}
		for _, raw := range dkimDetailHeadersSigned(detail) {
			out[strings.ToLower(strings.TrimSpace(raw))] = struct{}{}
		}
	}
	return out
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
