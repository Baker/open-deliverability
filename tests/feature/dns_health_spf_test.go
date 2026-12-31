package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
	"app/tests"
)

func stubSPFIncludeChain(stub *recordDNSStub, apex string, includes int) {
	if includes == 0 {
		stubTXT(stub, apex, "v=spf1 -all")
		return
	}
	child := fmt.Sprintf("n%d.%s", includes, apex)
	stubTXT(stub, apex, "v=spf1 include:"+child+" -all")
	stubSPFIncludeChain(stub, child, includes-1)
}

func stubTXT(stub *recordDNSStub, domain, record string) {
	zone := domain
	if !strings.HasSuffix(zone, ".") {
		zone += "."
	}
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: []string{record},
		}},
	})
}

func TestDomainDNSHealthSPFOK(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-ok.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubTXT(stub, "spf-ok.example.com", "v=spf1 include:send.example.com ~all")
	stubTXT(stub, "send.example.com", "v=spf1 -all")
	stub.set("spf-ok.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.spf.status", "ok").
		AssertProp("dns_health.checks.spf.record", "v=spf1 include:send.example.com ~all")
}

func TestDomainDNSHealthSPFMissing(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-none.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set("spf-none.example.com.", dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
	stub.set("spf-none.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.SPF.Status != models.SPFStatusNone {
		t.Fatalf("spf = %#v", row.Checks.V.SPF)
	}
}

func TestDomainDNSHealthSPFMultipleStoresAllRecords(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-multiall.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	zone := "spf-multiall.example.com."
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 -all"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 include:alt.example -all"}},
		},
	})
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, _ := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if len(row.Checks.V.SPF.Records) != 2 {
		t.Fatalf("records = %v", row.Checks.V.SPF.Records)
	}
}

func TestDomainDNSHealthSPFMultiple(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-multi.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	zone := "spf-multi.example.com."
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 -all"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 include:x.example -all"}},
		},
	})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.SPF.Status != models.SPFStatusPermError || row.Checks.V.SPF.Reason != models.SPFPermReasonMultiple {
		t.Fatalf("spf = %#v", row.Checks.V.SPF)
	}
}

func TestDomainDNSHealthSPFTenAndElevenLookups(t *testing.T) {
	client := tests.New(t)
	for _, tt := range []struct {
		domain string
		n      int
		want   string
		reason string
	}{
		{"spf-ten.example.com", 10, models.SPFStatusOK, ""},
		{"spf-eleven.example.com", 11, models.SPFStatusPermError, models.SPFPermReasonTooManyLookups},
	} {
		t.Run(fmt.Sprintf("%d-includes", tt.n), func(t *testing.T) {
			_, team := member(client, false)
			domain := models.MonitoredDomain{TeamID: team.ID, Domain: tt.domain, LastStatus: "unknown"}
			if err := model.Create(client.Context(), &domain); err != nil {
				t.Fatal(err)
			}
			stub := &recordDNSStub{}
			useRecordNetDNS(t, client, stub)
			stubSPFIncludeChain(stub, tt.domain, tt.n)
			stub.set(tt.domain+".", dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})

			client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
			row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			spf := row.Checks.V.SPF
			if spf.Status != tt.want {
				t.Fatalf("status = %q want %q (lookups=%d)", spf.Status, tt.want, spf.LookupCount)
			}
			if tt.reason != "" && spf.Reason != tt.reason {
				t.Fatalf("reason = %q", spf.Reason)
			}
			if tt.want == models.SPFStatusOK && spf.LookupCount != 10 {
				t.Fatalf("lookup count = %d", spf.LookupCount)
			}
		})
	}
}

