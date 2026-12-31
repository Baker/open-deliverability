package catalog_test

import (
	"strings"
	"testing"

	"app/catalog"
	"app/dnsbl"
)

func TestDnsblHostUnmapsRFC5782IPv6TestAndRejects(t *testing.T) {
	_, err := dnsbl.Host("ipv6", "zen.spamhaus.org", "::ffff:7f00:2")
	if err == nil {
		t.Fatal("expected dnsbl.Host to reject unmapped IPv6 test entry")
	}
	if !strings.Contains(err.Error(), "does not match ipv6") {
		t.Fatalf("err = %v", err)
	}
}

func TestQueryHostKeepsRFC5782IPv6MappedTestEntry(t *testing.T) {
	host, err := catalog.QueryHost("ipv6", "zen.spamhaus.org", "::ffff:7f00:2")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(host, ".zen.spamhaus.org") {
		t.Fatalf("host = %q", host)
	}
	if strings.HasPrefix(host, "2.0.0.7") {
		t.Fatalf("should not use IPv4-style reversal: %q", host)
	}
}
