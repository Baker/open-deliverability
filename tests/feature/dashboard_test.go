package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDashboardOmitsMonitorsThatHaveNotBeenScanned(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	quiet := models.MonitoredDomain{TeamID: team.ID, Domain: "quiet.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &quiet); err != nil {
		t.Fatal(err)
	}
	scanned := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &scanned); err != nil {
		t.Fatal(err)
	}
	recordScan(t, client, &scanned, []string{"clean", "clean", "clean"})

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("checks.0.target", "news.example.com").
		AssertProp("checks.0.listed", 0).
		AssertProp("checks.0.total", enabledCount(t, client, "domain")).
		AssertProp("checks.0.status", "clean").
		AssertProp("checks.0.href", "/monitored-domains/"+itoa(scanned.ID)).
		AssertPropMissing("checks.1")
}

func TestDashboardCountsHitsAndKeepsErrorsOutOfTheHitCount(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	blocked := models.MonitoredDomain{TeamID: team.ID, Domain: "blocked.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &blocked); err != nil {
		t.Fatal(err)
	}
	recordScan(t, client, &blocked, []string{"clean", "clean", "error"})

	client.Travel(time.Minute)
	mixed := models.MonitoredDomain{TeamID: team.ID, Domain: "mixed.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &mixed); err != nil {
		t.Fatal(err)
	}
	mixedPattern := []string{"listed", "error", "listed"}
	recordScan(t, client, &mixed, mixedPattern)
	domains := enabledCount(t, client, "domain")

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("checks.0.target", "mixed.example.com").
		AssertProp("checks.0.listed", cycleListed(mixedPattern, domains)).
		AssertProp("checks.0.total", domains).
		AssertProp("checks.0.status", "listed").
		AssertProp("checks.0.href", "/monitored-domains/"+itoa(mixed.ID)).
		AssertProp("checks.1.target", "blocked.example.com").
		AssertProp("checks.1.listed", 0).
		AssertProp("checks.1.total", domains).
		AssertProp("checks.1.status", "clean").
		AssertProp("checks.1.href", "/monitored-domains/"+itoa(blocked.ID))
}

