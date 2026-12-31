package dnshealth

import (
	"context"
	"net"
	"testing"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

func TestIsSPFTXTRecordVariants(t *testing.T) {
	if isSPFTXTRecord("v=spf1 -all") != true {
		t.Fatal("expected valid SPF TXT")
	}
	if isSPFTXTRecord("v=spf1") != true {
		t.Fatal("expected bare version")
	}
	if isSPFTXTRecord("v=spf") || isSPFTXTRecord("v=spf1x -all") {
		t.Fatal("expected invalid variants to fail")
	}
}

func TestParseSPFTermsRejectsBadVersion(t *testing.T) {
	_, reason := parseSPFTerms("v=spf2 -all")
	if reason != models.SPFPermReasonSyntax {
		t.Fatalf("reason = %q", reason)
	}
}

func TestValidSPFLabelValidation(t *testing.T) {
	if validSPFPlainLabel("valid-label_1") != true {
		t.Fatal("expected plain label ok")
	}
	if validSPFPlainLabel("bad*label") != false {
		t.Fatal("expected invalid plain label")
	}
	if validSPFMacroLabel("%{d}") != true {
		t.Fatal("expected macro label ok")
	}
	if validSPFMacroLabel("") != false {
		t.Fatal("expected empty macro label to fail")
	}
	if validSPFMacroLabel("%{") != false || validSPFMacroLabel("%{broken") != false {
		t.Fatal("expected unclosed macro to fail")
	}
	if validSPFMacroDelimiter("%{}") != false || validSPFMacroDelimiter("%{toolongmacrothatexceedsfourtycharactershere}") != false {
		t.Fatal("expected invalid delimiters to fail")
	}
	if validSPFMacroDelimiter("%{d!}") != false {
		t.Fatal("expected bad macro characters to fail")
	}
	if validSPFMacroLabel("x%{!}") != false {
		t.Fatal("expected invalid macro in label to fail")
	}
	if validSPFMacroLabel("bad*char") != false {
		t.Fatal("expected invalid literal in macro label to fail")
	}
	if validSPFMacroDelimiter("%{d}") != true {
		t.Fatal("expected valid macro delimiter")
	}
	if validSPFAMechValue("") != false {
		t.Fatal("expected empty a/mx value to fail")
	}
}

func TestPolicyRankDefault(t *testing.T) {
	if policyRank("not-a-policy") != 0 {
		t.Fatal("expected default policy rank")
	}
}

func TestSpfChainChildNilChain(t *testing.T) {
	if spfChainChild(nil, "example.com") != nil {
		t.Fatal("expected nil child")
	}
	chain := &models.DNSHealthSPFNode{Children: []models.DNSHealthSPFNode{{Domain: "other.example"}}}
	if spfChainChild(chain, "missing.example") != nil {
		t.Fatal("expected no matching child")
	}
}

func TestResolveRedirectWarningTermsUsesChainChild(t *testing.T) {
	chain := &models.DNSHealthSPFNode{
		Children: []models.DNSHealthSPFNode{{
			Domain: "plus.target.example",
			Record: "v=spf1 +all",
		}},
	}
	eval := &spfEvalCtx{lookup: dnsbl.RecordNet{}}
	visited := map[string]bool{"root.example": true}
	terms, ok := eval.resolveRedirectWarningTerms(context.Background(), "plus.target.example", chain, visited)
	if !ok || !termsHaveAll(terms) {
		t.Fatalf("terms=%#v ok=%v", terms, ok)
	}
}

func TestStampTermSkipsZeroAdded(t *testing.T) {
	eval := &spfEvalCtx{}
	node := &models.DNSHealthSPFNode{CumulativeLookups: 3}
	eval.stampTerm(node, 1, 0)
	if node.LookupContribution != 0 || node.CumulativeLookups != 3 {
		t.Fatalf("node=%#v", node)
	}
}

func TestCheckSPFAMechAAAALookupError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "aaaafail.example."
	target := "void.aaaafail.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a:void.aaaafail.example -all"))
	stub.set(target, dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
	stub.set(target, dns.TypeAAAA, dnsReply{rcode: dns.RcodeServerFailure})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "aaaafail.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMXHostALookupError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxahostfail.example."
	hostZone := "mx.mxahostfail.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: hostZone,
		}},
	})
	stub.set(hostZone, dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})
	stub.set(hostZone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeNameError})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxahostfail.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("got = %+v", got)
	}
}

