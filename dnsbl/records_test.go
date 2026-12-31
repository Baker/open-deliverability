package dnsbl

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"
)

type fakeRecordLookup struct {
	mx    MXAnswer
	txt   TXTAnswer
	ptr   PTRAnswer
	a     AAnswer
	aaaa  AAAAAnswer
	calls []string
}

func (f *fakeRecordLookup) LookupMX(ctx context.Context, name string) MXAnswer {
	f.calls = append(f.calls, "mx:"+name)
	return f.mx
}

func (f *fakeRecordLookup) LookupTXT(ctx context.Context, name string) TXTAnswer {
	f.calls = append(f.calls, "txt:"+name)
	return f.txt
}

func (f *fakeRecordLookup) LookupPTR(ctx context.Context, addr netip.Addr) PTRAnswer {
	f.calls = append(f.calls, "ptr:"+addr.String())
	return f.ptr
}

func (f *fakeRecordLookup) LookupA(ctx context.Context, name string) AAnswer {
	f.calls = append(f.calls, "a:"+name)
	return f.a
}

func (f *fakeRecordLookup) LookupAAAA(ctx context.Context, name string) AAAAAnswer {
	f.calls = append(f.calls, "aaaa:"+name)
	return f.aaaa
}

func TestClassifyLookupOutcomes(t *testing.T) {
	t.Parallel()
	ok, err := classifyLookup(nil, 1)
	if ok != OutcomeOK || err != nil {
		t.Fatalf("ok = %v err=%v", ok, err)
	}
	nodata, err := classifyLookup(nil, 0)
	if nodata != OutcomeNoData || err != nil {
		t.Fatalf("nodata = %v err=%v", nodata, err)
	}
	nx, err := classifyLookup(&net.DNSError{IsNotFound: true}, 0)
	if nx != OutcomeNXDomain || err == nil {
		t.Fatalf("nxdomain = %v err=%v", nx, err)
	}
	timeout, err := classifyLookup(context.DeadlineExceeded, 0)
	if timeout != OutcomeTimeout || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout = %v err=%v", timeout, err)
	}
	dnsTimeout, err := classifyLookup(&net.DNSError{IsTimeout: true}, 0)
	if dnsTimeout != OutcomeTimeout {
		t.Fatalf("dns timeout = %v err=%v", dnsTimeout, err)
	}
	other, err := classifyLookup(errors.New("boom"), 0)
	if other != OutcomeError || err == nil {
		t.Fatalf("error = %v err=%v", other, err)
	}
}

func TestOutcomeCheckers(t *testing.T) {
	t.Parallel()
	if !OutcomeNXDomain.IsNXDomain() || OutcomeNXDomain.IsOK() {
		t.Fatal("nxdomain checker")
	}
	if !OutcomeNoData.IsNoData() {
		t.Fatal("nodata checker")
	}
	if !OutcomeTimeout.IsTimeout() {
		t.Fatal("timeout checker")
	}
	if !OutcomeOK.IsOK() {
		t.Fatal("ok checker")
	}
}

func TestFQDN(t *testing.T) {
	t.Parallel()
	if fqdn("example.com") != "example.com." || fqdn("host.") != "host." {
		t.Fatalf("fqdn = %q %q", fqdn("example.com"), fqdn("host."))
	}
}

func TestRecordNetLookupMXThroughFakeHooks(t *testing.T) {
	mx := []*net.MX{{Host: "mail.example.com.", Pref: 10}}
	net := RecordNet{
		lookupMX: func(context.Context, *net.Resolver, string) ([]*net.MX, error) {
			return mx, nil
		},
	}
	got := net.LookupMX(context.Background(), "example.com")
	if !got.IsOK() || len(got.Records) != 1 || got.Records[0].Host != "mail.example.com." {
		t.Fatalf("mx = %+v", got)
	}
}

func TestRecordNetClassifiesNXDomainTXTAndNodataA(t *testing.T) {
	nx := RecordNet{
		lookupTXT: func(context.Context, *net.Resolver, string) ([]string, error) {
			return nil, &net.DNSError{Err: "no such host", IsNotFound: true}
		},
	}
	txt := nx.LookupTXT(context.Background(), "missing.example")
	if !txt.IsNXDomain() {
		t.Fatalf("txt nx = %+v", txt)
	}

	empty := RecordNet{
		lookupA: func(context.Context, *net.Resolver, string) ([]netip.Addr, error) {
			return nil, nil
		},
	}
	a := empty.LookupA(context.Background(), "example.com")
	if !a.IsNoData() {
		t.Fatalf("a nodata = %+v", a)
	}
}