func TestDomainDNSHealthSPFPlusAllAndQuestionAll(t *testing.T) {
	client := tests.New(t)
	for _, tt := range []struct {
		domain string
		record string
		warn   string
	}{
		{"spf-plus.example.com", "v=spf1 +all", models.SPFWarnPlusAll},
		{"spf-question.example.com", "v=spf1 ?all", models.SPFWarnQuestionAll},
	} {
		t.Run(tt.warn, func(t *testing.T) {
			_, team := member(client, false)
			domain := models.MonitoredDomain{TeamID: team.ID, Domain: tt.domain, LastStatus: "unknown"}
			if err := model.Create(client.Context(), &domain); err != nil {
				t.Fatal(err)
			}
			stub := &recordDNSStub{}
			useRecordNetDNS(t, client, stub)
			stubTXT(stub, tt.domain, tt.record)

			client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
			row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			var found bool
			for _, w := range row.Checks.V.SPF.Warnings {
				if w == tt.warn {
					found = true
				}
			}
			if !found {
				t.Fatalf("warnings = %#v", row.Checks.V.SPF.Warnings)
			}
		})
	}
}

func TestDomainDNSHealthSPFSyntaxVoidRedirectTimeout(t *testing.T) {
	client := tests.New(t)
	t.Run("syntax", func(t *testing.T) {
		_, team := member(client, false)
		domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-bad.example.com", LastStatus: "unknown"}
		if err := model.Create(client.Context(), &domain); err != nil {
			t.Fatal(err)
		}
		stub := &recordDNSStub{}
		useRecordNetDNS(t, client, stub)
		stubTXT(stub, "spf-bad.example.com", "v=spf1 notreal -all")
		client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
		row, _ := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
		if row.Checks.V.SPF.Reason != models.SPFPermReasonSyntax {
			t.Fatalf("spf = %#v", row.Checks.V.SPF)
		}
	})
	t.Run("void", func(t *testing.T) {
		_, team := member(client, false)
		domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-void.example.com", LastStatus: "unknown"}
		if err := model.Create(client.Context(), &domain); err != nil {
			t.Fatal(err)
		}
		stub := &recordDNSStub{}
		useRecordNetDNS(t, client, stub)
		stubTXT(stub, "spf-void.example.com", "v=spf1 exists:gone1.example exists:gone2.example exists:gone3.example -all")
		for _, z := range []string{"gone1.example.", "gone2.example.", "gone3.example."} {
			stub.set(z, dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
		}
		client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
		row, _ := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
		if row.Checks.V.SPF.Reason != models.SPFPermReasonTooManyVoid {
			t.Fatalf("spf = %#v", row.Checks.V.SPF)
		}
	})
	t.Run("redirect", func(t *testing.T) {
		_, team := member(client, false)
		domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-redirect.example.com", LastStatus: "unknown"}
		if err := model.Create(client.Context(), &domain); err != nil {
			t.Fatal(err)
		}
		stub := &recordDNSStub{}
		useRecordNetDNS(t, client, stub)
		stubTXT(stub, "spf-redirect.example.com", "v=spf1 redirect=targets.example.com")
		stubTXT(stub, "targets.example.com", "v=spf1 -all")
		client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
		row, _ := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
		if row.Checks.V.SPF.Status != models.SPFStatusOK || row.Checks.V.SPF.Chain == nil {
			t.Fatalf("spf = %#v", row.Checks.V.SPF)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		user, team := member(client, false)
		domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-timeout.example.com", LastStatus: "unknown"}
		if err := model.Create(client.Context(), &domain); err != nil {
			t.Fatal(err)
		}
		earlier := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
		good := models.DomainDNSHealth{
			MonitoredDomainID: domain.ID,
			CheckedAt:         earlier,
			Checks: db.NewJSON(models.DNSHealthChecks{
				SPF: models.DNSHealthSPF{
					Status: models.SPFStatusOK,
					Record: "v=spf1 -all",
				},
			}),
		}
		if err := model.Create(client.Context(), &good); err != nil {
			t.Fatal(err)
		}
		stub := &recordDNSStub{delay: 5 * time.Second}
		useRecordNetDNS(t, client, stub)
		zone := "spf-timeout.example.com."
		stub.set(zone, dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess, delay: 10 * time.Second})

		client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
		client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
			AssertProp("dns_health.checks.spf.status", "error").
			AssertPropMissing("dns_health.checks.spf.error").
			AssertProp("dns_health.checks.spf.last_good.record", "v=spf1 -all")
	})
}

func TestDomainDNSHealthSPFViewSanitized(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-sanitize.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{delay: 5 * time.Second}
	useRecordNetDNS(t, client, stub)
	zone := "spf-sanitize.example.com."
	stub.set(zone, dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess, delay: 10 * time.Second})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	page := client.ActingAs(&user).Get("/monitored-domains/" + itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show")
	page.AssertPropMissing("dns_health.checks.spf.err_reason")
	page.AssertPropMissing("dns_health.checks.spf.lookup_error")
}

func TestDomainDNSHealthMXErrorKeepsLastGood(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "mx-last-good.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	earlier := time.Date(2025, 5, 1, 9, 0, 0, 0, time.UTC)
	seed := models.DomainDNSHealth{
		MonitoredDomainID: domain.ID,
		CheckedAt:         earlier,
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX: models.DNSHealthMX{
				Status:  models.MXStatusOK,
				Records: []models.DNSHealthMXHost{{Host: "mx.example.com", Priority: 10}},
			},
		}),
	}
	if err := model.Create(client.Context(), &seed); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{delay: 5 * time.Second}
	useRecordNetDNS(t, client, stub)
	stub.set("mx-last-good.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess, delay: 10 * time.Second})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.mx.status", "error").
		AssertProp("dns_health.checks.mx.last_good.status", "ok").
		AssertProp("dns_health.checks.mx.last_good.records.0.host", "mx.example.com")
}

