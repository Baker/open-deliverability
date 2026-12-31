package dnshealth

import (
	"context"
	"testing"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

func TestCheckDMARCOrgFallbackSpNone(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "a.b.example.co.uk"
	stub.set(dmarcZone(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set(dmarcZone("example.co.uk"), dns.TypeTXT, dmarcTXT(dmarcZone("example.co.uk"), "v=DMARC1; p=reject; sp=none; rua=mailto:d@example.co.uk"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusSubdomainNotEnforced || got.Parsed == nil || got.Parsed.EffectiveP != "none" {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCOrgFallbackSpQuarantine(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "mail.sub.quar.test"
	stub.set(dmarcZone(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set(dmarcZone("quar.test"), dns.TypeTXT, dmarcTXT(dmarcZone("quar.test"), "v=DMARC1; p=reject; sp=quarantine"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusOK || got.Parsed.EffectiveP != "quarantine" {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCOrgFallbackSpAbsentInheritsP(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "mail.sub.dmarc.test"
	stub.set(dmarcZone(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dmarcTXT(dmarcZone("dmarc.test"), "v=DMARC1; p=reject; rua=mailto:reports@dmarc.test"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusOK || got.Parsed.EffectiveP != "reject" || got.Parsed.EffectiveFrom != "p" {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCDirectSubdomainRecordIgnoresSp(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "direct.sub.example.com"
	stub.set(dmarcZone(sub), dns.TypeTXT, dmarcTXT(dmarcZone(sub), "v=DMARC1; p=quarantine; sp=none"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusOK || got.Parsed.EffectiveP != "quarantine" || got.Parsed.AppliesToSubdomain {
		t.Fatalf("got %#v", got)
	}
}

func TestParseDMARCRuaOnlyImplicitNone(t *testing.T) {
	rec, reason := ParseDMARCRecord("v=DMARC1; rua=mailto:reports@example.com")
	if reason != "" || rec == nil || string(rec.Policy) != "none" {
		t.Fatalf("rec=%#v reason=%q", rec, reason)
	}
	_, rawReason := ParseDMARCRecord("v=DMARC1; rua=mailto:a@example.com")
	_ = rawReason
	parsed, _ := dmarcParsedFromRecord(rec, "v=DMARC1; rua=mailto:reports@example.com")
	if parsed == nil || !parsed.PImplicit {
		t.Fatalf("parsed=%#v", parsed)
	}
}

func TestParseDMARCSPTagCaseInsensitive(t *testing.T) {
	rec, reason := ParseDMARCRecord("v=DMARC1; p=reject; SP=none")
	if reason != "" || rec == nil || string(rec.SubdomainPolicy) != "none" {
		t.Fatalf("rec=%#v reason=%q", rec, reason)
	}
}

func TestDmarcParsedExplicitAlignmentNotDefault(t *testing.T) {
	rec, _ := ParseDMARCRecord("v=DMARC1; p=none; adkim=r; aspf=r")
	parsed, _ := dmarcParsedFromRecord(rec, "v=DMARC1; p=none; adkim=r; aspf=r")
	if parsed.AdkimDefault || parsed.AspfDefault {
		t.Fatalf("defaults = %#v", parsed)
	}
}
