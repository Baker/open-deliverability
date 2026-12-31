package dnshealth

import (
	"context"
	"testing"
	"time"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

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
	if got.Status != models.MXStatusNone {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestCheckMXNoneNoData(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "nodata.example."
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})

	got := CheckMX(context.Background(), dnsbl.RecordNet{}, "nodata.example")
	if got.Status != models.MXStatusNone {
		t.Fatalf("status = %q", got.Status)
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
