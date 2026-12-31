package actions

import "testing"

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
	auth := map[string]any{
		"spf":  map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"},
		"dkim": map[string]any{"valid": true},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.DKIM == nil {
		t.Fatal("dkim must be non-nil slice")
	}
	if len(out.DKIM) != 0 {
		t.Fatalf("dkim rows = %d", len(out.DKIM))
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

func TestAuthAlignmentMalformedDMARCTagsUseDefaultComparisonLabel(t *testing.T) {
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "x@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":         "none",
			"spf_alignment":  "strict",
			"dkim_alignment": "r",
		},
	}
	out := DiagnoseSeedAuthAlignment("ada@news.example.co.uk", auth, nil)
	if out.ComparisonBasis != defaultComparisonLabel() {
		t.Fatalf("basis = %q", out.ComparisonBasis)
	}
	if out.SPFAlignmentMode != AlignmentRelaxed {
		t.Fatal("expected relaxed spf mode for malformed tag")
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
