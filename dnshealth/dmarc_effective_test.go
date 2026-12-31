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

func TestCheckDMARCWrongVersionValueMissing(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	domain := "wrongv.dmarc.test"
	stub.set(dmarcZone(domain), dns.TypeTXT, dmarcTXT(dmarcZone(domain), "v=dmarc1; p=reject"))
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, domain)
	if got.Status != models.DMARCStatusMissing {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCWrongVersionSubdomainFallsBackToOrg(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "mail.sub.wrongv.test"
	stub.set(dmarcZone(sub), dns.TypeTXT, dmarcTXT(dmarcZone(sub), "v=dmarc1; p=reject"))
	stub.set(dmarcZone("wrongv.test"), dns.TypeTXT, dmarcTXT(dmarcZone("wrongv.test"), "V=DMARC1; p=reject; rua=mailto:d@wrongv.test"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusOK || got.LookupSource != models.DMARCSourceOrganizational {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckDMARCOrgFallbackInheritsPNoneSubdomainNotEnforced(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	sub := "mail.noneorg.dmarc.test"
	stub.set(dmarcZone(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set(dmarcZone("dmarc.test"), dns.TypeTXT, dmarcTXT(dmarcZone("dmarc.test"), "v=DMARC1; p=none; rua=mailto:d@dmarc.test"))
	got := CheckDMARC(context.Background(), dnsbl.RecordNet{}, sub)
	if got.Status != models.DMARCStatusSubdomainNotEnforced || got.Parsed == nil {
		t.Fatalf("got %#v", got)
	}
	if !got.Parsed.SPDefault || got.Parsed.EffectiveFrom != "p" || got.Parsed.EffectiveP != "none" {
		t.Fatalf("parsed %#v", got.Parsed)
	}
}

func TestDmarcParsedFromRecordTabBeforeTag(t *testing.T) {
	raw := `v=DMARC1;\009p=none`
	rec, reason := ParseDMARCRecord(raw)
	if reason != "" || rec == nil {
		t.Fatalf("rec=%#v reason=%q", rec, reason)
	}
	parsed, _ := dmarcParsedFromRecord(rec, raw)
	if parsed == nil || parsed.PImplicit || parsed.P != "none" {
		t.Fatalf("parsed=%#v", parsed)
	}
}

func TestDmarcParsedExplicitAlignmentNotDefault(t *testing.T) {
	rec, _ := ParseDMARCRecord("v=DMARC1; p=none; adkim=r; aspf=r")
	parsed, _ := dmarcParsedFromRecord(rec, "v=DMARC1; p=none; adkim=r; aspf=r")
	if parsed.AdkimDefault || parsed.AspfDefault {
		t.Fatalf("defaults = %#v", parsed)
	}
}
