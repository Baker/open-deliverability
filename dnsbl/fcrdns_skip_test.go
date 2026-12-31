package dnsbl

import (
	"context"
	"fmt"
	"net/netip"
	"testing"

	"github.com/miekg/dns"
)

func TestForwardConfirmedReverseDNSSkipsBenchmarkingRange(t *testing.T) {
	ctx := context.Background()
	for _, s := range []string{"198.18.0.10", "198.19.255.1", "2001:2::1"} {
		addr := netip.MustParseAddr(s)
		got := ForwardConfirmedReverseDNS(ctx, &scriptedRecordLookup{}, addr)
		if got.Status != FCrDNSSkipped {
			t.Fatalf("%s = %+v", s, got)
		}
	}
}

func TestForwardConfirmedReverseDNSSkipsBroadcastNotReserved(t *testing.T) {
	ctx := context.Background()
	addr := netip.MustParseAddr("255.255.255.255")
	got := ForwardConfirmedReverseDNS(ctx, &scriptedRecordLookup{}, addr)
	if got.Status != FCrDNSSkipped || got.SkipKind != "broadcast" {
		t.Fatalf("got %+v", got)
	}
}

func TestForwardConfirmedReverseDNSSkipsAdditionalSpecialRanges(t *testing.T) {
	ctx := context.Background()
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{"93.184.216.10": {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{"x.example."}}},
	}
	for _, tc := range []struct {
		addr string
		kind string
	}{
		{"3fff::1", "documentation"},
		{"100::1", "reserved"},
		{"fec0::1", "non-public"},
		{"::ffff:0:93.184.216.20", "non-public"},
		{"64:ff9b:1::1", "reserved"},
		{"2001:10::1", "reserved"},
		{"5f00::1", "reserved"},
		{"::192.0.2.1", "reserved"},
		{"192.0.0.5", "reserved"},
		{"192.88.99.1", "reserved"},
		{"250.0.0.1", "reserved"},
	} {
		t.Run(tc.addr, func(t *testing.T) {
			addr := netip.MustParseAddr(tc.addr)
			got := ForwardConfirmedReverseDNS(ctx, script, addr)
			if got.Status != FCrDNSSkipped || got.SkipKind != tc.kind {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestForwardConfirmedReverseDNSIPv6PartialPTRList(t *testing.T) {
	ctx := context.Background()
	t.Setenv("DNSBL_NAMESERVER", startSeedLikeStub(t, func(stub *recordDNSStub) {
		monitor := netip.MustParseAddr("2606:4700::15")
		zone, err := PTRZone(monitor)
		if err != nil {
			t.Fatal(err)
		}
		var targets []string
		for i := range 12 {
			targets = append(targets, fmt.Sprintf("ptr%d.example.com.", i))
		}
		answers := make([]dns.RR, 0, len(targets))
		for _, target := range targets {
			answers = append(answers, &dns.PTR{
				Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
				Ptr: target,
			})
		}
		stub.set(zone, dns.TypePTR, dnsReply{rcode: dns.RcodeSuccess, answers: answers})
		for i := range 12 {
			name := fmt.Sprintf("ptr%d.example.com.", i)
			addr := netip.MustParseAddr("2606:4700::99")
			if i == 0 {
				addr = monitor
			}
			stub.set(name, dns.TypeAAAA, dnsReply{
				rcode: dns.RcodeSuccess,
				answers: []dns.RR{&dns.AAAA{
					Hdr:  dns.RR_Header{Name: name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
					AAAA: addr.AsSlice(),
				}},
			})
		}
	}))
	got := ForwardConfirmedReverseDNS(ctx, RecordNet{}, netip.MustParseAddr("2606:4700::15"))
	if got.Status != FCrDNSForwardConfirmed || got.Confirmed != "ptr0.example.com" {
		t.Fatalf("got %+v", got)
	}
}

func startSeedLikeStub(t *testing.T, setup func(*recordDNSStub)) string {
	t.Helper()
	stub := &recordDNSStub{}
	setup(stub)
	return startRecordDNSStubDual(t, stub)
}

func TestForwardConfirmedReverseDNSChecksAnycast192000910(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("192.0.0.9")
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeNoData}}},
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if got.Status != FCrDNSMissing {
		t.Fatalf("got %+v", got)
	}
	if script.called == 0 {
		t.Fatal("expected PTR lookup")
	}
}

func TestPTRAnswerTimeout(t *testing.T) {
	ans := PTRAnswerTimeout(context.DeadlineExceeded)
	if ans.Outcome != OutcomeTimeout || !ptrOutcomeFailed(ans) {
		t.Fatalf("got %+v", ans)
	}
}

func TestForwardConfirmedReverseDNSIPv4MappedUnmapped(t *testing.T) {
	ctx := context.Background()
	public := netip.MustParseAddr("93.184.216.20")
	mappedPublic := netip.MustParseAddr("::ffff:93.184.216.20")
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{
			public.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{"mail-mapped.example."}},
		},
		a: map[string]AAnswer{
			"mail-mapped.example.": {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{public}},
		},
	}
	got := ForwardConfirmedReverseDNS(ctx, script, mappedPublic)
	if got.Status != FCrDNSForwardConfirmed || got.Confirmed != "mail-mapped.example." {
		t.Fatalf("public mapped: got %+v", got)
	}

	mappedPrivate := netip.MustParseAddr("::ffff:10.0.0.5")
	got = ForwardConfirmedReverseDNS(ctx, script, mappedPrivate)
	if got.Status != FCrDNSSkipped || got.SkipKind != "private" {
		t.Fatalf("private mapped: got %+v", got)
	}

	translated := netip.MustParseAddr("::ffff:0:93.184.216.20")
	got = ForwardConfirmedReverseDNS(ctx, script, translated)
	if got.Status != FCrDNSSkipped || got.SkipKind != "non-public" {
		t.Fatalf("translated: got %+v", got)
	}
}
