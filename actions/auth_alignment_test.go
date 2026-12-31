package actions

import (
	"strings"
	"testing"
)

func authFixtureRelaxedSPF() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":         "none",
			"spf_domain":     "mail.example.co.uk",
			"spf_alignment":  "r",
			"dkim_alignment": "r",
		},
	}
}

func TestAuthAlignmentRelaxedSPFCoUK(t *testing.T) {
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", authFixtureRelaxedSPF(), nil)
	if out.SPF.Aligned != AlignAligned {
		t.Fatalf("spf aligned = %s, want aligned", out.SPF.Aligned)
	}
	if !out.SPF.Authenticated {
		t.Fatal("expected spf authenticated")
	}
	if out.AuthenticatedAlign == nil || !out.AuthenticatedAlign.SPF {
		t.Fatal("expected authenticated alignment summary for spf")
	}
}

func TestAuthAlignmentStrictSPFCoUK(t *testing.T) {
	auth := authFixtureRelaxedSPF()
	auth["dmarc"].(map[string]any)["spf_alignment"] = "s"
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.SPF.Aligned != AlignNotAligned {
		t.Fatalf("spf aligned = %s, want not_aligned", out.SPF.Aligned)
	}
	if out.AuthenticatedAlign != nil {
		t.Fatal("strict misalignment should omit authenticated summary for spf")
	}
}

func TestAuthAlignmentOrgDomainsDiffer(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "sender@mail.other.co.uk"},
		"dmarc": map[string]any{
			"policy":     "none",
			"spf_domain": "mail.other.co.uk",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.SPF.Aligned != AlignNotAligned {
		t.Fatalf("got %s", out.SPF.Aligned)
	}
}

func TestAuthAlignmentDKIMDetailsAndSelector(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"valid": true,
			"details": []any{
				map[string]any{"domain": "example.com", "valid": true},
			},
		},
		"dmarc": map[string]any{"policy": "none", "dkim_alignment": "s"},
	}
	headers := map[string][]string{
		"DKIM-Signature": {"v=1; a=rsa-sha256; d=example.com; s=jan2024;"},
	}
	out := DiagnoseSeedAuthAlignment("Ada <ada@example.com>", auth, headers)
	if len(out.DKIM) != 1 {
		t.Fatalf("dkim rows = %d", len(out.DKIM))
	}
	if out.DKIM[0].Selector != "jan2024" {
		t.Fatalf("selector = %q", out.DKIM[0].Selector)
	}
	if out.DKIM[0].Aligned != AlignAligned {
		t.Fatalf("aligned = %s", out.DKIM[0].Aligned)
	}
}

func TestAuthAlignmentDKIMSelectorUnknownWhenAmbiguous(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{map[string]any{"domain": "example.com", "valid": true}},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {
			"v=1; d=example.com; s=a;",
			"v=1; d=example.com; s=b;",
		},
	}
	out := DiagnoseSeedAuthAlignment("a@example.com", auth, headers)
	if out.DKIM[0].Selector != "unknown" {
		t.Fatalf("selector = %q", out.DKIM[0].Selector)
	}
}

func TestAuthAlignmentInvalidFromDomainDKIMDoesNotAuthenticate(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "fail"},
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"domain": "example.com", "valid": false},
				map[string]any{"domain": "mail.example.com", "valid": true},
			},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.AuthenticatedAlign == nil || !out.AuthenticatedAlign.DKIM {
		t.Fatal("valid aligned signature should authenticate via dkim")
	}
	if out.AuthenticatedAlign.SPF {
		t.Fatal("spf fail must not authenticate")
	}
}

func TestAuthAlignmentSPFFailNotAuthenticated(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "none", "sender": "x@example.com"},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.SPF.Authenticated {
		t.Fatal("none should not authenticate")
	}
	if out.AuthenticatedAlign != nil {
		t.Fatal("expected no summary")
	}
}

