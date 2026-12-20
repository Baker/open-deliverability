package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestAnotherTeamCannotReachTheseMonitors(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	other, _ := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", Label: "edge", LastStatus: "unknown"}
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	group := models.Group{TeamID: team.ID, Name: "pool"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.EnsureSeedAddresses(client.Context(), team.ID); err != nil {
		t.Fatal(err)
	}
	address, err := model.Query[models.SeedAddress]().WhereEq("team_id", team.ID).WhereEq("active", true).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<iso@example.com>",
		Subject: "iso-check", ReceivedAt: time.Now(), Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{}), Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}

	signedIn := client.ActingAs(&owner)
	signedIn.Get("/monitored-ips").AssertOK().AssertSee(ip.Address)
	signedIn.Get("/monitored-domains").AssertOK().AssertSee(domain.Domain)
	signedIn.Get("/groups").AssertOK().AssertSee(group.Name)
	signedIn.Get("/seed-list").AssertOK().AssertSee(address.Address)
	signedIn.Get("/seed-list.csv").AssertOK().AssertSee(address.Address)
	signedIn.Get("/seed-tests").AssertOK().AssertSee(test.Subject)
	signedIn.Post("/groups/"+itoa(group.ID)+"/ips", url.Values{"monitored_ip_id[]": {itoa(ip.ID)}}).AssertRedirect("/groups/" + itoa(group.ID))
	signedIn.Post("/groups/"+itoa(group.ID)+"/domains", url.Values{"monitored_domain_id[]": {itoa(domain.ID)}}).AssertRedirect("/groups/" + itoa(group.ID))

	stranger := client.ActingAs(&other)
	stranger.Get("/monitored-ips").AssertOK().AssertDontSee(ip.Address)
	stranger.Get("/monitored-domains").AssertOK().AssertDontSee(domain.Domain)
	stranger.Get("/groups").AssertOK().AssertDontSee(group.Name)
	stranger.Get("/seed-list").AssertOK().AssertDontSee(address.Address)
	stranger.Get("/seed-list.csv").AssertOK().AssertDontSee(address.Address)
	stranger.Get("/seed-tests").AssertOK().AssertDontSee(test.Subject)
	stranger.Get("/dashboard").AssertOK().
		AssertProp("counts.ips", 0).
		AssertProp("counts.domains", 0).
		AssertDontSee(ip.Address).
		AssertDontSee(domain.Domain).
		AssertDontSee(test.Subject)

	stranger.Post("/monitored-ips", url.Values{"address": {"198.51.100.20"}, "label": {"theirs"}}).AssertRedirect("/monitored-ips")
	stranger.Post("/monitored-domains", url.Values{"domain": {"other.example"}, "label": {"theirs"}}).AssertRedirect("/monitored-domains")
	stranger.Post("/groups", url.Values{"name": {"Theirs"}}).AssertRedirectContains("/groups/")
	stranger.Post("/seed-address-rotations", nil).AssertRedirect("/seed-list")

	stranger.Get("/monitored-ips/" + itoa(ip.ID)).AssertNotFound()
	stranger.Post("/monitored-ips/"+itoa(ip.ID), url.Values{"label": {"stolen"}}).AssertNotFound()
	stranger.Delete("/monitored-ips/" + itoa(ip.ID)).AssertNotFound()
	stranger.Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).AssertNotFound()
	stranger.Get("/monitored-domains/" + itoa(domain.ID)).AssertNotFound()
	stranger.Post("/monitored-domains/"+itoa(domain.ID), url.Values{"label": {"stolen"}}).AssertNotFound()
	stranger.Delete("/monitored-domains/" + itoa(domain.ID)).AssertNotFound()
	stranger.Post("/monitored-domains/"+itoa(domain.ID)+"/checks", nil).AssertNotFound()
	stranger.Get("/groups/" + itoa(group.ID)).AssertNotFound()
	stranger.Post("/groups/"+itoa(group.ID), url.Values{"name": {"stolen"}}).AssertNotFound()
	stranger.Delete("/groups/" + itoa(group.ID)).AssertNotFound()
	stranger.Post("/groups/"+itoa(group.ID)+"/ips", url.Values{"monitored_ip_id[]": {itoa(ip.ID)}}).AssertNotFound()
	stranger.Delete("/groups/" + itoa(group.ID) + "/ips/" + itoa(ip.ID)).AssertNotFound()
	stranger.Post("/groups/"+itoa(group.ID)+"/domains", url.Values{"monitored_domain_id[]": {itoa(domain.ID)}}).AssertNotFound()
	stranger.Delete("/groups/" + itoa(group.ID) + "/domains/" + itoa(domain.ID)).AssertNotFound()
	stranger.Post("/seed-addresses/"+itoa(address.ID)+"/rotations", nil).AssertNotFound()
	stranger.Get("/seed-tests/" + itoa(test.ID)).AssertNotFound()

	client.AssertDatabaseHas("monitored_ips", db.Values{"id": ip.ID, "label": "edge"})
	client.AssertDatabaseHas("monitored_domains", db.Values{"id": domain.ID, "domain": "news.example.com"})
	client.AssertDatabaseHas("groups", db.Values{"id": group.ID, "name": "pool"})
	client.AssertDatabaseHas("group_monitored_ip", db.Values{"group_id": group.ID, "monitored_ip_id": ip.ID})
	client.AssertDatabaseHas("group_monitored_domain", db.Values{"group_id": group.ID, "monitored_domain_id": domain.ID})
	client.AssertDatabaseHas("seed_addresses", db.Values{"id": address.ID, "active": true})
	client.AssertDatabaseMissing("monitored_ips", db.Values{"team_id": team.ID, "address": "198.51.100.20"})
}
