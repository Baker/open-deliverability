package dnsbl

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"
)

type recordDNSStub struct {
	mu      sync.Mutex
	replies map[string]dnsReply
	delay   time.Duration
}

type dnsReply struct {
	rcode   int
	answers []dns.RR
	noReply bool
}

func (s *recordDNSStub) key(qname string, qtype uint16) string {
	return strings.ToLower(qname) + "/" + dns.TypeToString[qtype]
}

func (s *recordDNSStub) set(qname string, qtype uint16, reply dnsReply) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.replies == nil {
		s.replies = map[string]dnsReply{}
	}
	s.replies[s.key(qname, qtype)] = reply
}

func (s *recordDNSStub) serveDNS(w dns.ResponseWriter, req *dns.Msg) {
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	s.mu.Lock()
	reply, ok := s.replies[s.key(req.Question[0].Name, req.Question[0].Qtype)]
	s.mu.Unlock()

	m := new(dns.Msg)
	m.SetReply(req)
	if !ok || reply.noReply {
		return
	}
	m.Rcode = reply.rcode
	m.Answer = reply.answers
	_ = w.WriteMsg(m)
}

func startRecordDNSStub(t *testing.T, stub *recordDNSStub) string {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	srv := &dns.Server{PacketConn: conn, Handler: dns.HandlerFunc(stub.serveDNS)}
	go func() { _ = srv.ActivateAndServe() }()
	t.Cleanup(func() { _ = srv.Shutdown() })
	return conn.LocalAddr().String()
}

func TestRecordNetRealNXDomainAndNodata(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	zone := "example.test."
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set("nodata."+zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set("txt."+zone, dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set("nodata-txt."+zone, dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
	stub.set("mx."+zone, dns.TypeMX, dnsReply{rcode: dns.RcodeNameError})
	stub.set("nodata-mx."+zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})

	net := RecordNet{}
	ctx := context.Background()
	if got := net.LookupA(ctx, zone); !got.IsNXDomain() {
		t.Fatalf("A nxdomain = %+v", got)
	}
	if got := net.LookupAAAA(ctx, "nodata."+zone); !got.IsNoData() {
		t.Fatalf("AAAA nodata = %+v", got)
	}
	if got := net.LookupTXT(ctx, "txt."+zone); !got.IsNXDomain() {
		t.Fatalf("TXT nxdomain = %+v", got)
	}
	if got := net.LookupTXT(ctx, "nodata-txt."+zone); !got.IsNoData() {
		t.Fatalf("TXT nodata = %+v", got)
	}
	if got := net.LookupMX(ctx, "mx."+zone); !got.IsNXDomain() {
		t.Fatalf("MX nxdomain = %+v", got)
	}
	if got := net.LookupMX(ctx, "nodata-mx."+zone); !got.IsNoData() {
		t.Fatalf("MX nodata = %+v", got)
	}

	ip := netip.MustParseAddr("203.0.113.10")
	ptrName, err := ptrQName(ip)
	if err != nil {
		t.Fatal(err)
	}
	stub.set(ptrName, dns.TypePTR, dnsReply{rcode: dns.RcodeNameError})
	stub.set("10.113.0.203.nodata.in-addr.arpa.", dns.TypePTR, dnsReply{rcode: dns.RcodeSuccess})

	if got := net.LookupPTR(ctx, ip); !got.IsNXDomain() {
		t.Fatalf("PTR nxdomain = %+v", got)
	}
	nodataIP := netip.MustParseAddr("203.0.113.11")
	stub.set("11.113.0.203.in-addr.arpa.", dns.TypePTR, dnsReply{rcode: dns.RcodeSuccess})
	if got := net.LookupPTR(ctx, nodataIP); !got.IsNoData() {
		t.Fatalf("PTR nodata = %+v", got)
	}
}

func TestRecordNetTimeoutThroughStub(t *testing.T) {
	stub := &recordDNSStub{delay: 5 * time.Second}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	start := time.Now()
	got := (RecordNet{}).LookupA(context.Background(), "slow.example.")
	if !got.IsTimeout() || time.Since(start) < recordLookupTimeout-time.Second {
		t.Fatalf("timeout = %+v elapsed=%s", got, time.Since(start))
	}
}

func TestRecordNetMXTXTAndAAAAFromStub(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	mxZone := "mx.example."
	stub.set(mxZone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: mxZone, Rrtype: dns.TypeMX, Class: dns.ClassINET, Ttl: 60},
			Preference: 10,
			Mx:         "mail.mx.example.",
		}},
	})
	txtZone := "txt.example."
	stub.set(txtZone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: txtZone, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 60},
			Txt: []string{"v=spf1 include:spf.example.com"},
		}},
	})
	aaaaZone := "v6.example."
	stub.set(aaaaZone, dns.TypeAAAA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: aaaaZone, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
			AAAA: net.ParseIP("2001:db8::5"),
		}},
	})
	ptrZone := "5.0.0.203.in-addr.arpa."
	stub.set(ptrZone, dns.TypePTR, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.PTR{
			Hdr: dns.RR_Header{Name: ptrZone, Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
			Ptr: "ptr.example.",
		}},
	})

	net := RecordNet{}
	ctx := context.Background()
	mx := net.LookupMX(ctx, "mx.example")
	if !mx.IsOK() || len(mx.Records) != 1 || mx.Records[0].Host != "mail.mx.example." {
		t.Fatalf("mx = %+v", mx)
	}
	txt := net.LookupTXT(ctx, "txt.example")
	if !txt.IsOK() || len(txt.Records) != 1 || txt.Records[0] != "v=spf1 include:spf.example.com" {
		t.Fatalf("txt = %+v", txt)
	}
	aaaa := net.LookupAAAA(ctx, "v6.example")
	if !aaaa.IsOK() || len(aaaa.Addrs) != 1 || aaaa.Addrs[0].String() != "2001:db8::5" {
		t.Fatalf("aaaa = %+v", aaaa)
	}
	ptr := net.LookupPTR(ctx, netip.MustParseAddr("203.0.0.5"))
	if !ptr.IsOK() || len(ptr.Names) != 1 || ptr.Names[0] != "ptr.example" {
		t.Fatalf("ptr = %+v", ptr)
	}
}