func TestAuthAlignmentDKIM2Ignored(t *testing.T) {
	auth := map[string]any{
		"dkim2": map[string]any{"result": "pass"},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if len(out.DKIM) != 0 {
		t.Fatalf("dkim rows = %v", out.DKIM)
	}
}

func TestAuthAlignmentNoDMARCDefaultRelaxed(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.ComparisonBasis != defaultComparisonLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.SPFAlignmentMode != AlignmentRelaxed || out.DKIMAlignmentMode != AlignmentRelaxed {
		t.Fatal("expected relaxed modes")
	}
	if out.SPF.Aligned != AlignAligned {
		t.Fatalf("spf = %s", out.SPF.Aligned)
	}
}

func TestAuthAlignmentMalformedShowsUnknown(t *testing.T) {
	out := DiagnoseSeedAuthAlignment("not-an-email", map[string]any{"spf": "pass"}, nil)
	if out.FromDomain != "" {
		t.Fatalf("from = %q", out.FromDomain)
	}
	if out.SPF.Result != "unknown" {
		t.Fatalf("spf result = %q", out.SPF.Result)
	}
}

func TestAuthAlignmentNoDKIMDetailsReturnsEmptySlice(t *testing.T) {
	for _, auth := range []map[string]any{
		{},
		{"spf": map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"}},
		{"spf": map[string]any{"result": "pass"}, "dkim": map[string]any{"valid": true}},
	} {
		out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
		if out.DKIM == nil {
			t.Fatal("dkim must be non-nil slice")
		}
		if len(out.DKIM) != 0 {
			t.Fatalf("dkim rows = %d", len(out.DKIM))
		}
	}
}

func TestAuthAlignmentDKIMDetailWithoutValidFieldUnknown(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{map[string]any{"domain": "example.com"}},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if len(out.DKIM) != 1 {
		t.Fatalf("rows = %d", len(out.DKIM))
	}
	if out.DKIM[0].ValidKnown {
		t.Fatal("valid should be unknown")
	}
	if out.AuthenticatedAlign != nil {
		t.Fatal("unknown validity must not authenticate")
	}
}

func TestAuthAlignmentMalformedDMARCTagsUseUnrecognizedLabel(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":         "none",
			"spf_alignment":  "strict",
			"dkim_alignment": "r",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.ComparisonBasis != dmarcUnrecognizedAlignmentLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.SPFAlignmentMode != AlignmentRelaxed {
		t.Fatal("expected relaxed spf mode for malformed tag")
	}
}

func TestAuthAlignmentDMARCDetailErrorLookupFailed(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"},
		"dmarc": map[string]any{
			"details": []any{map[string]any{"error": "SERVFAIL"}},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCGoMsgauthServerMisbehavingLookupFailed(t *testing.T) {
	const errText = "dmarc: TXT record unavailable: lookup _dmarc.example.com on 127.0.0.53:53: server misbehaving"
	auth := map[string]any{
		"dmarc": map[string]any{"error": errText},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCNetworkUnreachableLookupFailed(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{
			"error": "dial udp 127.0.0.53:53: connect: network is unreachable",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCContextDeadlineLookupFailed(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{"error": "context deadline exceeded"},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCMissingPolicyParameterInvalidRecord(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{
			"result": "none",
			"error":  "record is missing a 'p' parameter",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcRecordInvalidLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.AuthDMARCDisplay != "invalid" {
		t.Fatalf("auth_dmarc_display = %q", out.AuthDMARCDisplay)
	}
}

func TestAuthAlignmentDMARCFailedTXTLookupServerMisbehaving(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{
			"error": "dmarc: failed to lookup TXT record: lookup _dmarc.example.com: server misbehaving",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCNoPolicyFoundNotLookupFailed(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@example.com"},
		"dmarc": map[string]any{
			"error": "dmarc: no policy found for domain",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != defaultComparisonLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.ComparisonBasis == dmarcLookupFailedLabel() {
		t.Fatal("no policy found must not be lookup failure")
	}
}

func TestAuthAlignmentDMARCFailIgnoresDetailLookupErrors(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@news.example.co.uk"},
		"dmarc": map[string]any{
			"result":        "fail",
			"spf_alignment": "s",
			"details": []any{
				map[string]any{"error": "SERVFAIL"},
			},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.ComparisonBasis == dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCDetailNonMapAndBenignErrorsIgnored(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@example.com"},
		"dmarc": map[string]any{
			"details": []any{
				"not-a-map",
				map[string]any{"error": "dmarc: no policy found for subdomain"},
			},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis == dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCDetailOtherErrorLookupFailed(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{
			"details": []any{map[string]any{"error": "unexpected typo"}},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCInheritedParentPassIgnoresDetailNotFound(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@news.example.co.uk"},
		"dmarc": map[string]any{
			"result":        "pass",
			"spf_alignment": "s",
			"details": []any{
				map[string]any{
					"domain":       "news.example.co.uk",
					"record_found": false,
					"error":        "DNS record not found",
				},
				map[string]any{
					"domain":       "example.co.uk",
					"record_found": true,
				},
			},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.ComparisonBasis != "DMARC policy (SPF strict, DKIM relaxed)" {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.SPFAlignmentMode != AlignmentStrict {
		t.Fatalf("spf mode = %s", out.SPFAlignmentMode)
	}
	if out.SPF.Aligned != AlignAligned {
		t.Fatalf("spf aligned = %s", out.SPF.Aligned)
	}
	if out.ComparisonBasis == dmarcLookupFailedLabel() {
		t.Fatal("must not treat inherited-record detail not-found as lookup failure")
	}
}

func TestAuthAlignmentDKIMPositionalDomainMismatchUsesElimination(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{map[string]any{"domain": "example.com", "valid": true}},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {"v=1; d=other.com; s=wrong;"},
	}
	out := DiagnoseSeedAuthAlignment("a@example.com", auth, headers)
	if out.DKIM[0].Selector != "unknown" {
		t.Fatalf("selector = %q, want unknown when positional d= mismatches", out.DKIM[0].Selector)
	}
}

func TestAuthAlignmentFromDomainUnicodeAndPunycode(t *testing.T) {
	idnDomain := "bücher.example"
	puny := "xn--bcher-kva.example"
	out := DiagnoseSeedAuthAlignment("ada@"+idnDomain, map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@" + puny},
	}, nil)
	if out.FromDomain != puny {
		t.Fatalf("from_domain = %q", out.FromDomain)
	}
	if out.FromDomainUnicode != "bücher.example" {
		t.Fatalf("unicode = %q", out.FromDomainUnicode)
	}
}

func TestAuthAlignmentSPFNonPassNotAuthenticated(t *testing.T) {
	for _, result := range []string{"softfail", "neutral", "temperror", "permerror"} {
		auth := map[string]any{"spf": map[string]any{"result": result, "sender": "x@example.com"}}
		out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
		if out.SPF.Authenticated {
			t.Fatalf("%s should not authenticate", result)
		}
	}
}

func TestAuthAlignmentIDNAUnicodeAndPunycodeAlign(t *testing.T) {
	idnDomain := "bücher.example"
	puny := "xn--bcher-kva.example"
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@" + puny},
		"dmarc": map[string]any{
			"policy":     "none",
			"spf_domain": puny,
		},
	}
	fromUnicode := DiagnoseSeedAuthAlignment("ada@"+idnDomain, auth, nil)
	if fromUnicode.SPF.Aligned != AlignAligned {
		t.Fatalf("unicode from: spf = %s", fromUnicode.SPF.Aligned)
	}
	auth2 := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@" + idnDomain},
		"dmarc": map[string]any{
			"policy":     "none",
			"spf_domain": idnDomain,
		},
	}
	fromPuny := DiagnoseSeedAuthAlignment("ada@"+puny, auth2, nil)
	if fromPuny.SPF.Aligned != AlignAligned {
		t.Fatalf("puny from: spf = %s", fromPuny.SPF.Aligned)
	}
}

func TestAuthAlignmentDMARCRecordFoundOnlyInDetails(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"},
		"dmarc": map[string]any{
			"details":       []any{map[string]any{"record_found": true}},
			"spf_alignment": "s",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if !strings.Contains(out.ComparisonBasis, "DMARC policy") {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.SPFAlignmentMode != AlignmentStrict {
		t.Fatal("expected strict spf mode from dmarc details")
	}
}

func TestAuthAlignmentDKIMWhyWhenNotAligned(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{map[string]any{"domain": "other.co.uk", "valid": true}},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.DKIM[0].Why == "" {
		t.Fatal("expected dkim why")
	}
}

func TestAuthAlignmentDKIMWhyStrictIncludesExactMatch(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{map[string]any{"domain": "other.co.uk", "valid": true}},
		},
		"dmarc": map[string]any{
			"policy":         "none",
			"spf_alignment":  "s",
			"dkim_alignment": "s",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if !strings.Contains(out.DKIM[0].Why, "Strict alignment requires an exact match") {
		t.Fatalf("why = %q", out.DKIM[0].Why)
	}
}

func TestAuthAlignmentSPFWhyStrictIncludesExactMatch(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.other.co.uk"},
		"dmarc": map[string]any{
			"policy":        "none",
			"spf_domain":    "mail.other.co.uk",
			"spf_alignment": "s",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if !strings.Contains(out.SPF.Why, "MAIL FROM domain") || !strings.Contains(out.SPF.Why, "Strict alignment") {
		t.Fatalf("why = %q", out.SPF.Why)
	}
}

func TestAuthAlignmentSPFWhyWhenNotAligned(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.other.co.uk"},
		"dmarc": map[string]any{
			"policy":     "none",
			"spf_domain": "mail.other.co.uk",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.SPF.Why == "" {
		t.Fatal("expected spf why text")
	}
}

func TestAuthAlignmentDMARCLookupFailedTemperror(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{"result": "temperror"},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.AuthDMARCDisplay != "lookup failed" {
		t.Fatalf("auth_dmarc_display = %q", out.AuthDMARCDisplay)
	}
}

func TestAuthAlignmentDMARCLookupFailedUnknownMode(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"},
		"dmarc": map[string]any{
			"result": "none",
			"error":  "NXDOMAIN",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.ComparisonBasis != defaultComparisonLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.SPFAlignmentMode != AlignmentRelaxed {
		t.Fatal("expected relaxed spf alignment when NXDOMAIN is not-found only")
	}
	if out.SPF.Aligned != AlignAligned {
		t.Fatalf("spf aligned = %s", out.SPF.Aligned)
	}
}

func TestAuthAlignmentDKIMFailedOnlyUsesHeaderPosition(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": false, "error": "signature verification failed"},
			},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {"v=1; d=sendgrid.net; s=sg;"},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, headers)
	if len(out.DKIM) != 1 {
		t.Fatalf("rows = %d", len(out.DKIM))
	}
	if !out.DKIM[0].Failed {
		t.Fatal("expected failed signature row")
	}
	if out.DKIM[0].Domain != "sendgrid.net" || out.DKIM[0].Selector != "sg" {
		t.Fatalf("row = %+v", out.DKIM[0])
	}
	if !out.DKIM[0].DomainFromHeader || !out.DKIM[0].SelectorFromHeader {
		t.Fatal("expected header attribution on failed row")
	}
	if out.AuthenticatedAlign != nil {
		t.Fatal("failed signature must not authenticate")
	}
}

func TestAuthAlignmentDKIMFailedAndGoodRows(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "fail"},
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": false, "error": "body hash did not verify"},
				map[string]any{"domain": "example.com", "valid": true},
			},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {
			"v=1; d=sendgrid.net; s=sg;",
			"v=1; d=example.com; s=mx;",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, headers)
	if len(out.DKIM) != 2 {
		t.Fatalf("rows = %d", len(out.DKIM))
	}
	if !out.DKIM[0].Failed || out.DKIM[0].Domain != "sendgrid.net" {
		t.Fatalf("failed row = %+v", out.DKIM[0])
	}
	if out.DKIM[1].Failed || out.DKIM[1].Selector != "mx" {
		t.Fatalf("good row = %+v", out.DKIM[1])
	}
	if out.AuthenticatedAlign == nil || !out.AuthenticatedAlign.DKIM {
		t.Fatal("expected dkim authenticated alignment from good signature")
	}
}

func TestMatchDKIMSelectorEdgeCases(t *testing.T) {
	t.Parallel()
	if matchDKIMSelector("example.com", map[string][]string{"example.com": {}}) != "unknown" {
		t.Fatal("empty selector list should be unknown")
	}
	if matchDKIMSelector("example.com", map[string][]string{"example.com": {"a", "b"}}) != "unknown" {
		t.Fatal("ambiguous selectors should be unknown")
	}
	if got := matchDKIMSelector("example.com", map[string][]string{"example.com": {"", "x"}}); got != "x" {
		t.Fatalf("unique non-empty selector = %q", got)
	}
}

func TestAuthAlignmentAlignmentBetweenUnknownMode(t *testing.T) {
	if alignmentBetween("a.com", "b.com", AlignmentUnknown) != AlignUnknown {
		t.Fatal("unknown mode")
	}
}

func TestAuthAlignmentDMARCNoneWithTopLevelErrorLookupFailed(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{
			"result": "none",
			"error":  "dns timeout",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != dmarcLookupFailedLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
}

func TestAuthAlignmentDMARCStrictAlignmentModes(t *testing.T) {
	auth := map[string]any{
		"dmarc": map[string]any{
			"policy":         "reject",
			"spf_alignment":  "s",
			"dkim_alignment": "S",
		},
		"spf": map[string]any{"sender": "bounce@other.com", "result": "pass"},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if out.ComparisonBasis != "DMARC policy (SPF strict, DKIM strict)" {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.SPF.Aligned != AlignNotAligned {
		t.Fatalf("spf alignment = %s", out.SPF.Aligned)
	}
}

func TestAuthAlignmentDKIMHeaderCountMismatchUnknownSelector(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": false, "error": "bad sig"},
				map[string]any{"domain": "example.com", "valid": true},
			},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {"v=1; d=sendgrid.net; s=sg;"},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, headers)
	if len(out.DKIM) != 2 {
		t.Fatalf("rows = %d", len(out.DKIM))
	}
	if out.DKIM[0].Domain != "sendgrid.net" || out.DKIM[0].Selector != "sg" {
		t.Fatalf("first row = %+v", out.DKIM[0])
	}
	if !out.DKIM[0].DomainFromHeader || !out.DKIM[0].SelectorFromHeader {
		t.Fatal("expected single unused header on failed row without domain")
	}
}

func TestAuthAlignmentDKIMSkipsNonMapDetail(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				"skip-me",
				map[string]any{"domain": "example.com", "valid": true},
			},
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
	if len(out.DKIM) != 1 || out.DKIM[0].Domain != "example.com" {
		t.Fatalf("dkim = %+v", out.DKIM)
	}
}

func TestAuthAlignmentDKIMReversedHeadersVsDetails(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"domain": "example.com", "valid": true},
				map[string]any{"valid": false, "error": "signature verification failed"},
			},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {
			"v=1; d=sendgrid.net; s=sg;",
			"v=1; d=example.com; s=mx;",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, headers)
	if len(out.DKIM) != 2 {
		t.Fatalf("rows = %d", len(out.DKIM))
	}
	if out.DKIM[0].Domain != "example.com" || out.DKIM[0].Selector != "mx" {
		t.Fatalf("valid row = %+v", out.DKIM[0])
	}
	if !out.DKIM[1].Failed || out.DKIM[1].Domain != "sendgrid.net" || out.DKIM[1].Selector != "sg" {
		t.Fatalf("failed row = %+v", out.DKIM[1])
	}
}

func TestAuthAlignmentDKIMTwoFailedRowsWithoutDomainLeaveUnknown(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": false, "error": "bad sig 1"},
				map[string]any{"valid": false, "error": "bad sig 2"},
			},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {
			"v=1; d=sendgrid.net; s=sg;",
			"v=1; d=other.com; s=x;",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, headers)
	if len(out.DKIM) != 2 {
		t.Fatalf("rows = %d", len(out.DKIM))
	}
	for i, row := range out.DKIM {
		if row.Domain != "" || row.Selector != "unknown" || row.DomainFromHeader {
			t.Fatalf("row %d = %+v, want unknown without header guess", i, row)
		}
	}
}

func TestAuthAlignmentDMARCGoMsgauthInvalidErrors(t *testing.T) {
	errors := []string{
		"dmarc: unsupported DMARC version",
		"dmarc: record is missing a 'p' parameter",
		"record is missing a 'p' parameter",
		"dmarc: invalid policy for parameter 'p'",
		"dmarc: invalid policy for parameter 'sp'",
		"dmarc: invalid alignment mode for parameter 'adkim'",
		"dmarc: invalid alignment mode for parameter 'aspf'",
		"dmarc: invalid parameter 'pct': strconv.Atoi: parsing \"x\": invalid syntax",
		"dmarc: invalid parameter 'pct': value 101 out of bounds",
		"dmarc: invalid parameter 'ri': strconv.Atoi: parsing \"x\": invalid syntax",
		"dmarc: invalid parameter 'ri': negative or zero duration",
		"dmarc: invalid parameter 'rf'",
		"dmarc: invalid failure option in parameter 'fo'",
		"dmarc: malformed params",
	}
	for _, errText := range errors {
		t.Run(errText, func(t *testing.T) {
			auth := map[string]any{
				"dmarc": map[string]any{"result": "none", "error": errText},
			}
			out := DiagnoseSeedAuthAlignment("ada@example.com", auth, nil)
			if out.ComparisonBasis != dmarcRecordInvalidLabel() {
				t.Fatalf("basis = %q", out.ComparisonBasis)
			}
			if out.AuthDMARCDisplay != "invalid" {
				t.Fatalf("auth_dmarc_display = %q", out.AuthDMARCDisplay)
			}
		})
	}
}

func TestAuthAlignmentDKIMDuplicateDomainHeadersLeaveSelectorUnknown(t *testing.T) {
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{map[string]any{"domain": "sendgrid.net", "valid": true}},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {
			"v=1; d=sendgrid.net; s=sg1;",
			"v=1; d=sendgrid.net; s=sg2;",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@example.com", auth, headers)
	if len(out.DKIM) != 1 || out.DKIM[0].Selector != "unknown" {
		t.Fatalf("row = %+v", out.DKIM[0])
	}
}
