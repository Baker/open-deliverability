package dnshealth

import (
	"context"
	"fmt"
	"net"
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

func stubSPFRedirectChain(stub *recordDNSStub, base string, redirectHops int) string {
	names := make([]string, redirectHops+1)
	for i := 0; i <= redirectHops; i++ {
		names[i] = fmt.Sprintf("rd%d.%s", i, base)
	}
	for i := 0; i < redirectHops; i++ {
		zone := names[i] + "."
		target := names[i+1]
		stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 redirect="+target))
	}
	tail := names[redirectHops] + "."
	stub.set(tail, dns.TypeTXT, spfTXT(tail, "v=spf1 -all"))
	return names[0]
}

func stubSPFIncludeChainThenRedirect(stub *recordDNSStub, base string, includeHops int, redirectHops int) string {
	if includeHops < 1 {
		panic("includeHops must be >= 1")
	}
	inc := make([]string, includeHops)
	for i := 0; i < includeHops; i++ {
		inc[i] = fmt.Sprintf("inc%d.%s", i, base)
	}
	for i := 0; i < includeHops-1; i++ {
		zone := inc[i] + "."
		stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 include:"+inc[i+1]))
	}
	redirectRoot := stubSPFRedirectChain(stub, "redir."+base, redirectHops)
	tailInc := inc[includeHops-1] + "."
	stub.set(tailInc, dns.TypeTXT, spfTXT(tailInc, "v=spf1 redirect="+redirectRoot))
	root := inc[0] + "."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:"+inc[1]))
	return inc[0]
}

func TestCheckSPFTenRedirectsOK(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := stubSPFRedirectChain(stub, "tenredir.test", 10)
	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, root)
	if got.Status != models.SPFStatusOK || got.LookupCount != 10 {
		t.Fatalf("got %+v", got)
	}
}

func TestCheckSPFElevenRedirectsPermError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := stubSPFRedirectChain(stub, "elevenredir.test", 11)
	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, root)
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonTooManyLookups {
		t.Fatalf("got %+v", got)
	}
}

