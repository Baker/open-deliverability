package dnsbl

import (
	"context"
	"encoding/json"
	"errors"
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
	mu              sync.Mutex
	replies         map[string]dnsReply
	delay           time.Duration
	truncateUDPKeys map[string]bool
	truncateTCPKeys map[string]bool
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

func (s *recordDNSStub) setTruncateUDP(qname string, qtype uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.truncateUDPKeys == nil {
		s.truncateUDPKeys = map[string]bool{}
	}
	s.truncateUDPKeys[s.key(qname, qtype)] = true
}

func (s *recordDNSStub) setTruncateTCP(qname string, qtype uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.truncateTCPKeys == nil {
		s.truncateTCPKeys = map[string]bool{}
	}
	s.truncateTCPKeys[s.key(qname, qtype)] = true
}

func (s *recordDNSStub) serveDNS(w dns.ResponseWriter, req *dns.Msg) {
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	s.mu.Lock()
	key := s.key(req.Question[0].Name, req.Question[0].Qtype)
	reply, ok := s.replies[key]
	truncateUDP := s.truncateUDPKeys != nil && s.truncateUDPKeys[key]
	truncateTCP := s.truncateTCPKeys != nil && s.truncateTCPKeys[key]
	s.mu.Unlock()

	m := new(dns.Msg)
	m.SetReply(req)
	if !ok || reply.noReply {
		return
	}
	m.Rcode = reply.rcode
	m.Answer = reply.answers
	net := w.RemoteAddr().Network()
	if !truncateUDP && len(reply.answers) >= 8 && net == "udp" {
		m.Truncated = true
		m.Answer = nil
		_ = w.WriteMsg(m)
		return
	}
	if truncateUDP && net == "udp" {
		m.Truncated = true
		m.Truncate(512)
	}
	if truncateTCP && net == "tcp" {
		m.Truncated = true
	}
	_ = w.WriteMsg(m)
}

func startRecordDNSStubDual(t *testing.T, stub *recordDNSStub) string {
	t.Helper()
	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0}
	var (
		udpConn     *net.UDPConn
		tcpListener *net.TCPListener
		err         error
		port        int
	)
	for attempt := 0; attempt < 8; attempt++ {
		udpConn, err = net.ListenUDP("udp", addr)
		if err != nil {
			t.Fatal(err)
		}
		port = udpConn.LocalAddr().(*net.UDPAddr).Port
		tcpListener, err = net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		if err == nil {
			break
		}
		_ = udpConn.Close()
		udpConn = nil
		if attempt == 7 {
			t.Fatal(err)
		}
	}
	handler := dns.HandlerFunc(stub.serveDNS)
	udpSrv := &dns.Server{PacketConn: udpConn, Handler: handler}
	tcpSrv := &dns.Server{Listener: tcpListener, Handler: handler}
	go func() { _ = udpSrv.ActivateAndServe() }()
	go func() { _ = tcpSrv.ActivateAndServe() }()
	t.Cleanup(func() {
		_ = udpSrv.Shutdown()
		_ = tcpSrv.Shutdown()
	})
	return net.JoinHostPort("127.0.0.1", fmt.Sprint(port))
}

func startRecordDNSStub(t *testing.T, stub *recordDNSStub) string {
	t.Helper()
	return startRecordDNSStubDual(t, stub)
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
	out, err := outcomeFromExchange(msg, dns.TypeA, nil)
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
	out, err := outcomeFromExchange(msg, dns.TypeA, nil)
	if out != OutcomeNoData || err != nil {
		t.Fatalf("nodata = %v", out)
	}
	msg.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Rrtype: dns.TypeA, Class: dns.ClassINET}}}
	out, _ = outcomeFromExchange(msg, dns.TypeA, nil)
	if out != OutcomeOK {
		t.Fatalf("ok = %v", out)
	}
	zone := "alias.example."
	msg = &dns.Msg{
		Rcode: dns.RcodeSuccess,
		Answer: []dns.RR{&dns.CNAME{
			Hdr:    dns.RR_Header{Name: zone, Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: 60},
			Target: "target.example.",
		}},
	}
	out, _ = outcomeFromExchange(msg, dns.TypeA, nil)
	if out != OutcomeNoData {
		t.Fatalf("cname-only = %v", out)
	}
	msg.Rcode = dns.RcodeNameError
	msg.Answer = nil
	out, _ = outcomeFromExchange(msg, dns.TypeA, nil)
	if out != OutcomeNXDomain {
		t.Fatalf("nx = %v", out)
	}
}

