package dnshealth

import (
	"context"
	"testing"
	"time"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

func dmarcTXT(zone, record string) dnsReply {
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: []string{record},
		}},
	}
}

func dmarcZone(domain string) string {
	z := dmarcLookupName(domain)
	if !stringsHasSuffixDot(z) {
		z += "."
	}
	return z
}

func stringsHasSuffixDot(s string) bool {
	return len(s) > 0 && s[len(s)-1] == '.'
}

func TestCheckDMARCReject(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("reject.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=reject; rua=mailto:dmarc@reject.example.com"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "reject.example.com")
	if got.Status != models.DMARCStatusOK || got.Parsed == nil || got.Parsed.P != "reject" {
		t.Fatalf("got %#v", got)
	}
	if len(got.Parsed.Rua) != 1 {
		t.Fatalf("rua = %#v", got.Parsed.Rua)
	}
}

func TestCheckDMARCQuarantine(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("quar.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=quarantine"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "quar.example.com")
	if got.Status != models.DMARCStatusOK || got.Parsed.P != "quarantine" {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCNone(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("none.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=none"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "none.example.com")
	if got.Status != models.DMARCStatusNone {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCMissing(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	stub.set(dmarcZone("missing.dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "missing.dmarc.test")
	if got.Status != models.DMARCStatusMissing {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCOutOfOrderVersionAloneMissing(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	domain := "orderonly.dmarc.test"
	stub.set(dmarcZone(domain), dns.TypeTXT, dmarcTXT(dmarcZone(domain), "p=reject; v=DMARC1"))
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, domain)
	if got.Status != models.DMARCStatusMissing {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCOutOfOrderSubdomainFallsBackToOrg(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "mail.sub.orderorg.test"
	org := "orderorg.test"
	stub.set(dmarcZone(sub), dns.TypeTXT, dmarcTXT(dmarcZone(sub), "p=reject; v=DMARC1"))
	stub.set(dmarcZone(org), dns.TypeTXT, dmarcTXT(dmarcZone(org), "v=DMARC1; p=reject; rua=mailto:d@orderorg.test"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusOK || got.LookupSource != models.DMARCSourceOrganizational {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCValidPlusOutOfOrderTXTNotMultiple(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	domain := "mixedorder.dmarc.test"
	zone := dmarcZone(domain)
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=reject; rua=mailto:d@mixedorder.dmarc.test"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"p=none; v=DMARC1"}},
		},
	})
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, domain)
	if got.Status != models.DMARCStatusOK || got.Record != "v=DMARC1; p=reject; rua=mailto:d@mixedorder.dmarc.test" {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCLeadingSpaceVersionTagOK(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	domain := "spacev.dmarc.test"
	stub.set(dmarcZone(domain), dns.TypeTXT, dmarcTXT(dmarcZone(domain), " V=DMARC1; p=reject; rua=mailto:d@spacev.dmarc.test"))
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, domain)
	if got.Status != models.DMARCStatusOK {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCMultiple(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("multi.example.com")
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=none"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=reject"}},
		},
	})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "multi.example.com")
	if got.Status != models.DMARCStatusMultiple || got.RecordCount != 2 {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCInvalid(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("bad.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; pct=notanumber; p=none"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "bad.example.com")
	if got.Status != models.DMARCStatusInvalid || got.Reason != models.DMARCInvalidReasonBadPct {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCOrgFallback(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "mail.sub.dmarc.test"
	stub.set(dmarcZone(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
	orgZone := dmarcZone("dmarc.test")
	stub.set(orgZone, dns.TypeTXT, dmarcTXT(orgZone, "v=DMARC1; p=reject; rua=mailto:reports@dmarc.test"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusOK || got.LookupSource != models.DMARCSourceOrganizational || got.LookupHost != "dmarc.test" {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCTimeoutIsError(t *testing.T) {
	stub := &recordDNSStub{delay: 10 * time.Second}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("slow.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=none"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "slow.example.com")
	if got.Status != models.DMARCStatusError || got.Reason != models.DMARCErrorReasonTimeout {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCServFailOnOrgIsError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "sub.servfail.dmarc.test"
	stub.set(dmarcZone(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeServerFailure})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusError {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCPartialPctWarning(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("pct.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=reject; pct=25"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "pct.example.com")
	if got.Status != models.DMARCStatusOK || len(got.Warnings) != 1 || got.Warnings[0] != models.DMARCWarnPartialPct {
		t.Fatalf("got %#v", got)
	}
	if got.Parsed.Pct != 25 || got.Parsed.PctDefault {
		t.Fatalf("parsed pct = %#v", got.Parsed)
	}
}

func TestCheckDMARCWeakSPWarning(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("weaksp.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=reject; sp=none"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "weaksp.example.com")
	if len(got.Warnings) != 1 || got.Warnings[0] != models.DMARCWarnWeakSubdomainPolicy {
		t.Fatalf("got %#v", got)
	}
}

func TestParseDMARCRecordMissingP(t *testing.T) {
	_, reason := ParseDMARCRecord("v=DMARC1; fo=1")
	if reason != models.DMARCInvalidReasonMissingP {
		t.Fatalf("reason = %q", reason)
	}
}

func TestCheckDMARCEmptyDomain(t *testing.T) {
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "  ")
	if got.Status != models.DMARCStatusError || got.Reason != models.DMARCErrorReasonLookup {
		t.Fatalf("got %#v", got)
	}
}

func TestOrganizationalDomainInvalid(t *testing.T) {
	if _, ok := organizationalDomain("not a valid domain name!!!"); ok {
		t.Fatal("expected false")
	}
}

func TestCheckDMARCOnlyNonDMARCTXT(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("spfonly.example.com")
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: []string{"v=spf1 -all"},
		}},
	})
	stub.set(dmarcZone("example.com"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "spfonly.example.com")
	if got.Status != models.DMARCStatusMissing {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCLookupServFail(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("servfail.example.com")
	stub.set(zone, dns.TypeTXT, dnsReply{rcode: dns.RcodeServerFailure})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "servfail.example.com")
	if got.Status != models.DMARCStatusError || got.Reason != models.DMARCErrorReasonLookup {
		t.Fatalf("got %#v", got)
	}
}

func TestDmarcParsedFromRecordNil(t *testing.T) {
	parsed, warnings := dmarcParsedFromRecord(nil, "")
	if parsed != nil || warnings != nil {
		t.Fatalf("parsed=%#v warnings=%#v", parsed, warnings)
	}
}

func TestDmarcStatusFromPolicyUnknown(t *testing.T) {
	if got := dmarcStatusFromPolicy("bogus"); got != models.DMARCStatusInvalid {
		t.Fatalf("status = %q", got)
	}
}

func TestCheckDMARCWeakSPQuarantineWarning(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("weakspq.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=reject; sp=quarantine"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "weakspq.example.com")
	if len(got.Warnings) != 1 || got.Warnings[0] != models.DMARCWarnWeakSubdomainPolicy {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCBadPolicy(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := dmarcZone("badpolicy.example.com")
	stub.set(zone, dns.TypeTXT, dmarcTXT(zone, "v=DMARC1; p=monitor"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, "badpolicy.example.com")
	if got.Status != models.DMARCStatusInvalid || got.Reason != models.DMARCInvalidReasonBadPolicy {
		t.Fatalf("got %#v", got)
	}
}
