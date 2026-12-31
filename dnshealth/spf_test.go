package dnshealth

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

func spfTXT(zone, record string) dnsReply {
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: splitTXT(record),
		}},
	}
}

func splitTXT(s string) []string {
	if len(s) <= 255 {
		return []string{s}
	}
	var out []string
	for len(s) > 255 {
		out = append(out, s[:255])
		s = s[255:]
	}
	return append(out, s)
}

func setSPFChain(stub *recordDNSStub, leaf string, depth int) {
	zone := fmt.Sprintf("%s.%s.", leaf, "inc")
	if depth == 0 {
		zone = leaf + "."
	}
	record := "v=spf1 -all"
	if depth > 0 {
		child := fmt.Sprintf("n%d.%s", depth-1, leaf)
		record = "v=spf1 include:" + child + " -all"
		zone = fmt.Sprintf("n%d.%s.", depth, leaf)
	}
	stub.set(zone, dns.TypeTXT, spfTXT(zone, record))
	if depth > 0 {
		setSPFChain(stub, leaf, depth-1)
	}
}

func TestCheckSPFMissing(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	stub.set("none.example.", dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "none.example")
	if got.Status != models.SPFStatusNone {
		t.Fatalf("status = %+v", got)
	}
}

func TestCheckSPFMultipleRecords(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "multi.example."
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 -all"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 include:foo.example -all"}},
		},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "multi.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonMultiple {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFSyntaxError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "bad.example."
	stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 notreal -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "bad.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFPlusAllWarning(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "plus.example."
	stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "plus.example")
	if got.Status != models.SPFStatusOK || !containsWarn(got.Warnings, models.SPFWarnPlusAll) {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFQuestionAllWarning(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "question.example."
	stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 ?all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "question.example")
	if got.Status != models.SPFStatusOK || !containsWarn(got.Warnings, models.SPFWarnQuestionAll) {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFNestedInclude(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "nested.example."
	child := "child.nested.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:child.nested.example -all"))
	stub.set(child, dns.TypeTXT, spfTXT(child, "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "nested.example")
	if got.Status != models.SPFStatusOK || got.Chain == nil || len(got.Chain.Children) != 1 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFTenLookupsOK(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	leaf := "ten.example"
	var parts []string
	for i := 0; i < 10; i++ {
		host := fmt.Sprintf("h%d.%s", i, leaf)
		parts = append(parts, "include:"+host)
		zone := host + "."
		stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 -all"))
	}
	root := leaf + "."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 "+strings.Join(parts, " ")+" -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, leaf)
	if got.Status != models.SPFStatusOK || got.LookupCount != 10 {
		t.Fatalf("status=%q lookups=%d", got.Status, got.LookupCount)
	}
}

func TestCheckSPFElevenLookupsPermError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	leaf := "eleven.example"
	var parts []string
	for i := 0; i < 11; i++ {
		host := fmt.Sprintf("h%d.%s", i, leaf)
		parts = append(parts, "include:"+host)
		zone := host + "."
		stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 -all"))
	}
	root := leaf + "."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 "+strings.Join(parts, " ")+" -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, leaf)
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonTooManyLookups {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFVoidLookups(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "void.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:missing1.example include:missing2.example include:missing3.example -all"))
	for _, name := range []string{"missing1.example.", "missing2.example.", "missing3.example."} {
		stub.set(name, dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	}

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "void.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonTooManyVoid {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirect(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirect.example."
	targetZone := "target.example."
	target := "target.example"
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=target.example"))
	stub.set(targetZone, dns.TypeTXT, spfTXT(targetZone, "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirect.example")
	if got.Status != models.SPFStatusOK || got.Chain == nil || len(got.Chain.Children) != 1 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFTimeoutMidChain(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "timeout.example."
	child := "slow.timeout.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:slow.timeout.example -all"))
	stub.set(child, dns.TypeTXT, dnsReply{noReply: true, delay: 5 * time.Second})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "timeout.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("status = %q want error", got.Status)
	}
}

func TestCheckSPFTopTimeout(t *testing.T) {
	stub := &recordDNSStub{delay: 5 * time.Second}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "top-timeout.example."
	stub.set(zone, dns.TypeTXT, dnsReply{noReply: true})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "top-timeout.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("status = %q", got.Status)
	}
}

func containsWarn(ws []string, w string) bool {
	for _, x := range ws {
		if x == w {
			return true
		}
	}
	return false
}