func TestDashboardReplacesAScanAfterTheClockMoves(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	recordScan(t, client, &domain, []string{"listed", "clean", "clean"})
	client.Travel(time.Minute)
	recordScan(t, client, &domain, []string{"clean", "clean", "clean"})
	stored, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", domain.MorphName()).
		WhereEq("target_id", domain.ID).
		Latest("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("checks.0.listed", 0).
		AssertProp("checks.0.total", enabledCount(t, client, "domain")).
		AssertProp("checks.0.status", "clean").
		AssertProp("checks.0.checked_at", stored.CheckedAt).
		AssertPropMissing("checks.1")
}

func TestDashboardHidesAnotherTeamsScans(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	owner, team := member(client, false)
	other, _ := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	recordScan(t, client, &domain, []string{"listed", "clean", "clean"})

	client.ActingAs(&owner).Get("/dashboard").AssertOK().
		AssertProp("checks.0.target", "news.example.com")
	client.ActingAs(&other).Get("/dashboard").AssertOK().
		AssertProp("checks", []any{})
}

func TestDashboardKeepsTheEightNewestScans(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	var newest, eighth string
	for i := range 9 {
		domain := models.MonitoredDomain{
			TeamID:     team.ID,
			Domain:     string(rune('a'+i)) + ".example.com",
			LastStatus: "unknown",
		}
		if err := model.Create(client.Context(), &domain); err != nil {
			t.Fatal(err)
		}
		recordScan(t, client, &domain, []string{"clean", "clean", "clean"})
		if i == 1 {
			eighth = domain.Domain
		}
		if i == 8 {
			newest = domain.Domain
		}
		client.Travel(time.Minute)
	}

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("checks.0.target", newest).
		AssertProp("checks.7.target", eighth).
		AssertPropMissing("checks.8")
}

func TestDashboardKeepsRawPlacementsAndNormalizesSummary(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-unrecognized@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<unrecognized@example.com>",
		FromAddress: "news@example.com", Subject: "Odd folder", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}), Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	inbox := newInbox()
	inbox.Address = "inbox-unrecognized@gmail.com"
	inbox.Username = inbox.Address
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	odd := newInbox()
	odd.Address = "odd@gmail.com"
	odd.Username = odd.Address
	if err := model.Create(client.Context(), &odd); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SeedPlacement{
		SeedTestID: test.ID, SeedInboxID: inbox.ID, Status: "inbox",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SeedPlacement{
		SeedTestID: test.ID, SeedInboxID: odd.ID, Status: "weird-folder",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("tests.0.placements.inbox", 1).
		AssertProp("tests.0.placements.weird-folder", 1).
		AssertProp("tests.0.placement_summary.counts.unrecognized", 1).
		AssertProp("tests.0.placement_summary.counts.inbox", 1).
		AssertPropMissing("tests.0.placement_summary.counts.error")
}

func TestDashboardCountsWhereSeedMailLanded(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	seedTest := models.SeedTest{
		TeamID:                team.ID,
		SeedAddressID:         address.ID,
		MessageID:             "<launch@example.com>",
		FromAddress:           "news@example.com",
		Subject:               "Launch",
		ReceivedAt:            date.Now(client.Context()),
		Headers:               db.NewJSON(map[string][]string{"subject": {"Launch"}}),
		AuthenticationResults: db.NewJSON(map[string]any{"spf": "pass"}),
		Status:                "open",
	}
	if err := model.Create(client.Context(), &seedTest); err != nil {
		t.Fatal(err)
	}
	gmail := newInbox()
	gmail.Address = "seed@gmail.com"
	if err := model.Create(client.Context(), &gmail); err != nil {
		t.Fatal(err)
	}
	yahoo := newInbox()
	yahoo.Address = "seed@yahoo.com"
	yahoo.Username = "seed@yahoo.com"
	if err := model.Create(client.Context(), &yahoo); err != nil {
		t.Fatal(err)
	}
	inbox := models.SeedPlacement{
		SeedTestID: seedTest.ID, SeedInboxID: gmail.ID, Status: "inbox",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}
	spam := models.SeedPlacement{
		SeedTestID: seedTest.ID, SeedInboxID: yahoo.ID, Status: "spam",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &spam); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("tests.0.subject", "Launch").
		AssertProp("tests.0.from_address", "news@example.com").
		AssertProp("tests.0.placements_count", 2).
		AssertProp("tests.0.placements.inbox", 1).
		AssertProp("tests.0.placements.spam", 1).
		AssertProp("tests.0.placement_summary.total", 2).
		AssertProp("tests.0.placement_summary.rates.inbox", 50.0).
		AssertProp("tests.0.placement_summary.rates.spam", 50.0).
		AssertPropMissing("tests.0.headers").
		AssertPropMissing("tests.0.authentication_results").
		AssertPropMissing("tests.1")
}

func recordScan(t *testing.T, client *laraveltest.Client, domain *models.MonitoredDomain, statuses []string) time.Time {
	t.Helper()
	lists, err := model.Query[models.Blocklist]().WhereEq("kind", "domain").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) == 0 {
		t.Fatal("statuses")
	}
	when := date.Now(client.Context())
	for i, list := range lists {
		check := models.BlocklistCheck{BlocklistID: list.ID, Status: statuses[i%len(statuses)], CheckedAt: when}
		if err := model.CreateRelated(client.Context(), domain, &check, "checks"); err != nil {
			t.Fatal(err)
		}
	}
	return when
}

func enabledCount(t *testing.T, client *laraveltest.Client, kind string) int {
	t.Helper()
	n, err := model.Query[models.Blocklist]().WhereEq("kind", kind).WhereEq("enabled", true).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func cycleListed(pattern []string, n int) int {
	listed := 0
	for i := range n {
		if pattern[i%len(pattern)] == "listed" {
			listed++
		}
	}
	return listed
}
