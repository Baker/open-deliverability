package catalog_test

import (
	"strings"
	"testing"

	"app/catalog"
)

func TestQueryHostBuildsRFC5782DomainTestLabel(t *testing.T) {
	host, err := catalog.QueryHost("domain", "dbl.suomispam.net", "TEST")
	if err != nil {
		t.Fatal(err)
	}
	if host != "test.dbl.suomispam.net" {
		t.Fatalf("host = %q", host)
	}
	if err := catalog.ValidateTestTarget("domain", "TEST"); err != nil {
		t.Fatal(err)
	}
	if err := catalog.ValidateTestTarget("domain", "test"); err != nil {
		t.Fatal(err)
	}
	if err := catalog.ValidateTestTarget("domain", "INVALID"); err == nil || !strings.Contains(err.Error(), "negative probe") {
		t.Fatalf("INVALID = %v", err)
	}
}
