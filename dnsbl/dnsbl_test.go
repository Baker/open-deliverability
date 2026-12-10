package dnsbl

import (
	"context"
	"net"
	"net/netip"
	"testing"

	"app/dnsbl/resolvers"
)

type stubDNS struct {
	addrs []netip.Addr
	err   error
}

func (s stubDNS) Lookup(context.Context, string) ([]netip.Addr, error) {
	return s.addrs, s.err
}

func TestInterpretPrefersAListingOverAPolicyCode(t *testing.T) {
	result := Interpret([]netip.Addr{
		netip.MustParseAddr("127.255.255.254"),
		netip.MustParseAddr("127.0.0.4"),
	}, nil)
	if result.Status != Listed || result.ReturnCode != "127.0.0.4" {
		t.Fatalf("result = %+v", result)
	}
	if Interpret([]netip.Addr{netip.MustParseAddr("203.0.113.1")}, nil).Status != Error {
		t.Fatal("a public address is not a DNSBL answer")
	}
	if Interpret(nil, nil).Status != Clean {
		t.Fatal("an empty answer is clean")
	}
	if Interpret(nil, &net.DNSError{Err: "timeout", IsTimeout: true}).Status != Error {
		t.Fatal("a timeout is an error")
	}
}

func TestURIBLMultiDecodesTheReturnCode(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		code   string
		status string
		note   string
	}{
		{"127.0.0.1", Error, "query blocked"},
		{"127.0.0.2", Listed, "black"},
		{"127.0.0.4", Listed, "grey"},
		{"127.0.0.8", Listed, "red"},
		{"127.0.0.6", Listed, "black, grey"},
		{"127.0.0.14", Listed, "black, grey, red"},
	}
	for _, tc := range cases {
		result := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr(tc.code)}}, "domain", "multi.uribl.com", "example.com")
		if result.Status != tc.status || result.ReturnCode != tc.code || resolvers.Note("multi.uribl.com", result.ReturnCode) != tc.note {
			t.Fatalf("%s = %+v, note %q", tc.code, result, resolvers.Note("multi.uribl.com", result.ReturnCode))
		}
	}

	other := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}, "domain", "dbl.spamhaus.org", "example.com")
	if other.Status != Listed || resolvers.Note("dbl.spamhaus.org", other.ReturnCode) != "" {
		t.Fatalf("a non-URIBL 127.0.0.1 stays a listing: %+v", other)
	}

	mixed := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}, "domain", "Multi.URIBL.com.", "example.com")
	if mixed.Status != Error || resolvers.Note("Multi.URIBL.com.", mixed.ReturnCode) != "query blocked" {
		t.Fatalf("zone case = %+v", mixed)
	}
	for _, code := range []string{"127.255.255.2", "127.0.1.2", "203.0.113.2"} {
		if note := resolvers.Note("multi.uribl.com", code); note != "" {
			t.Fatalf("%s note = %q", code, note)
		}
	}
}

func TestSURBLMultiDecodesTheReturnCode(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		code   string
		status string
		note   string
	}{
		{"127.0.0.1", Error, "query blocked"},
		{"127.0.0.8", Listed, "PH"},
		{"127.0.0.80", Listed, "MW, ABUSE"},
		{"127.0.0.128", Listed, "CR"},
		{"127.0.0.254", Listed, "DM, PH, MW, CT, ABUSE, CR"},
		{"127.1.2.64", Listed, "ABUSE"},
	}
	for _, tc := range cases {
		result := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr(tc.code)}}, "domain", "multi.surbl.org", "example.com")
		if result.Status != tc.status || result.ReturnCode != tc.code || resolvers.Note("multi.surbl.org", result.ReturnCode) != tc.note {
			t.Fatalf("%s = %+v, note %q", tc.code, result, resolvers.Note("multi.surbl.org", result.ReturnCode))
		}
	}
	for _, code := range []string{"127.255.255.8", "203.0.113.8"} {
		if note := resolvers.Note("multi.surbl.org", code); note != "" {
			t.Fatalf("%s note = %q", code, note)
		}
	}
	policy := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.255.255.254")}}, "domain", "multi.surbl.org", "example.com")
	if policy.Status != Error || resolvers.Note("multi.surbl.org", policy.ReturnCode) != "" {
		t.Fatalf("policy = %+v", policy)
	}
	unused := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.2")}}, "domain", "multi.surbl.org", "example.com")
	if unused.Status != Listed || resolvers.Note("multi.surbl.org", unused.ReturnCode) != "" {
		t.Fatalf("unused bit = %+v", unused)
	}
	blocked := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}, "domain", "black.uribl.com", "example.com")
	if blocked.Status != Error || resolvers.Note("black.uribl.com", blocked.ReturnCode) != "query blocked" {
		t.Fatalf("black zone = %+v", blocked)
	}
	miss := Query(ctx, stubDNS{}, "domain", "multi.uribl.com", "example.com")
	if miss.Status != Clean || miss.ReturnCode != "" {
		t.Fatalf("nxdomain = %+v", miss)
	}
}

func TestRollupAndQuery(t *testing.T) {
	if Rollup(nil) != "unknown" || Rollup([]string{Clean}) != Clean {
		t.Fatal("rollup")
	}
	ctx := context.Background()
	if Query(ctx, stubDNS{}, "ip", "", "203.0.113.10").Status != Error {
		t.Fatal("missing zone")
	}
	if Query(ctx, stubDNS{}, "nope", "zen.spamhaus.org", "203.0.113.10").Status != Error {
		t.Fatal("unknown kind")
	}
	if Query(ctx, stubDNS{}, "ip", "zen.spamhaus.org", "not-an-ip").Status != Error {
		t.Fatal("bad address")
	}
	listed := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.2")}}, "domain", "dbl.spamhaus.org", "Example.COM.")
	if listed.Status != Listed {
		t.Fatalf("domain query = %+v", listed)
	}
	if _, err := reverseIP(netip.Addr{}); err == nil {
		t.Fatal("an invalid address has no reverse")
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := (Net{}).Lookup(cancelled, "example.com"); err == nil {
		t.Fatal("a cancelled lookup should fail")
	}
}
