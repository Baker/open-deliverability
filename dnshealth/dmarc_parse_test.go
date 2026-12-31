package dnshealth

import (
	"testing"

	"app/models"
)

func TestDMARCParseReasonVariants(t *testing.T) {
	cases := []struct {
		txt    string
		reason string
	}{
		{"v=DMARC1", models.DMARCInvalidReasonMissingP},
		{"v=DMARC1; p=bogus", models.DMARCInvalidReasonBadPolicy},
		{"v=DMARC1; p=none; adkim=x", models.DMARCInvalidReasonBadAlignment},
		{"v=DMARC1 | p=none", models.DMARCInvalidReasonSyntax},
		{"v=DMARC1; p=none; foo", models.DMARCInvalidReasonMalformed},
	}
	for _, tc := range cases {
		_, reason := ParseDMARCRecord(tc.txt)
		if reason != tc.reason {
			t.Fatalf("Parse(%q) reason = %q, want %q", tc.txt, reason, tc.reason)
		}
	}
}

func TestDMARCParseCaseInsensitive(t *testing.T) {
	cases := []struct {
		raw    string
		policy string
	}{
		{"V=DMARC1; p=reject", "reject"},
		{"v=DMARC1; P=REJECT", "reject"},
		{"v=DMARC1; p=Reject", "reject"},
		{"v=DMARC1; p=reject; SP=NONE", "reject"},
	}
	for _, tc := range cases {
		rec, reason := ParseDMARCRecord(tc.raw)
		if reason != "" || rec == nil || string(rec.Policy) != tc.policy {
			t.Fatalf("Parse(%q) rec=%#v reason=%q", tc.raw, rec, reason)
		}
	}
}

func TestDMARCParseDuplicatePTag(t *testing.T) {
	_, reason := ParseDMARCRecord("v=DMARC1; p=none; p=reject")
	if reason != models.DMARCInvalidReasonDuplicateP {
		t.Fatalf("reason = %q", reason)
	}
}

func TestDMARCParseTabEscape(t *testing.T) {
	raw := `v=DMARC1; p=reject\009`
	rec, reason := ParseDMARCRecord(raw)
	if reason != "" || rec == nil || string(rec.Policy) != "reject" {
		t.Fatalf("rec=%#v reason=%q", rec, reason)
	}
}

func TestDMARCRecordsFromTXTVersionValueCaseSensitive(t *testing.T) {
	if got := dmarcRecordsFromTXT([]string{"v=dmarc1; p=reject"}); len(got) != 0 {
		t.Fatalf("got %v, want no DMARC candidates", got)
	}
	if got := dmarcRecordsFromTXT([]string{"V=DMARC1; p=reject"}); len(got) != 1 {
		t.Fatalf("got %v, want one candidate", got)
	}
}

func TestDMARCRecordsFromTXTFirstTagMustBeVersion(t *testing.T) {
	if got := dmarcRecordsFromTXT([]string{"p=reject; v=DMARC1"}); len(got) != 0 {
		t.Fatalf("out-of-order version: got %v, want none", got)
	}
	if got := dmarcRecordsFromTXT([]string{"; v=DMARC1; p=reject"}); len(got) != 0 {
		t.Fatalf("leading empty tag: got %v, want none", got)
	}
	if got := dmarcRecordsFromTXT([]string{" V=DMARC1; p=reject"}); len(got) != 1 {
		t.Fatalf("leading space: got %v", got)
	}
	if got := dmarcRecordsFromTXT([]string{" V=DMARC1;p=reject"}); len(got) != 1 {
		t.Fatalf("no space after semicolon: got %v", got)
	}
	if got := dmarcRecordsFromTXT([]string{"v = DMARC1; p=reject"}); len(got) != 1 {
		t.Fatalf("spaces around equals: got %v", got)
	}
	validPlusBad := dmarcRecordsFromTXT([]string{
		"v=DMARC1; p=reject",
		"p=none; v=DMARC1",
		"v=dmarc1; p=none",
	})
	if len(validPlusBad) != 1 || validPlusBad[0] != "v=DMARC1; p=reject" {
		t.Fatalf("got %v, want only the valid first-tag record", validPlusBad)
	}
}

func TestDMARCParseRejectsLowercaseVersionValue(t *testing.T) {
	_, reason := ParseDMARCRecord("v=dmarc1; p=reject")
	if reason == "" {
		t.Fatal("expected parse failure for v=dmarc1")
	}
}

func TestDMARCParseDuplicateUnknownTagsAllowed(t *testing.T) {
	rec, reason := ParseDMARCRecord("v=DMARC1; p=none; zz=1; zz=2")
	if reason != "" || rec == nil || string(rec.Policy) != "none" {
		t.Fatalf("rec=%#v reason=%q", rec, reason)
	}
}

func TestDMARCPrepareKeepsDisplayRecord(t *testing.T) {
	raw := "V=DMARC1; P=REJECT"
	rec, reason := ParseDMARCRecord(raw)
	if reason != "" || rec == nil {
		t.Fatalf("parse failed: %q", reason)
	}
	// evaluateDMARCAt keeps TXT bytes; ensure normalize path accepts mixed case input.
	if string(rec.Policy) != "reject" {
		t.Fatalf("policy = %q", rec.Policy)
	}
}

func TestDMARCParseReasonAllBranches(t *testing.T) {
	for _, tc := range []struct {
		txt    string
		reason string
	}{
		{"v=DMARC1; p=none; fo=9", models.DMARCInvalidReasonBadFailureOpt},
		{"v=DMARC1; p=none; rf=bogus", models.DMARCInvalidReasonBadReportFormat},
		{"v=DMARC1; p=none; ri=0", models.DMARCInvalidReasonBadInterval},
		{"v=DMARC1; p=none; pct=-1", models.DMARCInvalidReasonBadPct},
	} {
		_, reason := ParseDMARCRecord(tc.txt)
		if reason != tc.reason {
			t.Fatalf("Parse(%q) = %q want %q", tc.txt, reason, tc.reason)
		}
	}
}
