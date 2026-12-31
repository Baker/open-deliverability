package dnshealth

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

func fallbackStates(got models.DNSHealthMX) (a, aaaa string) {
	if got.Fallback == nil {
		return "", ""
	}
	return got.Fallback.A.State, got.Fallback.AAAA.State
}

func TestCheckMXOK(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "ok.example."
	stub.set(zone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.MX{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 20, Mx: "mail.example."},
			&dns.MX{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 10, Mx: "mx.example."},
		},
	})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "ok.example")
	if got.Status != models.MXStatusOK {
		t.Fatalf("status = %q", got.Status)
	}
	if len(got.Records) != 2 || got.Records[0].Host != "mx.example" || got.Records[0].Priority != 10 {
		t.Fatalf("records = %#v", got.Records)
	}
}

func TestCheckMXNoneNXDomain(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "none.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeNameError})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "none.example")
	if got.Status != models.MXStatusNone || got.Reason != models.MXNoneReasonNXDomain {
		t.Fatalf("status = %+v", got)
	}
}

func TestCheckMXNoneNoData(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "nodata.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "nodata.example")
	if got.Status != models.MXStatusNone || got.Reason != models.MXNoneReasonNoData {
		t.Fatalf("status = %+v", got)
	}
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyAbsent || aaaa != models.FallbackFamilyAbsent {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
}

func TestCheckMXNoDataReportsAFallback(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "fallback.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeA, Class: dns.ClassINET},
			A:   net.IPv4(203, 0, 113, 5).To4(),
		}},
	})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "fallback.example")
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyPresent || aaaa != models.FallbackFamilyAbsent {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
	if len(got.Fallback.A.Addrs) != 1 || got.Fallback.A.Addrs[0] != "203.0.113.5" {
		t.Fatalf("addrs = %#v", got.Fallback.A.Addrs)
	}
}

func TestCheckMXNoDataFallbackAAAAOnly(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "fallback-v6.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeAAAA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: zone, Rrtype: dns.TypeAAAA, Class: dns.ClassINET},
			AAAA: net.ParseIP("2001:db8::1"),
		}},
	})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "fallback-v6.example")
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyAbsent || aaaa != models.FallbackFamilyPresent {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
	if got.Fallback.AAAA.Addrs[0] != "2001:db8::1" {
		t.Fatalf("aaaa = %#v", got.Fallback.AAAA.Addrs)
	}
}

func TestCheckMXNoDataFallbackBothServFail(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "both-servfail.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeServerFailure})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "both-servfail.example")
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyUnchecked || aaaa != models.FallbackFamilyUnchecked {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
}

func TestCheckMXNoDataFallbackARefused(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "a-refused.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeRefused})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "a-refused.example")
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyUnchecked || aaaa != models.FallbackFamilyAbsent {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
}

func TestCheckMXNoDataFallbackUnknownOnATimeout(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "fallback-timeout.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess, delay: 5 * time.Second})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})

	start := time.Now()
	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "fallback-timeout.example")
	if time.Since(start) < 3*time.Second {
		t.Fatalf("expected fallback lookup timeout, elapsed %s", time.Since(start))
	}
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyUnchecked || aaaa != models.FallbackFamilyAbsent {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
}

func TestCheckMXNoDataFallbackAAAAServFailOnly(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "aaaa-servfail.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeServerFailure})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "aaaa-servfail.example")
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyAbsent || aaaa != models.FallbackFamilyUnchecked {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
}

func TestCheckMXNoDataFallbackPartialAFailAAAAOK(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "partial-v6.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})
	stub.set(zone, dns.TypeAAAA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: zone, Rrtype: dns.TypeAAAA, Class: dns.ClassINET},
			AAAA: net.ParseIP("2001:db8::9"),
		}},
	})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "partial-v6.example")
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyUnchecked || aaaa != models.FallbackFamilyPresent {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
}

func TestCheckMXNoDataFallbackTruncatedA(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "trunc-a.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.setTruncateUDP(zone, dns.TypeA)
	stub.setTruncateTCP(zone, dns.TypeA)

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "trunc-a.example")
	a, aaaa := fallbackStates(got)
	if a != models.FallbackFamilyUnchecked || aaaa != models.FallbackFamilyAbsent {
		t.Fatalf("fallback = %#v", got.Fallback)
	}
}

func TestCheckMXMixedNullMXIsError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "mixed.example."
	stub.set(zone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.MX{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 0, Mx: "."},
			&dns.MX{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 10, Mx: "mail.example."},
		},
	})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "mixed.example")
	if got.Status != models.MXStatusError || got.Reason != models.MXErrorReasonMixedNullMX {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckMXInvalidNullMXPriorityIsError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "bad-null.example."
	stub.set(zone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: ".",
		}},
	})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "bad-null.example")
	if got.Status != models.MXStatusError || got.Reason != models.MXErrorReasonInvalidNullMX {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckMXDuplicateNullMXIsError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "two-null.example."
	stub.set(zone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.MX{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 0, Mx: "."},
			&dns.MX{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 0, Mx: "."},
		},
	})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "two-null.example")
	if got.Status != models.MXStatusError || got.Reason != models.MXErrorReasonInvalidNullMX {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckMXNullMX(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "null.example."
	stub.set(zone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 0,
			Mx:         ".",
		}},
	})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "null.example")
	if got.Status != models.MXStatusNullMX {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestCheckMXErrorOnTimeout(t *testing.T) {
	stub := &recordDNSStub{delay: 5 * time.Second}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)

	start := time.Now()
	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "slow.example")
	if got.Status != models.MXStatusError {
		t.Fatalf("status = %q, want error not none", got.Status)
	}
	if time.Since(start) < 3*time.Second {
		t.Fatalf("expected lookup timeout, elapsed %s", time.Since(start))
	}
}

func TestCheckMXErrorOnInvalidName(t *testing.T) {
	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "   ")
	if got.Status != models.MXStatusError {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestCheckMXErrorOnLookupErrorOutcome(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "bogus.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess, noReply: true})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "bogus.example")
	if got.Status != models.MXStatusError {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestCheckMXErrorOnServFail(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "fail.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeServerFailure})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "fail.example")
	if got.Status != models.MXStatusError {
		t.Fatalf("status = %q", got.Status)
	}
}
