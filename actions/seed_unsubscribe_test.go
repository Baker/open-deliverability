package actions

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func passAuthDKIM(headersSigned []any) map[string]any {
	return map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid":          true,
					"domain":         "example.com",
					"headers_signed": headersSigned,
				},
			},
		},
	}
}

func TestSeedHeadersRecordedForUnsubscribeOptionalKey(t *testing.T) {
	auth := map[string]any{"headers_recorded": false}
	if SeedHeadersRecordedForUnsubscribe(auth, map[string][]string{"X": {"1"}}) {
		t.Fatal("expected legacy false")
	}
	if !SeedHeadersRecordedForUnsubscribe(nil, map[string][]string{}) {
		t.Fatal("empty map is recorded")
	}
	if SeedHeadersRecordedForUnsubscribe(nil, nil) {
		t.Fatal("nil map is not recorded")
	}
	if !SeedHeadersRecordedForUnsubscribe(map[string]any{"headers_recorded": true}, nil) {
		t.Fatal("explicit true records even with nil map")
	}
}

func TestParseAngleBracketURIsUnclosed(t *testing.T) {
	if got := parseAngleBracketURIs([]string{"<https://example.com/unsub"}); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestDKIMDetailHeadersSignedIgnoresUnknownTypes(t *testing.T) {
	names := dkimDetailHeadersSigned(map[string]any{"headers_signed": 42})
	if names != nil {
		t.Fatalf("got %v", names)
	}
}

func TestDiagnoseSeedUnsubscribeNotRecorded(t *testing.T) {
	out := DiagnoseSeedUnsubscribe(nil, nil, false)
	if out.Status != UnsubscribeStatusNotRecorded || out.Label != "Not recorded" {
		t.Fatalf("got %+v", out)
	}
	if out.WarningCode != "" || out.Message != "" {
		t.Fatal("not recorded should not warn")
	}
}

func TestDiagnoseSeedUnsubscribeAbsent(t *testing.T) {
	out := DiagnoseSeedUnsubscribe(map[string][]string{"Subject": {"Hi"}}, nil, true)
	if out.WarningCode != "absent" {
		t.Fatalf("code = %q", out.WarningCode)
	}
	if !strings.Contains(out.NextStep, "RFC 8058") || !strings.Contains(out.NextStep, unsubscribeBulkSenderNote) {
		t.Fatal("next step should cite RFC 8058 and bulk senders")
	}
	if out.Label != "Needs attention" {
		t.Fatalf("label = %q", out.Label)
	}
}

func TestDiagnoseSeedUnsubscribeMalformed(t *testing.T) {
	headers := map[string][]string{"List-Unsubscribe": {"https://example.com/unsub"}}
	out := DiagnoseSeedUnsubscribe(headers, nil, true)
	if out.WarningCode != "malformed" {
		t.Fatalf("code = %q", out)
	}
}

func TestDiagnoseSeedUnsubscribeMailtoOnly(t *testing.T) {
	headers := map[string][]string{"List-Unsubscribe": {"<mailto:unsub@example.com>"}}
	out := DiagnoseSeedUnsubscribe(headers, nil, true)
	if out.WarningCode != "mailto_only" {
		t.Fatalf("code = %q", out)
	}
	if strings.Contains(out.NextStep, "Yahoo require") || strings.Contains(out.NextStep, "Yahoo bulk") {
		t.Fatal("mailto next step must not claim Yahoo rejects mailto")
	}
	if !strings.Contains(out.NextStep, unsubscribeBulkSenderNote) {
		t.Fatal("missing bulk sender note")
	}
}

func TestDiagnoseSeedUnsubscribeHTTPOOnly(t *testing.T) {
	headers := map[string][]string{"List-Unsubscribe": {"<http://example.com/unsub>"}}
	out := DiagnoseSeedUnsubscribe(headers, nil, true)
	if out.WarningCode != "http_only" {
		t.Fatalf("code = %q", out)
	}
}

func TestDiagnoseSeedUnsubscribeMissingOneClick(t *testing.T) {
	headers := map[string][]string{"List-Unsubscribe": {"<https://example.com/unsub>"}}
	out := DiagnoseSeedUnsubscribe(headers, nil, true)
	if out.WarningCode != "missing_one_click" {
		t.Fatalf("code = %q", out)
	}
}

func TestDiagnoseSeedUnsubscribePostOneClickCaseInsensitive(t *testing.T) {
	for _, post := range []string{"list-unsubscribe=one-click", "LIST-UNSUBSCRIBE=ONE-CLICK"} {
		headers := map[string][]string{
			"List-Unsubscribe":      {"<https://example.com/unsub>"},
			"List-Unsubscribe-Post": {post},
		}
		auth := passAuthDKIM([]any{"list-unsubscribe", "list-unsubscribe-post"})
		out := DiagnoseSeedUnsubscribe(headers, auth, true)
		if out.Status != UnsubscribeStatusPass {
			t.Fatalf("post %q: got %+v", post, out)
		}
	}
}

func TestDiagnoseSeedUnsubscribePostTrimsWhitespace(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"  List-Unsubscribe=One-Click  "},
	}
	auth := passAuthDKIM([]any{"from", "to", "list-unsubscribe", "list-unsubscribe-post"})
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusPass {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribePassMailtoAndHTTPS(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe": {
			"<mailto:unsub@example.com>, <https://example.com/unsub>",
		},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := passAuthDKIM([]any{"List-Unsubscribe", "List-Unsubscribe-Post", "from"})
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusPass || out.Label != "One-click unsubscribe" {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeDKIMUnsignedOneHeader(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := passAuthDKIM([]any{"from", "list-unsubscribe"})
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.WarningCode != "dkim_unsigned" {
		t.Fatalf("code = %q", out)
	}
	if !strings.Contains(out.Message, "List-Unsubscribe-Post") {
		t.Fatal(out.Message)
	}
}

func TestDiagnoseSeedUnsubscribeDKIMMixedCaseHeadersSigned(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := passAuthDKIM([]any{"list-unsubscribe:List-Unsubscribe-POST"})
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusPass {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeDKIMNoPassingSignature(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid": false,
					"error": "signature verification failed",
					"headers_signed": []any{
						"List-Unsubscribe",
						"List-Unsubscribe-Post",
					},
				},
			},
		},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.WarningCode != "dkim_no_passing" {
		t.Fatalf("expected dkim_no_passing, got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeDKIMHeadersSignedNotRecordedNeutral(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "domain": "example.com"},
			},
		},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusUnknown || out.Label != "One-click headers present" {
		t.Fatalf("got %+v", out)
	}
	if out.WarningCode != "" {
		t.Fatal("neutral should not warn")
	}
}

func TestDiagnoseSeedUnsubscribeTooManyStoredHeadersNeutral(t *testing.T) {
	headers := map[string][]string{}
	for i := 0; i < seedStoredHeaderNamesCap; i++ {
		headers[fmt.Sprintf("X-Header-%d", i)] = []string{"1"}
	}
	out := DiagnoseSeedUnsubscribe(headers, nil, true)
	if out.Status != UnsubscribeStatusUnknown || !strings.Contains(out.Message, "too many headers") {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeClippedAfterClosedURI(t *testing.T) {
	prefix := "<mailto:unsub@example.com>, "
	suffix := "<https://example.com/" + strings.Repeat("x", 50)
	// Trim/build to exactly 2000 runes ending inside https URI (no closing >)
	for utf8.RuneCountInString(prefix+suffix) > seedStoredHeaderValueRunesCap {
		suffix = strings.TrimSuffix(suffix, "x")
	}
	value := prefix + suffix
	for utf8.RuneCountInString(value) < seedStoredHeaderValueRunesCap {
		value += "y"
	}
	if utf8.RuneCountInString(value) != seedStoredHeaderValueRunesCap {
		t.Fatalf("rune len = %d", utf8.RuneCountInString(value))
	}
	if strings.Contains(value[strings.LastIndex(value, "<"):], ">") {
		t.Fatal("last angle segment should be unclosed")
	}
	headers := map[string][]string{
		"List-Unsubscribe":      {value},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	out := DiagnoseSeedUnsubscribe(headers, passAuthDKIM(nil), true)
	if out.Status != UnsubscribeStatusUnknown || !strings.Contains(out.Message, "clipped") {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribe2000RuneValueClosedNotClipped(t *testing.T) {
	inner := "<https://example.com/unsub>"
	pad := seedStoredHeaderValueRunesCap - utf8.RuneCountInString(inner)
	value := strings.Repeat(" ", pad) + inner
	if utf8.RuneCountInString(value) != seedStoredHeaderValueRunesCap {
		t.Fatalf("rune len = %d", utf8.RuneCountInString(value))
	}
	headers := map[string][]string{
		"List-Unsubscribe":      {value},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := passAuthDKIM([]any{"List-Unsubscribe", "List-Unsubscribe-Post"})
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusPass {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeFailingSignatureCoveringBothStillWarns(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid":          false,
					"headers_signed": []any{"list-unsubscribe", "list-unsubscribe-post"},
				},
			},
		},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.WarningCode != "dkim_no_passing" {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeSplitDKIMSignaturesWarn(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "headers_signed": []any{"list-unsubscribe"}},
				map[string]any{"valid": true, "headers_signed": []any{"list-unsubscribe-post"}},
			},
		},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.WarningCode != "dkim_unsigned" {
		t.Fatalf("got %+v", out)
	}
	want := "One-click headers are present, but a passing DKIM signature does not cover List-Unsubscribe-Post."
	if out.Message != want {
		t.Fatalf("message = %q want %q", out.Message, want)
	}
}

func TestDiagnoseSeedUnsubscribeMixedRecordedUnrecordedDKIMNeutral(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "headers_signed": []any{"list-unsubscribe"}},
				map[string]any{"valid": true, "domain": "example.com"},
			},
		},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusUnknown {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeClippedListValueNeutral(t *testing.T) {
	suffix := "<https://ex.com"
	prefixLen := seedStoredHeaderValueRunesCap - utf8.RuneCountInString(suffix)
	clipped := strings.Repeat("x", prefixLen) + suffix
	if utf8.RuneCountInString(clipped) != seedStoredHeaderValueRunesCap {
		t.Fatalf("rune len = %d", utf8.RuneCountInString(clipped))
	}
	headers := map[string][]string{"List-Unsubscribe": {clipped}}
	out := DiagnoseSeedUnsubscribe(headers, nil, true)
	if out.Status != UnsubscribeStatusUnknown || !strings.Contains(out.Message, "clipped") {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeHeaderNameCaseInsensitive(t *testing.T) {
	headers := map[string][]string{
		"list-unsubscribe":      {"<https://example.com/unsub>"},
		"LIST-UNSUBSCRIBE-POST": {"List-Unsubscribe=One-Click"},
	}
	auth := passAuthDKIM([]any{"list-unsubscribe", "list-unsubscribe-post"})
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusPass {
		t.Fatalf("got %+v", out)
	}
}

func TestPassingDKIMIgnoresInvalidSignature(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": false, "headers_signed": []any{"List-Unsubscribe"}},
				map[string]any{
					"valid":          true,
					"headers_signed": []string{"List-Unsubscribe-Post"},
				},
			},
		},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.WarningCode != "dkim_unsigned" || !strings.Contains(out.Message, "List-Unsubscribe") {
		t.Fatalf("got %+v", out)
	}
}

func TestDiagnoseSeedUnsubscribeMalformedNonHTTPScheme(t *testing.T) {
	headers := map[string][]string{"List-Unsubscribe": {"<ftp://example.com/unsub>"}}
	out := DiagnoseSeedUnsubscribe(headers, nil, true)
	if out.WarningCode != "malformed" {
		t.Fatalf("code = %q", out)
	}
}

func TestDiagnoseSeedUnsubscribeDKIMHeadersSignedStringSlice(t *testing.T) {
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid":          true,
					"headers_signed": []string{"List-Unsubscribe", "List-Unsubscribe-Post"},
				},
			},
		},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusPass {
		t.Fatalf("got %+v", out)
	}
}

func TestPassingDKIMSkipsNonMapDetails(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				"skip-me",
				map[string]any{
					"valid":          true,
					"headers_signed": []any{"list-unsubscribe", "list-unsubscribe-post"},
				},
			},
		},
	}
	headers := map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}
	out := DiagnoseSeedUnsubscribe(headers, auth, true)
	if out.Status != UnsubscribeStatusPass {
		t.Fatalf("got %+v", out)
	}
}

func TestSplitDKIMHeaderNamesColonPacked(t *testing.T) {
	got := splitDKIMHeaderNames("from:to:list-unsubscribe")
	if len(got) != 3 || got[2] != "list-unsubscribe" {
		t.Fatalf("got %v", got)
	}
	if splitDKIMHeaderNames("  ") != nil {
		t.Fatal("blank token")
	}
}