func TestClassifyMXRecordsEmptyInput(t *testing.T) {
	got := classifyMXRecords(nil)
	if got.Status != models.MXStatusError {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestResolveRedirectWarningTermsLookupFailure(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	target := "bad.warn.example."
	stub.set(target, dns.TypeTXT, dnsReply{rcode: dns.RcodeServerFailure})
	eval := &spfEvalCtx{lookup: dnsbl.RecordNet{}}
	visited := map[string]bool{"root.example": true}
	_, ok := eval.resolveRedirectWarningTerms(context.Background(), "bad.warn.example", nil, visited)
	if ok {
		t.Fatal("expected lookup failure")
	}
}

func TestResolveRedirectWarningTermsMultipleSPF(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	target := "multi.warn.example."
	stub.set(target, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			spfTXT(target, "v=spf1 -all").answers[0],
			spfTXT(target, "v=spf1 ip4:203.0.113.1 -all").answers[0],
		},
	})
	eval := &spfEvalCtx{lookup: dnsbl.RecordNet{}}
	visited := map[string]bool{"root.example": true}
	_, ok := eval.resolveRedirectWarningTerms(context.Background(), "multi.warn.example", nil, visited)
	if ok {
		t.Fatal("expected multiple SPF at redirect target")
	}
}

func TestFollowRedirectWarningTermsStopsWithoutAll(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	target := "nall.warn.example."
	stub.set(target, dns.TypeTXT, spfTXT(target, "v=spf1 ip4:203.0.113.10"))
	eval := &spfEvalCtx{lookup: dnsbl.RecordNet{}}
	visited := map[string]bool{"root.warn.example": true}
	chain := &models.DNSHealthSPFNode{
		Children: []models.DNSHealthSPFNode{{
			Domain: "nall.warn.example",
			Record: "v=spf1 ip4:203.0.113.10",
		}},
	}
	terms, ok := eval.resolveRedirectWarningTerms(context.Background(), "nall.warn.example", chain, visited)
	if !ok || termsHaveAll(terms) {
		t.Fatalf("terms=%#v ok=%v", terms, ok)
	}
}

func TestCheckSPFMXMechanismMacroChild(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxmacro.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx:%{d} -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxmacro.example")
	if got.Status != models.SPFStatusOK || got.Chain == nil || len(got.Chain.Children) != 1 || !got.Chain.Children[0].MacroUnevaluated {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMXNoRecordsVoid(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxnodata.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{rcode: dns.RcodeNameError})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxnodata.example")
	if got.Status != models.SPFStatusOK || got.VoidCount != 1 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMXSkipsNullHost(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxnullonly.example."
	hostZone := "real.mxnullonly.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.MX{Hdr: dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 0, Mx: "."},
			&dns.MX{Hdr: dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 10, Mx: hostZone},
		},
	})
	stub.set(hostZone, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: hostZone, Rrtype: dns.TypeA, Class: dns.ClassINET},
			A:   net.IPv4(198, 51, 100, 10).To4(),
		}},
	})
	stub.set(hostZone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeNameError})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxnullonly.example")
	if got.Status != models.SPFStatusOK {
		t.Fatalf("got = %+v", got)
	}
}

func TestStampTermMarksExceedsLookupLimit(t *testing.T) {
	eval := &spfEvalCtx{dnsLookups: spfMaxDNSLookups + 1}
	node := &models.DNSHealthSPFNode{}
	eval.stampTerm(node, 0, 1)
	if !node.ExceedsLookupLimit {
		t.Fatalf("node=%#v", node)
	}
}

func TestClassifyMXRecordsWhitespaceHost(t *testing.T) {
	got := classifyMXRecords([]*net.MX{{Pref: 10, Host: "   "}})
	if got.Status != models.MXStatusError || got.Reason != models.MXErrorReasonInvalidNullMX {
		t.Fatalf("status = %#v", got)
	}
}

func TestAddrStringsEmptyAddrs(t *testing.T) {
	if got := addrStrings(nil); got != nil {
		t.Fatalf("got = %#v", got)
	}
}

func TestClassifyMXRecordsTieBreaksByHost(t *testing.T) {
	got := classifyMXRecords([]*net.MX{
		{Pref: 10, Host: "z.mail.example."},
		{Pref: 10, Host: "a.mail.example."},
	})
	if got.Status != models.MXStatusOK || len(got.Records) != 2 || got.Records[0].Host != "a.mail.example" {
		t.Fatalf("records = %#v", got.Records)
	}
}

func TestDmarcInvalidReasonNilError(t *testing.T) {
	if dmarcInvalidReason(nil) != "" {
		t.Fatal("expected empty reason")
	}
}