func TestFirstForwardErrorNilWhenErrorsLackErr(t *testing.T) {
	forwards := []FCrDNSForwardLookup{{Name: "x", Outcome: OutcomeError}}
	if firstForwardError(forwards) != nil {
		t.Fatal("expected nil err value")
	}
}

func TestAllNameserversInMissingFile(t *testing.T) {
	if got := allNameserversIn(filepath.Join(t.TempDir(), "missing.conf")); len(got) != 0 {
		t.Fatalf("missing = %v", got)
	}
}

func TestReadAllNameserversAndOutcomeErrorRcode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resolv.conf")
	if err := os.WriteFile(path, []byte("nameserver 127.0.0.53\nnameserver 192.0.2.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readAllNameservers(path)
	if err != nil || len(got) != 2 || got[0] != "127.0.0.53" {
		t.Fatalf("all = %v err=%v", got, err)
	}
	msg := &dns.Msg{Rcode: dns.RcodeServerFailure}
	out, err := outcomeFromExchange(msg, nil)
	if out != OutcomeError || err == nil {
		t.Fatalf("servfail = %v err=%v", out, err)
	}
}

func TestRecordNetAnswersFromStub(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	zone := "hit.example."
	stub.set(zone, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   net.IPv4(203, 0, 113, 5).To4(),
		}},
	})
	got := (RecordNet{}).LookupA(context.Background(), "hit.example")
	if !got.IsOK() || len(got.Addrs) != 1 || got.Addrs[0].String() != "203.0.113.5" {
		t.Fatalf("A = %+v", got)
	}
}

