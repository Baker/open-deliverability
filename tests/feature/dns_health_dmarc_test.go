package feature_test

import (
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

func dmarcQname(domain string) string {
	z := "_dmarc." + strings.TrimSuffix(domain, ".")
	if !strings.HasSuffix(z, ".") {
		z += "."
	}
	return z
}

func stubDMARC(stub *recordDNSStub, domain, record string) {
	stubTXT(stub, "_dmarc."+strings.TrimSuffix(domain, "."), record)
}

func stubHealthyDomainDNS(stub *recordDNSStub, domain string) {
	zone := domain
	if !strings.HasSuffix(zone, ".") {
		zone += "."
	}
	stub.set(zone, dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: zone, Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: "mx." + strings.TrimSuffix(domain, ".") + ".",
		}},
	})
	stubTXT(stub, domain, "v=spf1 -all")
}

func TestDomainDNSHealthDMARCReject(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-reject.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-reject.example.com")
	stubDMARC(stub, "dmarc-reject.example.com", "v=DMARC1; p=reject; rua=mailto:dmarc@dmarc-reject.example.com")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", "ok").
		AssertProp("dns_health.checks.dmarc.parsed.p", "reject")
}

func TestDomainDNSHealthDMARCQuarantine(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-quar.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-quar.example.com")
	stubDMARC(stub, "dmarc-quar.example.com", "v=DMARC1; p=quarantine")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.DMARC.Status != models.DMARCStatusOK {
		t.Fatalf("dmarc = %#v", row.Checks.V.DMARC)
	}
}

func TestDomainDNSHealthDMARCNone(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-none.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-none.example.com")
	stubDMARC(stub, "dmarc-none.example.com", "v=DMARC1; p=none")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", "none")
}

func TestDomainDNSHealthDMARCMissing(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "missing.dmarc.test", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "missing.dmarc.test")
	stub.set(dmarcQname("missing.dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set(dmarcQname("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.DMARC.Status != models.DMARCStatusMissing {
		t.Fatalf("dmarc = %#v", row.Checks.V.DMARC)
	}
}

func TestDomainDNSHealthDMARCMultiple(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-multi.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-multi.example.com")
	zone := dmarcQname("dmarc-multi.example.com")
	stub.set(zone, dns.TypeTXT, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=none"}},
			&dns.TXT{Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=reject"}},
		},
	})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.DMARC.Status != models.DMARCStatusMultiple || row.Checks.V.DMARC.RecordCount != 2 {
		t.Fatalf("dmarc = %#v", row.Checks.V.DMARC)
	}
	if len(row.Checks.V.DMARC.Records) != 2 {
		t.Fatalf("records = %#v", row.Checks.V.DMARC.Records)
	}
}

func TestDomainDNSHealthDMARCInvalid(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-invalid.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-invalid.example.com")
	stubDMARC(stub, "dmarc-invalid.example.com", "v=DMARC1; pct=bad; p=none")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", "invalid").
		AssertProp("dns_health.checks.dmarc.reason", "bad_pct")
}

func TestDomainDNSHealthDMARCErrorOmitsRawResolver(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-timeout.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{delay: 5 * time.Second}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-timeout.example.com")
	stub.set(dmarcQname("dmarc-timeout.example.com"), dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", "error").
		AssertProp("dns_health.checks.dmarc.reason", "timeout")
}

func TestDomainDNSHealthDMARCOrgFallbackSpNone(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	sub := "a.b.example.co.uk"
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: sub, LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, sub)
	stub.set(dmarcQname(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stubDMARC(stub, "example.co.uk", "v=DMARC1; p=reject; sp=none; rua=mailto:d@example.co.uk")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", models.DMARCStatusSubdomainNotEnforced).
		AssertProp("dns_health.checks.dmarc.parsed.effective_p", "none").
		AssertProp("dns_health.checks.dmarc.lookup_source", models.DMARCSourceOrganizational)
}

func TestDomainDNSHealthDMARCRuaOnlyImplicitNone(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-rua-only.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-rua-only.example.com")
	stubDMARC(stub, "dmarc-rua-only.example.com", "v=DMARC1; rua=mailto:reports@dmarc-rua-only.example.com")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", models.DMARCStatusNone).
		AssertProp("dns_health.checks.dmarc.parsed.p_implicit", true)
}

func TestDomainDNSHealthLegacyMXSPFRowShowsDMARCUnchecked(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "legacy-dmarc.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	seed := models.DomainDNSHealth{
		MonitoredDomainID: domain.ID,
		CheckedAt:         time.Now().UTC(),
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX:  models.DNSHealthMX{Status: models.MXStatusOK, Records: []models.DNSHealthMXHost{{Host: "mx.legacy.example.com", Priority: 10}}},
			SPF: models.DNSHealthSPF{Status: models.SPFStatusOK, Record: "v=spf1 -all"},
		}),
	}
	if err := model.Create(client.Context(), &seed); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", models.DMARCStatusUnchecked)
}

