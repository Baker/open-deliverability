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