func TestLookupARejectsMalformedName(t *testing.T) {
	exchanged := false
	net := RecordNet{exchange: func(context.Context, string, uint16) (*dns.Msg, error) {
		exchanged = true
		return nil, nil
	}}
	got := net.LookupA(context.Background(), "   ")
	if got.Outcome != OutcomeError || got.IsNXDomain() || exchanged {
		t.Fatalf("malformed = %+v exchanged=%v", got, exchanged)
	}
}

func TestBlocklistFQDNKeepsSpaces(t *testing.T) {
	if blocklistFQDN(" host.example ") != " host.example ." {
		t.Fatalf("blocklist = %q", blocklistFQDN(" host.example "))
	}
	if recordFQDN("example.com") != "example.com." {
		t.Fatalf("record = %q", recordFQDN("example.com"))
	}
}

func TestOutcomeFromExchange(t *testing.T) {
	t.Parallel()
	msg := &dns.Msg{Rcode: dns.RcodeSuccess}
	out, err := outcomeFromExchange(msg, nil)
	if out != OutcomeNoData || err != nil {
		t.Fatalf("nodata = %v", out)
	}
	msg.Answer = []dns.RR{&dns.A{}}
	out, _ = outcomeFromExchange(msg, nil)
	if out != OutcomeOK {
		t.Fatalf("ok = %v", out)
	}
	msg.Rcode = dns.RcodeNameError
	msg.Answer = nil
	out, _ = outcomeFromExchange(msg, nil)
	if out != OutcomeNXDomain {
		t.Fatalf("nx = %v", out)
	}
}

func TestForwardConfirmedContinuesAfterForwardError(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("203.0.113.10")
	good := "good.example.com."
	bad := "bad.example.com."
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{bad, good}}},
		a: map[string]AAnswer{
			bad:  {lookupMeta: lookupMeta{Outcome: OutcomeTimeout, Err: context.DeadlineExceeded}},
			good: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{ip}},
		},
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if got.Status != FCrDNSForwardConfirmed || got.Confirmed != good {
		t.Fatalf("confirm = %+v", got)
	}
	if len(got.Forwards) != 2 {
		t.Fatalf("forwards = %+v", got.Forwards)
	}
}

func TestFCrDNSMismatchCarriesForwardAddrs(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("203.0.113.10")
	other := netip.MustParseAddr("203.0.113.99")
	host := "mail.example.com."
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host}}},
		a:   map[string]AAnswer{host: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{other}}},
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if got.Status != FCrDNSMismatch || len(got.Forwards) != 1 || len(got.Forwards[0].Addrs) != 1 {
		t.Fatalf("mismatch = %+v", got)
	}
	if got.Forwards[0].Addrs[0] != other {
		t.Fatalf("addrs = %v", got.Forwards[0].Addrs)
	}
}

func TestForwardConfirmedReverseDNSSkippedAddresses(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cases := []string{
		"10.0.0.1",
		"192.168.1.1",
		"127.0.0.1",
		"::1",
		"fd12::1",
		"fe80::1",
		"224.0.0.1",
		"0.0.0.0",
		"100.64.0.1",
		"::",
	}
	for _, s := range cases {
		addr := netip.MustParseAddr(s)
		script := &scriptedRecordLookup{
			ptr: map[string]PTRAnswer{addr.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{"x.example."}}},
		}
		got := ForwardConfirmedReverseDNS(ctx, script, addr)
		if got.Status != FCrDNSSkipped {
			t.Fatalf("%s = %+v", s, got)
		}
		if script.called != 0 {
			t.Fatalf("%s called %d", s, script.called)
		}
	}
}

func TestForwardConfirmedReverseDNSMissingPTR(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ip4 := netip.MustParseAddr("203.0.113.10")
	script4 := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeNoData}}},
	}
	got4 := ForwardConfirmedReverseDNS(ctx, script4, ip4)
	if got4.Status != FCrDNSMissing || got4.Status.String() != "missing" {
		t.Fatalf("ipv4 missing = %+v", got4)
	}

	ip6 := netip.MustParseAddr("2001:db8::10")
	script6 := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip6.String(): {lookupMeta: lookupMeta{Outcome: OutcomeNXDomain}}},
	}
	got6 := ForwardConfirmedReverseDNS(ctx, script6, ip6)
	if got6.Status != FCrDNSMissing || got6.Status.String() != "missing" {
		t.Fatalf("ipv6 missing = %+v", got6)
	}
}

