package feature_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestSeedTestDiagnosticsMigrationAddsColumn(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-migrate@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(actions.BuildSeedDiagnostics("a@example.com", "", ""))
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<migrate@example.com>",
		FromAddress: "a@example.com", Subject: "Migrated", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("seed_tests", db.Values{"id": test.ID, "message_id": "<migrate@example.com>"})
}

func TestInboundParseExtractsHTMLOnlyLinkHosts(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-html@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	inbox := newInbox()
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}

	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@news.example.com"}},
		"to":         []map[string]string{{"Address": "trigger-html@seed.test"}},
		"subject":    "HTML only links",
		"message_id": "<html-only-links@example.com>",
		"html_body":  `<p><a href="https://Track.Example.com/x?token=secret">x</a></p>`,
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	client.AssertDatabaseCount("seed_tests", 1)

	test, err := model.Query[models.SeedTest]().WhereEq("message_id", "<html-only-links@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if test.Diagnostics == nil || test.Diagnostics.V.LinkHosts == nil {
		t.Fatal("expected diagnostics.link_hosts")
	}
	if len(test.Diagnostics.V.LinkHosts.Hosts) != 1 || test.Diagnostics.V.LinkHosts.Hosts[0].Host != "track.example.com" {
		t.Fatalf("hosts %#v", test.Diagnostics.V.LinkHosts.Hosts)
	}
	raw, _ := json.Marshal(test.Diagnostics.V)
	if strings.Contains(string(raw), "token") || strings.Contains(string(raw), "?") {
		t.Fatalf("diagnostics leaked URL parts: %s", raw)
	}
}

func TestSeedShowLinkHostsPageProps(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-links@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}

	recorded := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<recorded@example.com>",
		FromAddress: "ada@news.example.co.uk", Subject: "Recorded", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(actions.BuildSeedDiagnostics("ada@news.example.co.uk", "", `<a href="https://track.example.com/q">t</a>`))
			return &d
		}(),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &recorded); err != nil {
		t.Fatal(err)
	}
	legacy := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<legacy@example.com>",
		FromAddress: "ada@news.example.co.uk", Subject: "Legacy", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &legacy); err != nil {
		t.Fatal(err)
	}

	recordedBody := client.ActingAs(&user).Get("/seed-tests/"+itoa(recorded.ID)).AssertOK().
		AssertInertia("Seeds/Show").
		AssertProp("link_hosts.recorded", true).
		AssertProp("link_hosts.hosts.0.host", "track.example.com").
		AssertProp("sending_ip.address", "unknown").Body
	empty := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<empty@example.com>",
		FromAddress: "ada@news.example.co.uk", Subject: "Empty links", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(actions.BuildSeedDiagnostics("ada@news.example.co.uk", "hello", ""))
			return &d
		}(),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &empty); err != nil {
		t.Fatal(err)
	}

	legacyBody := client.ActingAs(&user).Get("/seed-tests/"+itoa(legacy.ID)).AssertOK().
		AssertProp("link_hosts.recorded", false).
		AssertProp("sending_ip.address", "unknown").Body
	client.ActingAs(&user).Get("/seed-tests/"+itoa(empty.ID)).AssertOK().
		AssertProp("link_hosts.recorded", true).
		AssertPropCount("link_hosts.hosts", 0).
		AssertProp("link_hosts.omitted", 0)
	forbidden := []string{"https://", "http://", "token", "?q", "<a", "html_body"}
	for _, html := range []string{recordedBody, legacyBody} {
		match := regexp.MustCompile(`data-page="app"[^>]*>(.*?)</script>`).FindStringSubmatch(html)
		if match == nil {
			t.Fatal("missing inertia page JSON")
		}
		if err := json.Unmarshal([]byte(match[1]), new(map[string]any)); err != nil {
			t.Fatal(err)
		}
		for _, needle := range forbidden {
			if strings.Contains(match[1], needle) {
				t.Fatalf("inertia props contain %q in %s", needle, match[1])
			}
		}
	}
}
