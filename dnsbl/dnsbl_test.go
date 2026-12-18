package dnsbl

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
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
	multi := Interpret([]netip.Addr{
		netip.MustParseAddr("127.0.0.36"),
		netip.MustParseAddr("127.0.0.2"),
		netip.MustParseAddr("127.0.0.37"),
	}, nil)
	if multi.Status != Listed || multi.ReturnCode != "127.0.0.36" {
		t.Fatalf("multi-code = %+v", multi)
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
		result := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr(tc.code)}}, "domain", "multi.uribl.com", "", "example.com")
		if result.Status != tc.status || result.ReturnCode != tc.code || resolvers.Note("multi.uribl.com", result.ReturnCode) != tc.note {
			t.Fatalf("%s = %+v, note %q", tc.code, result, resolvers.Note("multi.uribl.com", result.ReturnCode))
		}
	}

	other := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}, "domain", "dbl.spamhaus.org", "", "example.com")
	if other.Status != Listed || resolvers.Note("dbl.spamhaus.org", other.ReturnCode) != "" {
		t.Fatalf("a non-URIBL 127.0.0.1 stays a listing: %+v", other)
	}

	mixed := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}, "domain", "Multi.URIBL.com.", "", "example.com")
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
		result := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr(tc.code)}}, "domain", "multi.surbl.org", "", "example.com")
		if result.Status != tc.status || result.ReturnCode != tc.code || resolvers.Note("multi.surbl.org", result.ReturnCode) != tc.note {
			t.Fatalf("%s = %+v, note %q", tc.code, result, resolvers.Note("multi.surbl.org", result.ReturnCode))
		}
	}
	for _, code := range []string{"127.255.255.8", "203.0.113.8"} {
		if note := resolvers.Note("multi.surbl.org", code); note != "" {
			t.Fatalf("%s note = %q", code, note)
		}
	}
	policy := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.255.255.254")}}, "domain", "multi.surbl.org", "", "example.com")
	if policy.Status != Error || resolvers.Note("multi.surbl.org", policy.ReturnCode) != "" {
		t.Fatalf("policy = %+v", policy)
	}
	unused := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.2")}}, "domain", "multi.surbl.org", "", "example.com")
	if unused.Status != Listed || resolvers.Note("multi.surbl.org", unused.ReturnCode) != "" {
		t.Fatalf("unused bit = %+v", unused)
	}
	blocked := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}, "domain", "black.uribl.com", "", "example.com")
	if blocked.Status != Error || resolvers.Note("black.uribl.com", blocked.ReturnCode) != "query blocked" {
		t.Fatalf("black zone = %+v", blocked)
	}
	miss := Query(ctx, stubDNS{}, "domain", "multi.uribl.com", "", "example.com")
	if miss.Status != Clean || miss.ReturnCode != "" {
		t.Fatalf("nxdomain = %+v", miss)
	}
}

