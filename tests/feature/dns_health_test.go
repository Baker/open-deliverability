package feature_test

import (
	"testing"
	"time"

	"github.com/miekg/dns"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/models"
	"app/tests"
)

func TestDomainDNSHealthMXOK(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set("example.com.", dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 10, Mx: "mx.example.com.",
		}},
	})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.AssertDatabaseHas("domain_dns_health", db.Values{
		"monitored_domain_id": domain.ID,
	})
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.MX.Status != models.MXStatusOK || len(row.Checks.V.MX.Records) != 1 {
		t.Fatalf("mx = %#v", row.Checks.V.MX)
	}

	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.mx.status", "ok").
		AssertProp("dns_health.checks.mx.records.0.host", "mx.example.com")
}

func TestDomainDNSHealthUpdatesExistingRow(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "update.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set("update.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeNameError})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	first, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stub.set("update.example.com.", dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: "update.example.com.", Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 5, Mx: "mx.update.example.com.",
		}},
	})
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	second, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID {
		t.Fatalf("expected update in place, got new row %d after %d", second.ID, first.ID)
	}
	if second.Checks.V.MX.Status != models.MXStatusOK {
		t.Fatalf("status = %q", second.Checks.V.MX.Status)
	}
}

func TestDomainDNSHealthMXNone(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "no-mx.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set("no-mx.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeNameError})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.MX.Status != models.MXStatusNone {
		t.Fatalf("status = %q", row.Checks.V.MX.Status)
	}
}

func TestDomainDNSHealthNullMX(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "null-mx.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set("null-mx.example.com.", dns.TypeMX, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: "null-mx.example.com.", Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: 0, Mx: ".",
		}},
	})

	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.MX.Status != models.MXStatusNullMX {
		t.Fatalf("status = %q", row.Checks.V.MX.Status)
	}
}

func TestDomainDNSHealthMXTimeoutIsErrorNotNone(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "timeout.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{delay: 5 * time.Second}
	useRecordNetDNS(t, client, stub)

	start := time.Now()
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	if time.Since(start) < 3*time.Second {
		t.Fatalf("expected resolver timeout, elapsed %s", time.Since(start))
	}
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.MX.Status != models.MXStatusError {
		t.Fatalf("status = %q, must not be none", row.Checks.V.MX.Status)
	}

	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("dns_health.checks.mx.status", "error").
		AssertPropMissing("dns_health.checks.mx.error").
		AssertPropMissing("monitor.dns_health")
}

func TestCheckNowQueuesDNSHealth(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "queued.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set("queued.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeNameError})

	client.ActingAs(&user).Post("/monitored-domains/"+itoa(domain.ID)+"/checks", nil).
		AssertRedirect("/monitored-domains/" + itoa(domain.ID))
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckBlocklists]) bool {
		return job.Job.MonitoredDomainID != nil && *job.Job.MonitoredDomainID == domain.ID
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckDNSHealth]) bool {
		return job.Job.MonitoredDomainID != nil && *job.Job.MonitoredDomainID == domain.ID
	})
}

func TestDNSHealthSweepDispatchesPerDomain(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	one := models.MonitoredDomain{TeamID: team.ID, Domain: "one.example.com", LastStatus: "unknown"}
	two := models.MonitoredDomain{TeamID: team.ID, Domain: "two.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &one); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &two); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set("one.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})
	stub.set("two.example.com.", dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess})

	client.Attempt(jobs.CheckDNSHealth{}).AssertSucceeded()
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckDNSHealth]) bool {
		return job.Job.MonitoredDomainID != nil && *job.Job.MonitoredDomainID == one.ID
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckDNSHealth]) bool {
		return job.Job.MonitoredDomainID != nil && *job.Job.MonitoredDomainID == two.ID
	})
}