func TestCheckSPFIncludePlusRedirectTenLookupsOK(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := stubSPFIncludeChainThenRedirect(stub, "mixten.test", 5, 5)
	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, root)
	if got.Status != models.SPFStatusOK || got.LookupCount != 10 {
		t.Fatalf("got %+v", got)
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
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exists:gone1.example exists:gone2.example exists:gone3.example -all"))
	for _, name := range []string{"gone1.example.", "gone2.example.", "gone3.example."} {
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

func TestCheckSPFLookupMechanismsCounted(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mech.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a mx ptr exists:exists.example ip4:203.0.113.10 -all"))
	stub.set(root, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: root, Rrtype: dns.TypeA, Class: dns.ClassINET},
			A:   net.IPv4(203, 0, 113, 1).To4(),
		}},
	})
	stub.set(root, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: "mx.mech.example.",
		}},
	})
	stub.set("mx.mech.example.", dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: "mx.mech.example.", Rrtype: dns.TypeA, Class: dns.ClassINET},
			A:   net.IPv4(203, 0, 113, 2).To4(),
		}},
	})
	stub.set("mx.mech.example.", dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(root, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set("exists.example.", dns.TypeTXT, spfTXT("exists.example.", "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mech.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 4 {
		t.Fatalf("status=%q lookups=%d want 4", got.Status, got.LookupCount)
	}
}

func TestCheckSPFInvalidIPCIDRIsSyntaxError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "badip.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 ip4:not-an-ip -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "badip.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckCombinesMXAndSPF(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "combo.example."
	stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 -all"))
	stub.set(zone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: "mx.combo.example.",
		}},
	})
	got := Check(context.Background(), dnsbl.RecordNet{}, "combo.example")
	if got.MX.Status != models.MXStatusOK || got.SPF.Status != models.SPFStatusOK {
		t.Fatalf("got = %#v", got)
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

func TestCheckSPFAMechDomainAndCIDR(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "amech.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a:mxhost.amech.example mx:mail.amech.example -all"))
	for _, name := range []string{root, "mxhost.amech.example.", "mail.amech.example."} {
		stub.set(name, dns.TypeA, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.A{
				Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeA, Class: dns.ClassINET},
				A:   net.IPv4(203, 0, 113, 5).To4(),
			}},
		})
		stub.set(name, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	}
	stub.set("mail.amech.example.", dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: "mail.amech.example.", Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 0,
			Mx:         "mxhost.amech.example.",
		}},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "amech.example")
	if got.Status != models.SPFStatusOK {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFInvalidAMechCIDR(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "bad-amech.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a:good.example/999 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "bad-amech.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFIP6Mechanism(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "ip6.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 ip6:2001:db8::/32 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "ip6.example")
	if got.Status != models.SPFStatusOK {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFIP4IPv6Mismatch(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "ip4mix.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 ip4:2001:db8::1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "ip4mix.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFUnknownModifier(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mod.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 foo=bar -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mod.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFDuplicateRedirectModifier(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "dredir.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=a.example redirect=b.example"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "dredir.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFDuplicateExpModifier(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "dexp.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exp=one.example exp=two.example -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "dexp.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFIncludeLoop(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "loop.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:child.loop.example -all"))
	stub.set("child.loop.example.", dns.TypeTXT, spfTXT("child.loop.example.", "v=spf1 include:loop.example -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "loop.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonIncludeLoop {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFVoidViaAMechTarget(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "avoid.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a:miss1.example a:miss2.example a:miss3.example -all"))
	for _, host := range []string{"miss1.example.", "miss2.example.", "miss3.example."} {
		stub.set(host, dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
		stub.set(host, dns.TypeAAAA, dnsReply{rcode: dns.RcodeNameError})
	}

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "avoid.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonTooManyVoid {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFExistsNXDomainCountsVoid(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "existvoid.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exists:gone1.example exists:gone2.example exists:gone3.example -all"))
	for _, host := range []string{"gone1.example.", "gone2.example.", "gone3.example."} {
		stub.set(host, dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	}

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "existvoid.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonTooManyVoid {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMXTooManyHosts(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxmany.example."
	var mxRR []dns.RR
	for i := 0; i < 12; i++ {
		host := fmt.Sprintf("h%d.mxmany.example.", i)
		mxRR = append(mxRR, &dns.MX{
			Hdr:        dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: uint16(10 + i),
			Mx:         host,
		})
		stub.set(host, dns.TypeA, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.A{
				Hdr: dns.RR_Header{Name: host, Rrtype: dns.TypeA, Class: dns.ClassINET},
				A:   net.IPv4(203, 0, 113, byte(i+1)).To4(),
			}},
		})
	}
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess, answers: mxRR})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxmany.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonTooManyMXNames {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFNoAllWarningWithoutRedirect(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "noall.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 ip4:203.0.113.0/24"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "noall.example")
	if got.Status != models.SPFStatusOK || !containsWarn(got.Warnings, models.SPFWarnNoAll) {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMacroDomainSpec(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "macro.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:%{d}._spf.example.com -all"))
	stub.set("_spf.example.com.", dns.TypeTXT, spfTXT("_spf.example.com.", "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "macro.example")
	if got.Status != models.SPFStatusOK || got.Chain == nil || len(got.Chain.Children) != 1 || !got.Chain.Children[0].MacroUnevaluated {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFIncludeChildSyntaxError(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "badparse.example."
	child := "child.badparse.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:child.badparse.example -all"))
	stub.set(child, dns.TypeTXT, spfTXT(child, "v=spf1 notamechanism -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "badparse.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("status=%q reason=%q", got.Status, got.Reason)
	}
	if got.Chain == nil || len(got.Chain.Children) != 1 || got.Chain.Children[0].Error != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFExistsLookupTimeout(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "existsto.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exists:slow.exists.example -all"))
	stub.set("slow.exists.example.", dns.TypeTXT, dnsReply{noReply: true, delay: 5 * time.Second})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "existsto.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFAllMechanismWithValueFails(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "allval.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 all:extra -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "allval.example")
	if got.Status != models.SPFStatusPermError {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMXMechanismTimeout(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxto.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{noReply: true, delay: 5 * time.Second})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxto.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFAMechLookupTimeout(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "ato.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a -all"))
	stub.set(root, dns.TypeA, dnsReply{noReply: true, delay: 5 * time.Second})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "ato.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFExpModifierAllowed(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "exp.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exp=explain.example -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "exp.example")
	if got.Status != models.SPFStatusOK {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectEmptyTargetFails(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirempty.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect= -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirempty.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFIncludeBadDomainLabelFails(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "badlabel.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:..bad.example -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "badlabel.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMechanismSlashOnlySuffix(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "aslash.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a/24 -all"))
	stub.set(root, dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: root, Rrtype: dns.TypeA, Class: dns.ClassINET},
			A:   net.IPv4(203, 0, 113, 9).To4(),
		}},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "aslash.example")
	if got.Status == models.SPFStatusOK && got.LookupCount < 1 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFQualifierOnlyTokenFails(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "qualonly.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 + -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "qualonly.example")
	if got.Status != models.SPFStatusPermError {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFEmptyIncludeValue(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "incempty.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include: -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "incempty.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFIncludeMultipleRecords(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "badchild.example."
	child := "child.badchild.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:child.badchild.example -all"))
	stub.set(child, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: child, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 -all"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: child, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 include:other.example -all"}},
		},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "badchild.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonMultiple {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFVersionRequiresDelimiter(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "spf1foo.example."
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: []string{"v=spf1foo -all"},
		}},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "spf1foo.example")
	if got.Status != models.SPFStatusNone {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectIgnoredWhenHardAll(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirall.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 -all redirect=target.redirall.example"))
	stub.set("target.redirall.example.", dns.TypeTXT, spfTXT("target.redirall.example.", "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirall.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 0 {
		t.Fatalf("got = %+v lookups=%d", got, got.LookupCount)
	}
	if got.Chain != nil && len(got.Chain.Children) > 0 {
		t.Fatalf("redirect should be ignored, children=%d", len(got.Chain.Children))
	}
	if !containsWarn(got.Warnings, models.SPFWarnRedirectIgnored) {
		t.Fatalf("warnings = %v", got.Warnings)
	}
}

func TestCheckSPFRedirectIgnoredWithSoftAll(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirsoft.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=target.redirsoft.example ~all"))
	stub.set("target.redirsoft.example.", dns.TypeTXT, spfTXT("target.redirsoft.example.", "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirsoft.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 0 {
		t.Fatalf("got = %+v", got)
	}
	if got.Chain != nil && len(got.Chain.Children) > 0 {
		t.Fatalf("unexpected redirect child")
	}
}

func TestCheckSPFSelfInclude(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "selfinc.example."
	stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 include:selfinc.example -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "selfinc.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonIncludeLoop {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFIncludeNoSPFRecord(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "nospfroot.example."
	child := "nosp.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:nosp.example -all"))
	stub.set(child, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: child, Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: []string{"not spf text"},
		}},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "nospfroot.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonIncludeNoSPF {
		t.Fatalf("got = %+v", got)
	}
	if got.Chain == nil || got.Chain.LookupContribution != 1 || got.Chain.CumulativeLookups != 1 {
		t.Fatalf("parent hop = %+v", got.Chain)
	}
	if len(got.Chain.Children) != 1 {
		t.Fatalf("children = %d", len(got.Chain.Children))
	}
	errChild := got.Chain.Children[0]
	if errChild.LookupContribution != 0 || errChild.CumulativeLookups != 0 {
		t.Fatalf("error child should not duplicate include lookup: %+v", errChild)
	}
}

func TestCheckSPFMXSixHostsFiveIncludesCountsSix(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxinc.example."
	var parts []string
	for i := 0; i < 5; i++ {
		host := fmt.Sprintf("i%d.mxinc.example", i)
		parts = append(parts, "include:"+host)
		zone := host + "."
		stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 -all"))
	}
	var mxRR []dns.RR
	for i := 0; i < 6; i++ {
		host := fmt.Sprintf("mx%d.mxinc.example.", i)
		mxRR = append(mxRR, &dns.MX{
			Hdr:        dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: uint16(10 + i),
			Mx:         host,
		})
		stub.set(host, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess})
		stub.set(host, dns.TypeAAAA, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.AAAA{
				Hdr:  dns.RR_Header{Name: host, Rrtype: dns.TypeAAAA, Class: dns.ClassINET},
				AAAA: net.ParseIP("2001:db8::1"),
			}},
		})
	}
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx "+strings.Join(parts, " ")+" -all"))
	stub.set(root, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(root, dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess, answers: mxRR})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxinc.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 6 {
		t.Fatalf("status=%q lookups=%d want 6", got.Status, got.LookupCount)
	}
	if got.Chain == nil || got.Chain.LookupContribution != 6 || got.Chain.CumulativeLookups != 6 {
		t.Fatalf("root hop = contrib %d cum %d", got.Chain.LookupContribution, got.Chain.CumulativeLookups)
	}
	for _, child := range got.Chain.Children {
		if child.LookupContribution != 0 {
			t.Fatalf("include leaf %s should not repeat lookup stamps: %+v", child.Domain, child)
		}
	}
}

