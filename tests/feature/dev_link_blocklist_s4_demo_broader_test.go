package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevLinkBlocklistS4DemoBroaderAndIPHosts(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Seed("blocklists")
	client.Command("dev:users").AssertSuccessful()
	client.Command("dev:link-blocklist-s4-demo").AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	listedBroader, err := model.Query[models.SeedTest]().WhereEq("team_id", *user.CurrentTeamID).WhereEq("subject", "S4 demo — link listed broader").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ipHost, err := model.Query[models.SeedTest]().WhereEq("team_id", *user.CurrentTeamID).WhereEq("subject", "S4 demo — link IP host").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(listedBroader.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "listed_broader").
		AssertProp("link_blocklists.hosts.1.status", "listed")
	client.ActingAs(&user).Get("/seed-tests/"+itoa(ipHost.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "clean").
		AssertProp("link_blocklists.hosts.1.status", "listed")
}
