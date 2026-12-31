package dnshealth

import (
	"context"
	"testing"
	"time"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/models"
)

func assertCheckSPFFast(t *testing.T, domain string) models.DNSHealthSPF {
	t.Helper()
	stub := &recordDNSStub{}
	server := startRecordDNSStub(t, stub)
	t.Setenv("DNSBL_NAMESERVER", server)
	switch domain {
	case "selfredir.example":
		zone := "selfredir.example."
		stub.set(zone, dns.TypeTXT, spfTXT(zone, "v=spf1 redirect=selfredir.example"))
	case "loopab.a.example":
		stub.set("loopab.a.example.", dns.TypeTXT, spfTXT("loopab.a.example.", "v=spf1 redirect=loopab.b.example"))
		stub.set("loopab.b.example.", dns.TypeTXT, spfTXT("loopab.b.example.", "v=spf1 redirect=loopab.a.example"))
	case "redirinc.example":
		stub.set("redirinc.example.", dns.TypeTXT, spfTXT("redirinc.example.", "v=spf1 redirect=redirinc.child.example"))
		stub.set("redirinc.child.example.", dns.TypeTXT, spfTXT("redirinc.child.example.", "v=spf1 include:redirinc.example -all"))
	default:
		t.Fatalf("unknown domain %q", domain)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := make(chan models.DNSHealthSPF, 1)
	go func() {
		done <- CheckSPF(context.Background(), dnsbl.RecordNet{}, domain)
	}()
	select {
	case got := <-done:
		return got
	case <-ctx.Done():
		t.Fatalf("CheckSPF(%q) did not finish within 2s", domain)
		return models.DNSHealthSPF{}
	}
}

func TestCheckSPFSelfRedirectLoop(t *testing.T) {
	got := assertCheckSPFFast(t, "selfredir.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonRedirectLoop {
		t.Fatalf("got = %+v", got)
	}
}

func TestCheckSPFTwoHopRedirectLoop(t *testing.T) {
	got := assertCheckSPFFast(t, "loopab.a.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonRedirectLoop {
		t.Fatalf("got = %#v", got)
	}
	var loopHop *models.DNSHealthSPFNode
	var walk func(*models.DNSHealthSPFNode)
	walk = func(n *models.DNSHealthSPFNode) {
		if n == nil {
			return
		}
		if n.Error == models.SPFPermReasonRedirectLoop {
			loopHop = n
		}
		for i := range n.Children {
			walk(&n.Children[i])
		}
	}
	walk(got.Chain)
	if loopHop == nil || loopHop.IncludedFrom != "loopab.b.example" || loopHop.Domain != "loopab.a.example" {
		t.Fatalf("loop hop = %#v chain=%#v", loopHop, got.Chain)
	}
}

func TestCheckSPFRedirectIncludeLoop(t *testing.T) {
	got := assertCheckSPFFast(t, "redirinc.example")
	if got.Status != models.SPFStatusPermError || got.Reason != models.SPFPermReasonIncludeLoop {
		t.Fatalf("got = %+v", got)
	}
}