func TestForwardConfirmedReverseDNSRootPTRMismatch(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("93.184.216.10")
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{"."}}},
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if got.Status != FCrDNSMismatch || len(got.Forwards) != 1 || got.Forwards[0].Name != "." {
		t.Fatalf("root ptr = %+v", got)
	}
}

func TestForwardConfirmedReverseDNSForwardLookupFailureModes(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("93.184.216.10")
	good := "good.example.com."
	bad := "bad.example.com."
	tests := []struct {
		name   string
		fwd    map[string]AAnswer
		alone  bool
		reason string
	}{
		{"servfail alone", map[string]AAnswer{bad: {lookupMeta: lookupMeta{Outcome: OutcomeError, Err: errors.New("dns: rcode SERVFAIL")}}}, true, "DNS server failed"},
		{"refused beside confirm", map[string]AAnswer{
			bad:  {lookupMeta: lookupMeta{Outcome: OutcomeError, Err: errors.New("dns: rcode REFUSED")}},
			good: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{ip}},
		}, false, "DNS lookup failed"},
		{"timeout alone", map[string]AAnswer{bad: {lookupMeta: lookupMeta{Outcome: OutcomeTimeout, Err: context.DeadlineExceeded}}}, true, "DNS lookup timed out"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			names := []string{bad}
			if !tc.alone {
				names = []string{bad, good}
			}
			script := &scriptedRecordLookup{
				ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: names}},
				a:   tc.fwd,
			}
			got := ForwardConfirmedReverseDNS(ctx, script, ip)
			if tc.alone {
				if got.Status != FCrDNSError || got.FailedStage != "forward" {
					t.Fatalf("got %+v", got)
				}
				if got.Forwards[0].ErrReason == "" || ClientDNSReasonString(got.Forwards[0].ErrReason) == "" {
					t.Fatalf("forward reason %+v", got.Forwards[0])
				}
				return
			}
			if got.Status != FCrDNSForwardConfirmed || !got.AnyForwardErrors {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestForwardConfirmedReverseDNSRootPTRWithConfirmingName(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("93.184.216.10")
	good := "mail.example.com."
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{".", good}}},
		a:   map[string]AAnswer{good: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{ip}}},
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if got.Status != FCrDNSForwardConfirmed || got.Confirmed != good {
		t.Fatalf("confirm = %+v", got)
	}
	if len(got.Forwards) != 2 {
		t.Fatalf("forwards = %+v", got.Forwards)
	}
}

func TestForwardConfirmedContinuesAfterForwardError(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("93.184.216.10")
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
	t.Run("ipv4", func(t *testing.T) {
		ip := netip.MustParseAddr("93.184.216.10")
		other := netip.MustParseAddr("93.184.216.99")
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
	})
	t.Run("ipv6", func(t *testing.T) {
		ip := netip.MustParseAddr("2606:4700::10")
		other := netip.MustParseAddr("2606:4700::99")
		host := "v6-mismatch.example.com."
		script := &scriptedRecordLookup{
			ptr:  map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host}}},
			aaaa: map[string]AAAAAnswer{host: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{other}}},
		}
		got := ForwardConfirmedReverseDNS(ctx, script, ip)
		if got.Status != FCrDNSMismatch || len(got.Forwards) != 1 || len(got.Forwards[0].Addrs) != 1 {
			t.Fatalf("mismatch = %+v", got)
		}
		if got.Forwards[0].Addrs[0] != other {
			t.Fatalf("addrs = %v", got.Forwards[0].Addrs)
		}
	})
}

func TestForwardConfirmedReverseDNSSkipsDocumentation(t *testing.T) {
	ctx := context.Background()
	for _, s := range []string{"203.0.113.10", "192.0.2.1", "198.51.100.1", "2001:db8::1"} {
		addr := netip.MustParseAddr(s)
		got := ForwardConfirmedReverseDNS(ctx, &scriptedRecordLookup{}, addr)
		if got.Status != FCrDNSSkipped || got.SkipKind != "documentation" {
			t.Fatalf("%s = %+v", s, got)
		}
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
		if got.Status != FCrDNSSkipped || got.SkipKind == "" {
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
	ip4 := netip.MustParseAddr("93.184.216.10")
	script4 := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeNoData}}},
	}
	got4 := ForwardConfirmedReverseDNS(ctx, script4, ip4)
	if got4.Status != FCrDNSMissing || got4.Status.String() != "missing" {
		t.Fatalf("ipv4 missing = %+v", got4)
	}

	ip6 := netip.MustParseAddr("2606:4700::10")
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
	ip4 := netip.MustParseAddr("93.184.216.10")
	host4 := "mail.example.com."
	script4 := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host4}}},
		a:   map[string]AAnswer{host4: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{ip4}}},
	}
	got4 := ForwardConfirmedReverseDNS(ctx, script4, ip4)
	if got4.Status != FCrDNSForwardConfirmed || got4.Status.String() != "forward_confirmed" || got4.Confirmed != host4 {
		t.Fatalf("ipv4 confirmed = %+v", got4)
	}

	ip6 := netip.MustParseAddr("2606:4700::1")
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
		FCrDNSPartialNoMatch:   "partial_no_match",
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
	ip4 := netip.MustParseAddr("93.184.216.10")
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

	ip6 := netip.MustParseAddr("2606:4700::1")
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