func TestForwardConfirmedReverseDNSForwardConfirmed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ip4 := netip.MustParseAddr("203.0.113.10")
	host4 := "mail.example.com."
	script4 := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host4}}},
		a:   map[string]AAnswer{host4: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{ip4}}},
	}
	got4 := ForwardConfirmedReverseDNS(ctx, script4, ip4)
	if got4.Status != FCrDNSForwardConfirmed || got4.Status.String() != "forward_confirmed" || got4.Confirmed != host4 {
		t.Fatalf("ipv4 confirmed = %+v", got4)
	}

	ip6 := netip.MustParseAddr("2001:db8::1")
	host6 := "v6.example.com."
	script6 := &scriptedRecordLookup{
		ptr:  map[string]PTRAnswer{ip6.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host6}}},
		aaaa: map[string]AAAAAnswer{host6: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{ip6}}},
	}
	got6 := ForwardConfirmedReverseDNS(ctx, script6, ip6)
	if got6.Status != FCrDNSForwardConfirmed || got6.Status.String() != "forward_confirmed" {
		t.Fatalf("ipv6 confirmed = %+v", got6)
	}
}

func TestFCrDNSStatusConstants(t *testing.T) {
	t.Parallel()
	want := map[FCrDNSStatus]string{
		FCrDNSForwardConfirmed: "forward_confirmed",
		FCrDNSMissing:          "missing",
		FCrDNSMismatch:         "mismatch",
		FCrDNSError:            "error",
		FCrDNSSkipped:          "skipped",
	}
	for status, text := range want {
		if string(status) != text {
			t.Fatalf("%v = %q", status, text)
		}
	}
}

func TestForwardConfirmedReverseDNSErrorStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ip4 := netip.MustParseAddr("203.0.113.10")
	ptrFail := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeTimeout, Err: context.DeadlineExceeded}}},
	}
	got := ForwardConfirmedReverseDNS(ctx, ptrFail, ip4)
	if got.Status != FCrDNSError || got.FailedStage != "ptr" {
		t.Fatalf("ptr err = %+v", got)
	}

	host := "mail.example.com."
	fwdFail := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host}}},
		a:   map[string]AAnswer{host: {lookupMeta: lookupMeta{Outcome: OutcomeTimeout, Err: context.DeadlineExceeded}}},
	}
	got = ForwardConfirmedReverseDNS(ctx, fwdFail, ip4)
	if got.Status != FCrDNSError || got.FailedStage != "forward" {
		t.Fatalf("fwd err = %+v", got)
	}

	ip6 := netip.MustParseAddr("2001:db8::1")
	host6 := "v6.example.com."
	ptr6 := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip6.String(): {lookupMeta: lookupMeta{Outcome: OutcomeError, Err: fmt.Errorf("servfail")}}}}
	got = ForwardConfirmedReverseDNS(ctx, ptr6, ip6)
	if got.Status != FCrDNSError || got.FailedStage != "ptr" {
		t.Fatalf("ptr6 = %+v", got)
	}

	fwd6 := &scriptedRecordLookup{
		ptr:  map[string]PTRAnswer{ip6.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host6}}},
		aaaa: map[string]AAAAAnswer{host6: {lookupMeta: lookupMeta{Outcome: OutcomeError, Err: fmt.Errorf("servfail")}}},
	}
	got = ForwardConfirmedReverseDNS(ctx, fwd6, ip6)
	if got.Status != FCrDNSError || got.FailedStage != "forward" {
		t.Fatalf("fwd6 = %+v", got)
	}
}