func TestDomainDNSHealthLegacyMXOnlyRowShowsSPFUnchecked(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "before-parent.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	checked := time.Date(2025, 6, 1, 14, 0, 0, 0, time.UTC)
	seed := models.DomainDNSHealth{
		MonitoredDomainID: domain.ID,
		CheckedAt:         checked,
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX: models.DNSHealthMX{
				Status:  models.MXStatusOK,
				Records: []models.DNSHealthMXHost{{Host: "mx.before.example.com", Priority: 10}},
			},
		}),
	}
	if err := model.Create(client.Context(), &seed); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.spf.status", models.SPFStatusUnchecked).
		AssertPropMissing("dns_health.checks.spf.record")
}

func TestDomainDNSHealthSPFMacroRecordOK(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-macro.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubTXT(stub, "spf-macro.example.com", "v=spf1 include:%{d}._spf.example.com exists:%{i}._check.example -all")
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.spf.status", models.SPFStatusOK)
}

func TestDomainDNSHealthSPFIncludeLoop(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-loop.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubTXT(stub, "spf-loop.example.com", "v=spf1 include:child.spf-loop.example.com -all")
	stubTXT(stub, "child.spf-loop.example.com", "v=spf1 include:spf-loop.example.com -all")
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.spf.status", models.SPFStatusPermError).
		AssertProp("dns_health.checks.spf.reason", models.SPFPermReasonIncludeLoop)
}

func TestDomainDNSHealthSPFRedirectIgnoredWithAll(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-redirall.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubTXT(stub, "spf-redirall.example.com", "v=spf1 -all redirect=ignored.spf-redirall.example.com")
	stubTXT(stub, "ignored.spf-redirall.example.com", "v=spf1 +all")
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, _ := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if row.Checks.V.SPF.LookupCount != 0 || row.Checks.V.SPF.Status != models.SPFStatusOK {
		t.Fatalf("spf = %#v", row.Checks.V.SPF)
	}
}

func TestDomainDNSHealthIncludeNoSPFNotOK(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "spf-noinc.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubTXT(stub, "spf-noinc.example.com", "v=spf1 include:nosp.example -all")
	stub.set("nosp.example.", dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: "nosp.example.", Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: []string{"not an spf record"},
		}},
	})
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, _ := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	spf := row.Checks.V.SPF
	if spf.Status != models.SPFStatusPermError || spf.Reason != models.SPFPermReasonIncludeNoSPF {
		t.Fatalf("spf = %#v", spf)
	}
	if spf.Status == models.SPFStatusOK {
		t.Fatal("include without SPF must never be ok")
	}
}