func TestRollupAndQuery(t *testing.T) {
	if Rollup(nil) != "unknown" || Rollup([]string{Clean}) != Clean {
		t.Fatal("rollup")
	}
	if Rollup([]string{Clean, Error, Clean}) != Clean {
		t.Fatal("a failed lookup does not erase a clean answer")
	}
	if Rollup([]string{Error, Error}) != Error {
		t.Fatal("every lookup failed")
	}
	if Rollup([]string{Listed, Error}) != Listed {
		t.Fatal("a listing wins over a failed lookup")
	}
	ctx := context.Background()
	if Query(ctx, stubDNS{}, "ipv4", "", "", "203.0.113.10").Status != Error {
		t.Fatal("missing zone")
	}
	if Query(ctx, stubDNS{}, "nope", "zen.spamhaus.org", "", "203.0.113.10").Status != Error {
		t.Fatal("unknown kind")
	}
	if Query(ctx, stubDNS{}, "ipv4", "zen.spamhaus.org", "", "not-an-ip").Status != Error {
		t.Fatal("bad address")
	}
	listed := Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.2")}}, "domain", "dbl.spamhaus.org", "", "Example.COM.")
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

func TestLookupFailureDescribesTheError(t *testing.T) {
	if lookupFailure(context.DeadlineExceeded) != "timed out" {
		t.Fatal("deadline")
	}
	if lookupFailure(&net.DNSError{IsNotFound: true}) != "" {
		t.Fatal("not found")
	}
	if lookupFailure(&net.DNSError{IsTimeout: true}) != "timed out" {
		t.Fatal("dns timeout")
	}
	if lookupFailure(errors.New("nope")) != "nope" {
		t.Fatal("message")
	}
	if got := lookupFailure(errors.New(strings.Repeat("x", 200))); len(got) != 180 {
		t.Fatalf("truncated length = %d", len(got))
	}
}

func TestReputationCodesStayCleanWhenTheyAreNotAListing(t *testing.T) {
	ctx := context.Background()
	ask := func(zone, code string) Result {
		t.Helper()
		return Query(ctx, stubDNS{addrs: []netip.Addr{netip.MustParseAddr(code)}}, "ipv4", zone, "", "203.0.113.10")
	}
	white := ask("black.junkemailfilter.com", "127.0.0.1")
	if white.Status != Clean || resolvers.Note("black.junkemailfilter.com", white.ReturnCode) != "whitelist" {
		t.Fatalf("whitelist = %+v", white)
	}
	black := ask("black.junkemailfilter.com", "127.0.0.2")
	if black.Status != Listed || resolvers.Note("black.junkemailfilter.com", black.ReturnCode) != "blacklist" {
		t.Fatalf("blacklist = %+v", black)
	}
	neutral := ask("rep.mailspike.net", "127.0.0.15")
	if neutral.Status != Clean || resolvers.Note("rep.mailspike.net", neutral.ReturnCode) != "neutral" {
		t.Fatalf("neutral = %+v", neutral)
	}
	wave := ask("bl.mailspike.net", "127.0.0.2")
	if wave.Status != Listed || resolvers.Note("bl.mailspike.net", wave.ReturnCode) != "spam wave" {
		t.Fatalf("spam wave = %+v", wave)
	}
	score := ask("bl.score.senderscore.com", "127.0.0.6")
	if score.Status != Listed || resolvers.Note("bl.score.senderscore.com", score.ReturnCode) != "no auth, pristine" {
		t.Fatalf("sender score = %+v", score)
	}
	blocked := ask("bl.score.senderscore.com", "127.255.255.255")
	if blocked.Status != Error || resolvers.Note("bl.score.senderscore.com", blocked.ReturnCode) != "query blocked" {
		t.Fatalf("blocked query = %+v", blocked)
	}
}

type recordingDNS struct {
	host  string
	addrs []netip.Addr
}

func (r *recordingDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	r.host = host
	return r.addrs, nil
}

func TestQueryZoneIsLookedUpWhileThePublicZoneReadsTheAnswer(t *testing.T) {
	ctx := context.Background()
	dns := &recordingDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.2")}}
	result := Query(ctx, dns, "domain", "multi.uribl.com", "paid.uribl.test", "example.com")
	if result.Status != Listed || resolvers.Note("multi.uribl.com", result.ReturnCode) != "black" {
		t.Fatalf("result = %+v", result)
	}
	if dns.host != "example.com.paid.uribl.test" {
		t.Fatalf("host = %s", dns.host)
	}

	keyed := &recordingDNS{addrs: []netip.Addr{netip.MustParseAddr("127.0.0.11")}}
	policy := Query(ctx, keyed, "ipv4", "dynamic.mail.abusix.zone", "abc123.dynamic.mail.abusix.zone", "203.0.113.10")
	if policy.Status != Listed || resolvers.Note("dynamic.mail.abusix.zone", policy.ReturnCode) != "generic reverse DNS" {
		t.Fatalf("abusix = %+v", policy)
	}
	if keyed.host != "10.113.0.203.abc123.dynamic.mail.abusix.zone" {
		t.Fatalf("abusix host = %s", keyed.host)
	}
}
