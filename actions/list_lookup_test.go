package actions

import (
	"testing"

	"app/catalog"
	"app/dnsbl"
)

func TestMonitorLookupHostMatchesDnsblHost(t *testing.T) {
	cases := []struct {
		kind   string
		zone   string
		target string
	}{
		{"ipv4", "zen.spamhaus.org", "203.0.113.10"},
		{"ipv4", "zen.spamhaus.org", "127.0.0.2"},
		{"ipv6", "zen.spamhaus.org", "2001:db8::2"},
		{"domain", "dbl.spamhaus.org", "example.com"},
	}
	for _, tc := range cases {
		want, err := dnsbl.Host(tc.kind, tc.zone, tc.target)
		if err != nil {
			t.Fatalf("%s dnsbl.Host: %v", tc.kind, err)
		}
		got, err := MonitorLookupHost(tc.kind, tc.zone, "", tc.target)
		if err != nil || got != want {
			t.Fatalf("%s monitor host = %q want %q err=%v", tc.kind, got, want, err)
		}
	}
}

func TestZoneHealthLookupHostUsesQueryHostForIPv6TestEntry(t *testing.T) {
	const target = "::ffff:7f00:2"
	want, err := catalog.QueryHost("ipv6", "zen.spamhaus.org", target)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ZoneHealthLookupHost("ipv6", "zen.spamhaus.org", "", target)
	if err != nil || got != want {
		t.Fatalf("zone health host = %q want %q err=%v", got, want, err)
	}
	if _, err := dnsbl.Host("ipv6", "zen.spamhaus.org", target); err == nil {
		t.Fatal("dnsbl.Host should reject ipv4-mapped ipv6 test entry")
	}
}
