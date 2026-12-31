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
	stub.set("exists.example.", dns.TypeTXT, spfTXT("exists.example.", "v=spf1 -all"))

	got := CheckSPF(context.Background(), dnsbl.RecordNet{}, "mech.example")
	if got.Status != models.SPFStatusOK || got.LookupCount < 4 {
		t.Fatalf("status=%q lookups=%d", got.Status, got.LookupCount)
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
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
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
	if got.Status != models.SPFStatusPermError {
		t.Fatalf("got = %+v", got)
	}
	if got.Reason != models.SPFPermReasonSyntax && got.Reason != models.SPFPermReasonTooManyLookups {
		t.Fatalf("reason = %q", got.Reason)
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
	if got.Status != models.SPFStatusPermError && got.Status != models.SPFStatusOK {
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
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonSyntax {
		t.Fatalf("got = %+v", got)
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