func TestRecordNetClassifiesTimeoutOnPTR(t *testing.T) {
	slow := RecordNet{
		lookupPTR: func(ctx context.Context, _ *net.Resolver, _ string) ([]string, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}
	start := time.Now()
	ptr := slow.LookupPTR(context.Background(), netip.MustParseAddr("203.0.113.10"))
	elapsed := time.Since(start)
	if !ptr.IsTimeout() || elapsed < recordLookupTimeout-time.Second {
		t.Fatalf("ptr = %+v elapsed=%s", ptr, elapsed)
	}
}

func TestRecordNetAAAAAndMXAnswers(t *testing.T) {
	addr6 := netip.MustParseAddr("2001:db8::1")
	aaaa := RecordNet{
		lookupAAAA: func(context.Context, *net.Resolver, string) ([]netip.Addr, error) {
			return []netip.Addr{addr6}, nil
		},
	}
	gotAAAA := aaaa.LookupAAAA(context.Background(), "example.com")
	if !gotAAAA.IsOK() || len(gotAAAA.Addrs) != 1 || gotAAAA.Addrs[0] != addr6 {
		t.Fatalf("aaaa = %+v", gotAAAA)
	}

	addr4 := netip.MustParseAddr("203.0.113.1")
	a := RecordNet{
		lookupA: func(context.Context, *net.Resolver, string) ([]netip.Addr, error) {
			return []netip.Addr{addr4}, nil
		},
	}
	gotA := a.LookupA(context.Background(), "example.com")
	if !gotA.IsOK() || gotA.Addrs[0] != addr4 {
		t.Fatalf("a = %+v", gotA)
	}

	ptr := RecordNet{
		lookupPTR: func(context.Context, *net.Resolver, string) ([]string, error) {
			return []string{"mail.example.com."}, nil
		},
	}
	gotPTR := ptr.LookupPTR(context.Background(), netip.MustParseAddr("203.0.113.10"))
	if !gotPTR.IsOK() || gotPTR.Names[0] != "mail.example.com." {
		t.Fatalf("ptr = %+v", gotPTR)
	}
}

func TestFakeRecordLookupImplementsInterface(t *testing.T) {
	var lookup RecordLookup = &fakeRecordLookup{
		mx: MXAnswer{lookupMeta: lookupMeta{Outcome: OutcomeOK}, Records: []*net.MX{{Host: "mx.", Pref: 5}}},
	}
	got := lookup.LookupMX(context.Background(), "x")
	if !got.IsOK() {
		t.Fatalf("fake = %+v", got)
	}
}

type scriptedRecordLookup struct {
	ptr    map[string]PTRAnswer
	a      map[string]AAnswer
	aaaa   map[string]AAAAAnswer
	called int
}

func (s *scriptedRecordLookup) LookupMX(context.Context, string) MXAnswer {
	s.called++
	return MXAnswer{}
}
func (s *scriptedRecordLookup) LookupTXT(context.Context, string) TXTAnswer {
	s.called++
	return TXTAnswer{}
}
func (s *scriptedRecordLookup) LookupPTR(_ context.Context, addr netip.Addr) PTRAnswer {
	s.called++
	if s.ptr == nil {
		return PTRAnswer{}
	}
	if ans, ok := s.ptr[addr.String()]; ok {
		return ans
	}
	return PTRAnswer{lookupMeta: lookupMeta{Outcome: OutcomeNoData}}
}
func (s *scriptedRecordLookup) LookupA(_ context.Context, name string) AAnswer {
	s.called++
	if s.a == nil {
		return AAnswer{}
	}
	if ans, ok := s.a[name]; ok {
		return ans
	}
	if ans, ok := s.a[fqdn(name)]; ok {
		return ans
	}
	return AAnswer{lookupMeta: lookupMeta{Outcome: OutcomeNoData}}
}
func (s *scriptedRecordLookup) LookupAAAA(_ context.Context, name string) AAAAAnswer {
	s.called++
	if s.aaaa == nil {
		return AAAAAnswer{}
	}
	if ans, ok := s.aaaa[name]; ok {
		return ans
	}
	if ans, ok := s.aaaa[fqdn(name)]; ok {
		return ans
	}
	return AAAAAnswer{lookupMeta: lookupMeta{Outcome: OutcomeNoData}}
}

func TestForwardConfirmedReverseDNSSkippedForPrivateAndLoopback(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cases := []netip.Addr{
		netip.MustParseAddr("10.0.0.1"),
		netip.MustParseAddr("192.168.1.1"),
		netip.MustParseAddr("127.0.0.1"),
		netip.MustParseAddr("::1"),
		netip.MustParseAddr("fd00::1"),
	}
	for _, addr := range cases {
		script := &scriptedRecordLookup{
			ptr: map[string]PTRAnswer{
				addr.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{"should-not-use.example."}},
			},
		}
		got := ForwardConfirmedReverseDNS(ctx, script, addr)
		if got.Status != FCrDNSSkipped || got.Status.String() != "skipped" {
			t.Fatalf("%s status = %q", addr, got.Status)
		}
		if script.called != 0 {
			t.Fatalf("%s lookups = %d", addr, script.called)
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
	if got4.Status != FCrDNSForwardConfirmed || got4.Status.String() != "forward_confirmed" {
		t.Fatalf("ipv4 confirmed = %+v", got4)
	}
	if len(got4.Names) != 1 || got4.Names[0] != host4 {
		t.Fatalf("ipv4 names = %v", got4.Names)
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

func TestForwardConfirmedReverseDNSMismatch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ip4 := netip.MustParseAddr("203.0.113.10")
	other4 := netip.MustParseAddr("203.0.113.99")
	host4 := "wrong.example.com."
	script4 := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host4}}},
		a:   map[string]AAnswer{host4: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{other4}}},
	}
	got4 := ForwardConfirmedReverseDNS(ctx, script4, ip4)
	if got4.Status != FCrDNSMismatch || got4.Status.String() != "mismatch" {
		t.Fatalf("ipv4 mismatch = %+v", got4)
	}

	ip6 := netip.MustParseAddr("2001:db8::1")
	other6 := netip.MustParseAddr("2001:db8::2")
	host6 := "wrong6.example.com."
	script6 := &scriptedRecordLookup{
		ptr:  map[string]PTRAnswer{ip6.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host6}}},
		aaaa: map[string]AAAAAnswer{host6: {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Addrs: []netip.Addr{other6}}},
	}
	got6 := ForwardConfirmedReverseDNS(ctx, script6, ip6)
	if got6.Status != FCrDNSMismatch || got6.Status.String() != "mismatch" {
		t.Fatalf("ipv6 mismatch = %+v", got6)
	}
}

