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
	cases := []struct {
		domain, code, wantStatus, wantNote string
	}{
		{"dbl-decode.example.com", "127.0.1.2", "listed", "spam domain"},
		{"dbl-blocked.example.com", "127.0.0.1", "error", ""},
		{"dbl-invalid.example.com", "127.0.1.255", "error", ""},
	}
	for _, tc := range cases {
		t.Run(tc.domain, func(t *testing.T) {
			domain := models.MonitoredDomain{TeamID: team.ID, Domain: tc.domain, LastStatus: "unknown"}
			if err := model.Create(client.Context(), &domain); err != nil {
				t.Fatal(err)
			}
			host, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
			if err != nil {
				t.Fatal(err)
			}
			services.From(client.Context()).DNS = &scriptedDNS{
				hosts: map[string][]netip.Addr{host: {netip.MustParseAddr(tc.code)}},
			}
			client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
			client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
				AssertProp("checks.0.status", tc.wantStatus).
				AssertProp("checks.0.return_code", tc.code)
			if tc.wantNote != "" {
				client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
					AssertProp("checks.0.note", tc.wantNote)
			}
		})
	}
}
