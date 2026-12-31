package feature_test

import (
	"net/netip"
	"testing"

	"go.laravel.com/model"

	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestMonitorDBLUsesSpamhausListingDecoder(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "dbl-decode.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &scriptedDNS{
		hosts: map[string][]netip.Addr{host: {netip.MustParseAddr("127.0.1.2")}},
	}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/" + itoa(domain.ID)).AssertOK().
		AssertProp("checks.0.status", "listed").
		AssertProp("checks.0.return_code", "127.0.1.2").
		AssertProp("checks.0.note", "spam domain")
}