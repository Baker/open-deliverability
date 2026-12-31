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
		if err := catalog.ValidateTestTarget(tc.kind, tc.target); err == nil || !strings.Contains(err.Error(), "must-not-be-listed") {
			t.Fatalf("%s %q = %v", tc.kind, tc.target, err)
		}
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