func stubSPFLinearIncludeChain(stub *recordDNSStub, apex string, depth int) {
	zone := apex + "."
	if depth == 0 {
		stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 -all"))
		return
	}
	child := fmt.Sprintf("n%d.%s", depth, apex)
	stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 include:"+child+" -all"))
	stubSPFLinearIncludeChain(stub, child, depth-1)
}

func spfChainLookupHops(root *models.DNSHealthSPFNode) []*models.DNSHealthSPFNode {
	var out []*models.DNSHealthSPFNode
	var walk func(*models.DNSHealthSPFNode)
	walk = func(n *models.DNSHealthSPFNode) {
		if n == nil {
			return
		}
		if n.LookupContribution > 0 {
			out = append(out, n)
		}
		for i := range n.Children {
			walk(&n.Children[i])
		}
	}
	walk(root)
	return out
}

func TestCheckSPFLinearIncludeChainPerHopLookups(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	leaf := "spf-eleven.example"
	stubSPFLinearIncludeChain(stub, leaf, 11)

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, leaf)
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonTooManyLookups {
		t.Fatalf("got = %+v", got)
	}
	hops := spfChainLookupHops(got.Chain)
	if len(hops) != 11 {
		t.Fatalf("hop count = %d want 11", len(hops))
	}
	for i, hop := range hops {
		wantCum := i + 1
		if hop.LookupContribution != 1 || hop.CumulativeLookups != wantCum {
			t.Fatalf("hop %d (%s): contrib=%d cum=%d want 1,%d", i, hop.Domain, hop.LookupContribution, hop.CumulativeLookups, wantCum)
		}
		if wantCum > spfMaxDNSLookups && !hop.ExceedsLookupLimit {
			t.Fatalf("hop %d should flag over limit", i)
		}
	}
	if !hops[10].ExceedsLookupLimit {
		t.Fatal("11th hop should exceed lookup limit")
	}
}