func TestRecordNetLargeTXTOverTCPAfterTruncate(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStubDual(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	zone := "bigtxt.example."
	chunks := []string{strings.Repeat("a", 200), strings.Repeat("b", 200), strings.Repeat("c", 200)}
	want := strings.Join(chunks, "")
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 60},
			Txt: chunks,
		}},
	})
	stub.setTruncateUDP(zone, dns.TypeTXT)

	got := (RecordNet{}).LookupTXT(context.Background(), "bigtxt.example")
	if !got.IsOK() || len(got.Records) != 1 || got.Records[0] != want {
		t.Fatalf("txt = %+v len=%d want=%d", got, len(got.Records[0]), len(want))
	}
}

func TestRecordNetCNAMEOnlyIsNoData(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	zone := "alias.example."
	stub.set(zone, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.CNAME{
			Hdr:    dns.RR_Header{Name: zone, Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: 60},
			Target: "target.example.",
		}},
	})
	got := (RecordNet{}).LookupA(context.Background(), "alias.example")
	if !got.IsNoData() {
		t.Fatalf("cname-only A = %+v", got)
	}
}

func TestExchangeRecordSERVFAILFailover(t *testing.T) {
	zone := "failover.example."
	bad := &recordDNSStub{}
	bad.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})
	badAddr := startRecordDNSStubDual(t, bad)

	good := &recordDNSStub{}
	good.set(zone, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   net.IPv4(198, 51, 100, 10).To4(),
		}},
	})
	goodAddr := startRecordDNSStubDual(t, good)

	msg := new(dns.Msg)
	msg.SetQuestion(zone, dns.TypeA)
	msg.SetEdns0(ednsUDPSize, false)
	reply, err := exchangeRecordWithServers(context.Background(), msg, []string{badAddr, goodAddr})
	if err != nil {
		t.Fatal(err)
	}
	out, wrap := outcomeFromExchange(reply, dns.TypeA, nil)
	if out != OutcomeOK || wrap != nil {
		t.Fatalf("outcome = %v err=%v", out, wrap)
	}
	addrs := parseA(reply)
	if len(addrs) != 1 || addrs[0].String() != "198.51.100.10" {
		t.Fatalf("addrs = %v", addrs)
	}
}

func TestPtrQNameIPv6UsesIP6Arpa(t *testing.T) {
	ip := netip.MustParseAddr("2001:db8::1")
	got, err := ptrQName(ip)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, ".ip6.arpa.") {
		t.Fatalf("ptr name = %q", got)
	}
}

func TestPtrQNameIPv4MappedUsesInAddr(t *testing.T) {
	mapped := netip.MustParseAddr("::ffff:203.0.113.10")
	got, err := ptrQName(mapped)
	if err != nil {
		t.Fatal(err)
	}
	if got != "10.113.0.203.in-addr.arpa." {
		t.Fatalf("ptr name = %q", got)
	}
}

func TestFCrDNSPTRForwardLookupCap(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("93.184.216.10")
	var names []string
	for i := range MaxFCrDNSPTRForwardLookups + 2 {
		names = append(names, fmt.Sprintf("ptr%d.example.com.", i))
	}
	a := make(map[string]AAnswer, len(names))
	for _, name := range names {
		a[name] = AAnswer{lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")}}
	}
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: names}},
		a:   a,
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if len(got.Names) != len(names) {
		t.Fatalf("names = %d", len(got.Names))
	}
	if len(got.Forwards) != MaxFCrDNSPTRForwardLookups {
		t.Fatalf("forwards = %d want %d", len(got.Forwards), MaxFCrDNSPTRForwardLookups)
	}
	if got.Status != FCrDNSPartialNoMatch || !got.Truncated || got.ErrReason != "" {
		t.Fatalf("status = %+v", got)
	}
}

