package feature_test

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

type fakeDNSRecords struct {
	mx dnsbl.MXAnswer
}

func (f *fakeDNSRecords) LookupMX(context.Context, string) dnsbl.MXAnswer { return f.mx }
func (f *fakeDNSRecords) LookupTXT(context.Context, string) dnsbl.TXTAnswer {
	return dnsbl.TXTAnswer{}
}
func (f *fakeDNSRecords) LookupPTR(context.Context, netip.Addr) dnsbl.PTRAnswer {
	return dnsbl.PTRAnswer{}
}
func (f *fakeDNSRecords) LookupA(context.Context, string) dnsbl.AAnswer { return dnsbl.AAnswer{} }
func (f *fakeDNSRecords) LookupAAAA(context.Context, string) dnsbl.AAAAAnswer {
	return dnsbl.AAAAAnswer{}
}

func TestDomainDNSHealthMXOK(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNSRecords = &fakeDNSRecords{mx: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeOK, []*net.MX{
		{Host: "mx.example.com.", Pref: 10},
	}, nil)}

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

func TestDomainDNSHealthMXNone(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "no-mx.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNSRecords = &fakeDNSRecords{
		mx: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeNXDomain, nil, nil),
	}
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
	services.From(client.Context()).DNSRecords = &fakeDNSRecords{
		mx: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeOK, []*net.MX{{Host: ".", Pref: 0}}, nil),
	}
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
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "timeout.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNSRecords = &fakeDNSRecords{
		mx: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeTimeout, nil, context.DeadlineExceeded),
	}
	client.Attempt(jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	row, err := model.Query[models.DomainDNSHealth]().WhereEq("monitored_domain_id", domain.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Checks.V.MX.Status != models.MXStatusError {
		t.Fatalf("status = %q, must not be none", row.Checks.V.MX.Status)
	}
}

func TestCheckNowQueuesDNSHealth(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "queued.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	services.From(client.Context()).DNSRecords = &fakeDNSRecords{
		mx: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeError, nil, errors.New("down")),
	}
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
	services.From(client.Context()).DNSRecords = &fakeDNSRecords{
		mx: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeNoData, nil, nil),
	}
	client.Attempt(jobs.CheckDNSHealth{}).AssertSucceeded()
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckDNSHealth]) bool {
		return job.Job.MonitoredDomainID != nil && *job.Job.MonitoredDomainID == one.ID
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckDNSHealth]) bool {
		return job.Job.MonitoredDomainID != nil && *job.Job.MonitoredDomainID == two.ID
	})
}