func TestForwardConfirmedReverseDNSError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ip4 := netip.MustParseAddr("203.0.113.10")
	ptrTimeout := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeTimeout, Err: context.DeadlineExceeded}}},
	}
	got := ForwardConfirmedReverseDNS(ctx, ptrTimeout, ip4)
	if got.Status != FCrDNSError || got.Status.String() != "error" {
		t.Fatalf("ptr timeout = %+v", got)
	}

	host := "mail.example.com."
	forwardTimeout := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeOK}, Names: []string{host}}},
		a:   map[string]AAnswer{host: {lookupMeta: lookupMeta{Outcome: OutcomeTimeout, Err: context.DeadlineExceeded}}},
	}
	got = ForwardConfirmedReverseDNS(ctx, forwardTimeout, ip4)
	if got.Status != FCrDNSError || got.Status.String() != "error" {
		t.Fatalf("forward timeout = %+v", got)
	}

	ptrErr := &scriptedRecordLookup{
		ptr: map[string]PTRAnswer{ip4.String(): {lookupMeta: lookupMeta{Outcome: OutcomeError, Err: errors.New("servfail")}}},
	}
	got = ForwardConfirmedReverseDNS(ctx, ptrErr, ip4)
	if got.Status != FCrDNSError || got.Status.String() != "error" || got.Err == nil {
		t.Fatalf("ptr error = %+v", got)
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