func TestForwardConfirmedReverseDNSPartialNoMatchUncheckedWouldMatch(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("93.184.216.10")
	var names []string
	for i := range 12 {
		names = append(names, fmt.Sprintf("ptr%d.example.com.", i))
	}
	a := make(map[string]AAnswer, len(names))
	for _, name := range names[:MaxFCrDNSPTRForwardLookups] {
		a[name] = AAnswer{lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")}}
	}
	// Eleventh name (index 10) would forward-confirm, but we never look it up.
	a[names[10]] = AAnswer{lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{ip}}
	script := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: names}},
		a:   a,
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if got.Status != FCrDNSPartialNoMatch || got.Confirmed != "" {
		t.Fatalf("got %+v", got)
	}
}

func TestForwardConfirmedReverseDNSPartialNoMatchIPv6(t *testing.T) {
	ctx := context.Background()
	ip := netip.MustParseAddr("2606:4700::30")
	var names []string
	for i := range 12 {
		names = append(names, fmt.Sprintf("ptr%d.example.com.", i))
	}
	aaaa := make(map[string]AAAAAnswer, len(names))
	for _, name := range names[:MaxFCrDNSPTRForwardLookups] {
		aaaa[name] = AAAAAnswer{lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{netip.MustParseAddr("2606:4700::99")}}
	}
	script := &scriptedRecordLookup{
		ptr:  map[string]PTRAnswer{ip.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: names}},
		aaaa: aaaa,
	}
	got := ForwardConfirmedReverseDNS(ctx, script, ip)
	if got.Status != FCrDNSPartialNoMatch || !got.Truncated {
		t.Fatalf("got %+v", got)
	}
}

func TestFCrDNSResultJSONShape(t *testing.T) {
	result := FCrDNSResult{
		Status:      FCrDNSError,
		FailedStage: "forward",
		Err:         context.DeadlineExceeded,
		ErrReason:   plainDNSReason(context.DeadlineExceeded),
		Forwards: []FCrDNSForwardLookup{{
			Name:      "mail.example.",
			Outcome:   OutcomeTimeout,
			Err:       context.DeadlineExceeded,
			ErrReason: plainDNSReason(context.DeadlineExceeded),
		}},
	}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "{}") {
		t.Fatalf("json contains empty object: %s", text)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded["Err"]; ok {
		t.Fatalf("unexpected Err key: %v", decoded)
	}
	if decoded["error"] != "DNS lookup timed out" {
		t.Fatalf("error = %v", decoded["error"])
	}
	fwd := decoded["forwards"].([]any)[0].(map[string]any)
	if fwd["error"] != "DNS lookup timed out" {
		t.Fatalf("forward error = %v", fwd["error"])
	}
}

func TestExchangeRecordFailoverKeepsLastServerError(t *testing.T) {
	zone := "lasterr.example."
	msg := new(dns.Msg)
	msg.SetQuestion(zone, dns.TypeA)
	msg.SetEdns0(ednsUDPSize, false)

	_, err := exchangeRecordWithServers(context.Background(), msg, []string{"127.0.0.1:1", "127.0.0.1:2"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "127.0.0.1:2") {
		t.Fatalf("want last server in error, got %v", err)
	}
}

func TestExchangeRecordSkipsUnreachableNameserver(t *testing.T) {
	zone := "reachable.example."
	good := &recordDNSStub{}
	good.set(zone, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   net.IPv4(192, 0, 2, 5).To4(),
		}},
	})
	goodAddr := startRecordDNSStubDual(t, good)

	msg := new(dns.Msg)
	msg.SetQuestion(zone, dns.TypeA)
	msg.SetEdns0(ednsUDPSize, false)
	reply, err := exchangeRecordWithServers(context.Background(), msg, []string{"127.0.0.1:1", goodAddr})
	if err != nil {
		t.Fatal(err)
	}
	out, _ := outcomeFromExchange(reply, dns.TypeA, nil)
	if out != OutcomeOK {
		t.Fatalf("outcome = %v", out)
	}
}

func TestRecordNetRejectsInvalidQName(t *testing.T) {
	ctx := context.Background()
	net := RecordNet{}
	if got := net.LookupTXT(ctx, " "); got.Outcome != OutcomeError {
		t.Fatalf("txt outcome = %v", got.Outcome)
	}
	if got := net.LookupMX(ctx, ""); got.Outcome != OutcomeError {
		t.Fatalf("mx outcome = %v", got.Outcome)
	}
	if got := net.LookupA(ctx, "\t"); got.Outcome != OutcomeError {
		t.Fatalf("a outcome = %v", got.Outcome)
	}
	if got := net.LookupAAAA(ctx, ".."); got.Outcome != OutcomeError {
		t.Fatalf("aaaa outcome = %v", got.Outcome)
	}
}

