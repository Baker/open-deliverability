package catalog_test

import (
	"strings"
	"testing"

	"app/catalog"
)

func TestValidateTestTargetRejectsNegativeProbes(t *testing.T) {
	cases := []struct {
		kind   string
		target string
	}{
		{"ipv4", "127.0.0.1"},
		{"ipv6", "::ffff:7f00:1"},
		{"ipv6", "::ffff:127.0.0.1"},
		{"domain", "INVALID"},
		{"domain", "invalid"},
	}
	for _, tc := range cases {
		if err := catalog.ValidateTestTarget(tc.kind, tc.target); err == nil || !strings.Contains(err.Error(), "negative probe") {
			t.Fatalf("%s %q = %v", tc.kind, tc.target, err)
		}
	}
}

func TestRepairTestTargetUpgradesGenericTestToDocumentedDomain(t *testing.T) {
	if got := catalog.RepairTestTarget("dbl.spamhaus.org", "domain", "TEST"); got != "dbltest.com" {
		t.Fatalf("dbl repair = %q", got)
	}
	if got := catalog.RepairTestTarget("dbl.suomispam.net", "domain", "TEST"); got != "TEST" {
		t.Fatalf("fallback domain = %q", got)
	}
}

func TestValidateTestTargetAcceptsDocumentedEntries(t *testing.T) {
	if err := catalog.ValidateTestTarget("ipv4", "127.0.0.2"); err != nil {
		t.Fatal(err)
	}
	if err := catalog.ValidateTestTarget("ipv6", "::ffff:7f00:2"); err != nil {
		t.Fatal(err)
	}
	if err := catalog.ValidateTestTarget("domain", "dbltest.com"); err != nil {
		t.Fatal(err)
	}
}

func TestValidateTestTargetRejectsMismatchedKind(t *testing.T) {
	if err := catalog.ValidateTestTarget("ipv4", "not-an-ip"); err == nil {
		t.Fatal("expected ipv4 mismatch")
	} else if !strings.Contains(err.Error(), "ipv4") {
		t.Fatalf("ipv4 mismatch = %v", err)
	}
	if err := catalog.ValidateTestTarget("ipv6", "127.0.0.2"); err == nil {
		t.Fatal("expected ipv6 mismatch")
	} else if !strings.Contains(err.Error(), "ipv6") {
		t.Fatalf("ipv6 mismatch = %v", err)
	}
	if err := catalog.ValidateTestTarget("domain", "-bad.label"); err == nil {
		t.Fatal("expected invalid domain")
	}
	if err := catalog.ValidateTestTarget("other", "127.0.0.2"); err == nil {
		t.Fatal("expected unknown kind")
	}
}
