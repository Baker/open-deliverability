package actions

import (
	"context"
	"net"
	"net/netip"
	"testing"

	"app/catalog"
	"app/dnsbl"
)

type mapResolver struct {
	hosts map[string][]netip.Addr
}

func (m mapResolver) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	if addrs, ok := m.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func TestQueryListMonitorMatchesDnsblQuery(t *testing.T) {
	ctx := context.Background()
	resolver := mapResolver{hosts: map[string][]netip.Addr{
		"2.0.0.127.zen.spamhaus.org": {netip.MustParseAddr("127.0.0.2")},
	}}
	kind, zone, queryZone, target := "ipv4", "zen.spamhaus.org", "", "127.0.0.2"
	want := dnsbl.Query(ctx, resolver, kind, zone, queryZone, target)
	got := queryListMonitor(ctx, resolver, kind, zone, queryZone, target)
	if got.Status != want.Status || got.ReturnCode != want.ReturnCode || got.Error != want.Error {
		t.Fatalf("monitor = %+v want %+v", got, want)
	}
}

func TestMonitorLookupHostMatchesDnsblHost(t *testing.T) {
	cases := []struct {
		kind      string
		zone      string
		queryZone string
		target    string
	}{
		{"ipv4", "zen.spamhaus.org", "", "203.0.113.10"},
		{"ipv4", "zen.spamhaus.org", "", "127.0.0.2"},
		{"ipv6", "zen.spamhaus.org", "", "2001:db8::2"},
		{"domain", "dbl.spamhaus.org", "", "example.com"},
		{"domain", "multi.uribl.com", "paid.uribl.com", "evil.example"},
	}
	for _, tc := range cases {
		lookupZone := monitorLookupZone(tc.zone, tc.queryZone)
		want, err := dnsbl.Host(tc.kind, lookupZone, tc.target)
		if err != nil {
			t.Fatalf("%s dnsbl.Host: %v", tc.kind, err)
		}
		got, err := MonitorLookupHost(tc.kind, tc.zone, tc.queryZone, tc.target)
		if err != nil || got != want {
			t.Fatalf("%s monitor host = %q want %q err=%v", tc.kind, got, want, err)
		}
	}
}

func TestQueryListMonitorUsesPublicZoneDecoderForURIBLQueryZone(t *testing.T) {
	ctx := context.Background()
	const (
		publicZone = "multi.uribl.com"
		queryZone  = "paid.uribl.com"
		target     = "evil.example"
	)
	host, err := dnsbl.Host("domain", queryZone, target)
	if err != nil {
		t.Fatal(err)
	}
	resolver := mapResolver{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.1")},
	}}
	got := queryListMonitor(ctx, resolver, "domain", publicZone, queryZone, target)
	if got.Status != dnsbl.Error {
		t.Fatalf("status = %q want error (blocked query)", got.Status)
	}
	if got.ReturnCode != "127.0.0.1" {
		t.Fatalf("return code = %q", got.ReturnCode)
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