func TestDomainDNSHealthDMARCOrgFallback(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "mail.sub.dmarc.test", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "mail.sub.dmarc.test")
	stub.set(dmarcQname("mail.sub.dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
	stubDMARC(stub, "dmarc.test", "v=DMARC1; p=reject; rua=mailto:reports@dmarc.test")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.lookup_source", "organizational").
		AssertProp("dns_health.checks.dmarc.lookup_host", "dmarc.test")
}

func TestDomainDNSHealthDMARCServFail(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "sub.servfail.dmarc.test", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "sub.servfail.dmarc.test")
	stub.set(dmarcQname("sub.servfail.dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	stub.set(dmarcQname("dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeServerFailure})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.DMARC.Status != models.DMARCStatusError {
		t.Fatalf("dmarc = %#v", row.Checks.V.DMARC)
	}
}

func TestDomainDNSHealthDMARCWarnings(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-warn.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-warn.example.com")
	stubDMARC(stub, "dmarc-warn.example.com", "v=DMARC1; p=reject; sp=none; pct=50")

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(row.Checks.V.DMARC.Warnings) != 2 {
		t.Fatalf("warnings = %#v", row.Checks.V.DMARC.Warnings)
	}
}

func TestDomainDNSHealthDMARCLastGoodOnError(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-lastgood.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	prevAt := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	seed := models.DomainDNSHealth{
		MonitoredDomainID: domain.ID,
		CheckedAt:         prevAt,
		Checks: db.NewJSON(models.DNSHealthChecks{
			DMARC: models.DNSHealthDMARC{
				Status: models.DMARCStatusOK,
				Record: "v=DMARC1; p=reject",
				Parsed: &models.DNSHealthDMARCParsed{P: "reject", Pct: 100, Adkim: "r", Aspf: "r"},
			},
		}),
	}
	if err := model.Create(client.Context(), &seed); err != nil {
		t.Fatal(err)
	}

	stub := &recordDNSStub{delay: 5 * time.Second}
	useRecordNetDNS(t, client, stub)
	stub.set(dmarcQname("dmarc-lastgood.example.com"), dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.DMARC.Status != models.DMARCStatusError || row.Checks.V.DMARC.LastGood == nil {
		t.Fatalf("dmarc = %#v", row.Checks.V.DMARC)
	}
}

func TestDomainDNSHealthCheckNowIncludesDMARC(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dmarc-now.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stubHealthyDomainDNS(stub, "dmarc-now.example.com")
	stubDMARC(stub, "dmarc-now.example.com", "v=DMARC1; p=quarantine")

	client.ActingAs(&user).Post("/monitored-domains/"+itoa(domain.ID)+"/checks", nil).
		AssertRedirect("/monitored-domains/" + itoa(domain.ID))
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.dmarc.status", "ok")
}

func TestDomainDNSHealthCrossTeamHidesDMARC(t *testing.T) {
	client := tests.New(t)
	_, teamA := member(client, false)
	userB, _ := member(client, false)
	domain := models.MonitoredDomain{TeamID: teamA.ID, Domain: "dmarc-private.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	health := models.DomainDNSHealth{
		MonitoredDomainID: domain.ID,
		CheckedAt:         time.Now().UTC(),
		Checks: db.NewJSON(models.DNSHealthChecks{
			DMARC: models.DNSHealthDMARC{Status: models.DMARCStatusOK, Record: "v=DMARC1; p=reject"},
		}),
	}
	if err := model.Create(client.Context(), &health); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&userB).Get("/monitored-domains/" + itoa(domain.ID)).AssertNotFound()
}