func TestCheckSPFMXAAAAOnlyHostNotVoid(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxaaaa.example."
	host := "mx.mxaaaa.example"
	hostZone := host + "."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10,
			Mx:         hostZone,
		}},
	})
	stub.set(root, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(hostZone, dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
	stub.set(hostZone, dns.TypeAAAA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: hostZone, Rrtype: dns.TypeAAAA, Class: dns.ClassINET},
			AAAA: net.ParseIP("2001:db8::2"),
		}},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxaaaa.example")
	if got.Status != models.SPFStatusOK || got.VoidCount != 0 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectTargetPlusAllWarning(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirwarn.example."
	targetZone := "plus.redirwarn.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=plus.redirwarn.example"))
	stub.set(targetZone, dns.TypeTXT, spfTXT(targetZone, "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirwarn.example")
	if got.Status != models.SPFStatusOK || !containsWarn(got.Warnings, models.SPFWarnPlusAll) {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMacroExistsAndATerms(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "macro2.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exists:%{i}._spf.example a:%{d} -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "macro2.example")
	if got.Status != models.SPFStatusOK || got.Chain == nil || len(got.Chain.Children) < 2 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFInvalidMacroSyntax(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "badmacro.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:%{broken -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "badmacro.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectModifierWithMacro(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirmacro.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=%{d}.targets.example"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirmacro.example")
	if got.Status != models.SPFStatusOK || len(got.Chain.Children) != 1 || !got.Chain.Children[0].MacroUnevaluated {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFDeepIncludeNesting(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "deep.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:l1.deep.example -all"))
	stub.set("l1.deep.example.", dns.TypeTXT, spfTXT("l1.deep.example.", "v=spf1 include:l2.deep.example -all"))
	stub.set("l2.deep.example.", dns.TypeTXT, spfTXT("l2.deep.example.", "v=spf1 include:l3.deep.example -all"))
	stub.set("l3.deep.example.", dns.TypeTXT, spfTXT("l3.deep.example.", "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "deep.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 3 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectIgnoredSoftAllSkipsEffectivePlusAllWarning(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirsoft2.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=plus.redirsoft2.example ~all"))
	stub.set("plus.redirsoft2.example.", dns.TypeTXT, spfTXT("plus.redirsoft2.example.", "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirsoft2.example")
	if got.Status != models.SPFStatusOK || containsWarn(got.Warnings, models.SPFWarnPlusAll) {
		t.Fatalf("got = %+v warnings=%v", got, got.Warnings)
	}
}

func TestCheckSPFMXHostVoidWhenNoAOrAAAA(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxvoid.example."
	hostZone := "mx.mxvoid.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: hostZone,
		}},
	})
	stub.set(hostZone, dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
	stub.set(hostZone, dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxvoid.example")
	if got.Status != models.SPFStatusOK || got.VoidCount != 1 {
		t.Fatalf("got = %+v", got)
	}
}

func TestBuildChainDepthLimitSyntax(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	eval := &spfEvalCtx{lookup: dnsbl.RecordNet{}}
	terms, _ := parseSPFTerms("v=spf1 -all")
	node := eval.buildChain(context.Background(), "depth.example", "v=spf1 -all", terms, map[string]bool{"depth.example": true}, 32)
	if node.Error != models.SPFPermReasonSyntax || eval.permError != models.SPFPermReasonSyntax {
		t.Fatalf("node=%#v perm=%q", node, eval.permError)
	}
	_ = server
}

func TestCheckSPFTwoVoidExistsStillOK(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "twovoid.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exists:gone1.example exists:gone2.example -all"))
	for _, z := range []string{"gone1.example.", "gone2.example."} {
		stub.set(z, dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	}

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "twovoid.example")
	if got.Status != models.SPFStatusOK || got.VoidCount != 2 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectTargetSyntaxUsesRootWarnings(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirsyntax.example."
	target := "badspf.redirsyntax.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=badspf.redirsyntax.example"))
	stub.set(target, dns.TypeTXT, spfTXT(target, "v=spf1 notreal -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirsyntax.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFAllIgnoresRedirectStillEvaluatesInclude(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "allinc.example."
	child := "child.allinc.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:child.allinc.example -all redirect=ignored.allinc.example"))
	stub.set(child, dns.TypeTXT, spfTXT(child, "v=spf1 -all"))
	stub.set("ignored.allinc.example.", dns.TypeTXT, spfTXT("ignored.allinc.example.", "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "allinc.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 1 {
		t.Fatalf("got = %+v", got)
	}
	if got.Chain != nil && len(got.Chain.Children) > 1 {
		t.Fatalf("unexpected redirect child %#v", got.Chain.Children)
	}
}

func TestCheckSPFExpMacroDomainAllowed(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "expmacro.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 exp=%{d}.explain.example -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "expmacro.example")
	if got.Status != models.SPFStatusOK {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectTargetMultipleSPFRecords(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirmulti.example."
	target := "multi.redirmulti.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=multi.redirmulti.example"))
	stub.set(target, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: target, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 -all"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: target, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 include:x.example -all"}},
		},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirmulti.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonMultiple {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectToIncludeNoSPF(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirnospf.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect=nosp.redir.example"))
	stub.set("nosp.redir.example.", dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: "nosp.redir.example.", Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: []string{"plain txt"},
		}},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirnospf.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonIncludeNoSPF {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMXHostLookupErrorStopsCheck(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "mxerr.example."
	hostZone := "mx.mxerr.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 mx -all"))
	stub.set(root, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: root, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: hostZone,
		}},
	})
	stub.set(hostZone, dns.TypeA, dnsReply{rcode: dns.RcodeSuccess, answers: []dns.RR{&dns.A{
		Hdr: dns.RR_Header{Name: hostZone, Rrtype: dns.TypeA, Class: dns.ClassINET},
		A:   net.IPv4(203, 0, 113, 8).To4(),
	}}})
	stub.set(hostZone, dns.TypeAAAA, dnsReply{noReply: true, delay: 5 * time.Second})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mxerr.example")
	if got.Status != models.SPFStatusError {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFPTRMechanismCountsLookup(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "ptr.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 ptr -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "ptr.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 1 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFMultipleRecordsStoresAll(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	zone := "multiall.example."
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 -all"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 include:other.example -all"}},
		},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "multiall.example")
	if got.Reason != models.SPFPermReasonMultiple || len(got.Records) != 2 {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFRedirectWarningIgnoresIncludePlusAll(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirinc.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:c.redirinc.example redirect=r.redirinc.example"))
	stub.set("c.redirinc.example.", dns.TypeTXT, spfTXT("c.redirinc.example.", "v=spf1 +all"))
	stub.set("r.redirinc.example.", dns.TypeTXT, spfTXT("r.redirinc.example.", "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirinc.example")
	if got.Status != models.SPFStatusOK || containsWarn(got.Warnings, models.SPFWarnPlusAll) {
		t.Fatalf("got = %#v", got)
	}
}

func TestCheckSPFRedirectWarningHonorsRedirectPlusAll(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "redirplus.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:c.redirplus.example redirect=r.redirplus.example"))
	stub.set("c.redirplus.example.", dns.TypeTXT, spfTXT("c.redirplus.example.", "v=spf1 -all"))
	stub.set("r.redirplus.example.", dns.TypeTXT, spfTXT("r.redirplus.example.", "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "redirplus.example")
	if got.Status != models.SPFStatusOK || !containsWarn(got.Warnings, models.SPFWarnPlusAll) {
		t.Fatalf("got = %#v", got)
	}
}

func TestCheckSPFRedirectPlusAllUsesChainNotExtraLookup(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "chainonly.example."
	target := "t.chainonly.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 redirect="+target))
	stub.set(target, dns.TypeTXT, spfTXT(target, "v=spf1 +all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "chainonly.example")
	if got.LookupCount != 1 || !containsWarn(got.Warnings, models.SPFWarnPlusAll) {
		t.Fatalf("got %#v", got)
	}
}

func TestCheckSPFRedirectChainFinalPlusAllWarns(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	stub.set("r1.chain.example.", dns.TypeTXT, spfTXT("r1.chain.example.", "v=spf1 redirect=r2.chain.example"))
	stub.set("r2.chain.example.", dns.TypeTXT, spfTXT("r2.chain.example.", "v=spf1 +all"))
	stub.set("root.chain.example.", dns.TypeTXT, spfTXT("root.chain.example.", "v=spf1 redirect=r1.chain.example"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "root.chain.example")
	if got.Status != models.SPFStatusOK || !containsWarn(got.Warnings, models.SPFWarnPlusAll) {
		t.Fatalf("got = %#v", got)
	}
}

func TestCheckSPFBranchingIncludeCumulativeTotals(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "branch.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 include:a.branch.example include:b.branch.example -all"))
	stub.set("a.branch.example.", dns.TypeTXT, spfTXT("a.branch.example.", "v=spf1 -all"))
	stub.set("b.branch.example.", dns.TypeTXT, spfTXT("b.branch.example.", "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "branch.example")
	if got.Status != models.SPFStatusOK || got.LookupCount != 2 || got.Chain == nil {
		t.Fatalf("got = %#v", got)
	}
	if got.Chain.CumulativeLookups != 2 {
		t.Fatalf("root cumulative = %d", got.Chain.CumulativeLookups)
	}
	if got.Chain.Children[0].CumulativeLookups != 1 || got.Chain.Children[1].CumulativeLookups != 2 {
		t.Fatalf("children cumulative = %#v", got.Chain.Children)
	}
}

func TestCheckSPFAMechOnlyAAAANotVoid(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "aaaonly.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a -all"))
	stub.set(root, dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
	stub.set(root, dns.TypeAAAA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: root, Rrtype: dns.TypeAAAA, Class: dns.ClassINET},
			AAAA: net.ParseIP("2001:db8::1"),
		}},
	})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "aaaonly.example")
	if got.Status != models.SPFStatusOK || got.VoidCount != 0 {
		t.Fatalf("got = %#v", got)
	}
}

func TestCheckSPFAMechVoidShowsVoidChild(t *testing.T) {
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	root := "avoid2.example."
	stub.set(root, dns.TypeTXT, spfTXT(root, "v=spf1 a:miss1.example -all"))
	stub.set("miss1.example.", dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
	stub.set("miss1.example.", dns.TypeAAAA, dnsReply{rcode: dns.RcodeNameError})

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "avoid2.example")
	if got.Chain == nil {
		t.Fatal("missing chain")
	}
	var voidChild *models.DNSHealthSPFNode
	for _, c := range got.Chain.Children {
		if c.Void {
			voidChild = &c
			break
		}
	}
	if voidChild == nil {
		t.Fatalf("children = %#v", got.Chain.Children)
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
