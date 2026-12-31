package dnshealth

import (
	"context"
	"testing"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

func TestCheckPackage(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "pkg.example."
	stub.set(zone, dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(zone, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})

	got := Check(context.Background(), dnsbl.RecordNet{}, "pkg.example")
	if got.MX.Status != models.MXStatusNone && got.SPF.Status != models.SPFStatusNone {
		t.Fatalf("got = %#v", got)
	}
}
