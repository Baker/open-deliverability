package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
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
		if err := model.CreateRelated(client.Context(), domain, "checks", &check); err != nil {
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