func TestRecordNetLookupPTRInvalidAddress(t *testing.T) {
	got := RecordNet{}.LookupPTR(context.Background(), netip.Addr{})
	if got.Outcome != OutcomeError {
		t.Fatalf("outcome = %v", got.Outcome)
	}
}

func TestParseTXTSkipsNonTXTAnswers(t *testing.T) {
	msg := new(dns.Msg)
	msg.Answer = []dns.RR{
		&dns.A{Hdr: dns.RR_Header{Rrtype: dns.TypeA}, A: net.IPv4(1, 2, 3, 4).To4()},
		&dns.TXT{Txt: []string{"hello"}},
	}
	out := parseTXT(msg)
	if len(out) != 1 || out[0] != "hello" {
		t.Fatalf("txt = %#v", out)
	}
}

func TestParseMXSkipsNonMXAnswers(t *testing.T) {
	msg := new(dns.Msg)
	msg.Answer = []dns.RR{
		&dns.A{Hdr: dns.RR_Header{Rrtype: dns.TypeA}, A: net.IPv4(1, 2, 3, 4).To4()},
		&dns.MX{Mx: "mx.example.", Preference: 10},
	}
	out := parseMX(msg)
	if len(out) != 1 || out[0].Host != "mx.example." {
		t.Fatalf("mx = %#v", out)
	}
}

func TestExchangeRecordAllSERVFAILReturnsLastReply(t *testing.T) {
	zone := "allservfail.example."
	msg := new(dns.Msg)
	msg.SetQuestion(zone, dns.TypeA)
	msg.SetEdns0(ednsUDPSize, false)

	bad1 := &recordDNSStub{}
	bad1.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})
	addr1 := startRecordDNSStubDual(t, bad1)
	bad2 := &recordDNSStub{}
	bad2.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})
	addr2 := startRecordDNSStubDual(t, bad2)

	reply, err := exchangeRecordWithServers(context.Background(), msg, []string{addr1, addr2})
	if err != nil {
		t.Fatal(err)
	}
	out, _ := outcomeFromExchange(reply, dns.TypeA, nil)
	if out != OutcomeError {
		t.Fatalf("outcome = %v", out)
	}
}

func TestExchangeAtNameserverHonorsContextDeadline(t *testing.T) {
	stub := &recordDNSStub{delay: 3 * time.Second}
	server := startRecordDNSStubDual(t, stub)
	zone := "slow.example."
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess})

	msg := new(dns.Msg)
	msg.SetQuestion(zone, dns.TypeA)
	msg.SetEdns0(ednsUDPSize, false)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := exchangeAtNameserver(ctx, msg, server)
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestValidateDNSReplyRejectsNilReply(t *testing.T) {
	query := new(dns.Msg)
	query.SetQuestion("example.com.", dns.TypeA)
	if err := validateDNSReply(query, nil); err == nil {
		t.Fatal("expected nil reply error")
	}
}

func TestValidateDNSReplyRejectsMismatch(t *testing.T) {
	query := new(dns.Msg)
	query.Id = 42
	query.SetQuestion("example.com.", dns.TypeA)
	bad := new(dns.Msg)
	bad.Id = 43
	bad.SetQuestion("example.com.", dns.TypeA)
	if err := validateDNSReply(query, bad); err == nil {
		t.Fatal("expected id mismatch error")
	}
	bad.Id = 42
	bad.Question[0].Name = "other.example."
	if err := validateDNSReply(query, bad); err == nil {
		t.Fatal("expected question mismatch error")
	}
	bad.Question = nil
	if err := validateDNSReply(query, bad); err == nil {
		t.Fatal("expected missing reply question error")
	}
}

func TestRecordNetMXTruncatedOverTCPIsError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStubDual(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	zone := "manymx.example."
	var answers []dns.RR
	for i := range 24 {
		answers = append(answers, &dns.MX{
			Hdr:        dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET, Ttl: 60},
			Preference: uint16(i),
			Mx:         fmt.Sprintf("mx%02d.really-long-mail-hostname-label.example.", i),
		})
	}
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess, answers: answers})
	stub.setTruncateUDP(zone, dns.TypeMX)
	stub.setTruncateTCP(zone, dns.TypeMX)

	got := (RecordNet{}).LookupMX(context.Background(), "manymx.example")
	if got.IsOK() {
		t.Fatalf("truncated tcp reply must not succeed, got %+v hosts=%d", got, len(got.Records))
	}
}
