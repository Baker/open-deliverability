package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestSeedPlacementRatesTenPlacementExample(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedTestFixture(t, client, team, "Mixed placement")

	inboxes := []models.SeedInbox{
		seedInbox("gmail", "g1@gmail.com"),
		seedInbox("gmail", "g2@gmail.com"),
		seedInbox("gmail", "g3@gmail.com"),
		seedInbox("gmail", "g4@gmail.com"),
		seedInbox("gmail", "g5@gmail.com"),
		seedInbox("gmail", "g6@gmail.com"),
		seedInbox("outlook", "o1@outlook.com"),
		seedInbox("outlook", "o2@outlook.com"),
		seedInbox("imap", "i1@corp.test"),
		seedInbox("imap", "i2@corp.test"),
	}
	statuses := []string{"inbox", "inbox", "inbox", "inbox", "promotions", "promotions", "spam", "spam", "missing", "error"}
	for i := range inboxes {
		if err := model.Create(client.Context(), &inboxes[i]); err != nil {
			t.Fatal(err)
		}
		placement := models.SeedPlacement{
			SeedTestID: test.ID, SeedInboxID: inboxes[i].ID, Status: statuses[i],
			Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
		}
		if err := model.Create(client.Context(), &placement); err != nil {
			t.Fatal(err)
		}
	}

	resp := client.ActingAs(&user).Get("/seed-tests/" + itoa(test.ID)).AssertOK()
	resp.AssertProp("placement_summary.overall.total", 10).
		AssertProp("placement_summary.overall.provisional", false).
		AssertProp("placement_summary.overall.counts.inbox", 4).
		AssertProp("placement_summary.overall.counts.promotions", 2).
		AssertProp("placement_summary.overall.counts.spam", 2).
		AssertProp("placement_summary.overall.counts.missing", 1).
		AssertProp("placement_summary.overall.counts.error", 1).
		AssertProp("placement_summary.overall.rates.inbox", 40.0).
		AssertProp("placement_summary.overall.rates.promotions", 20.0).
		AssertProp("placement_summary.overall.rates.spam", 20.0).
		AssertProp("placement_summary.overall.rates.missing", 10.0).
		AssertProp("placement_summary.overall.rates.error", 10.0).
		AssertPropMissing("placement_summary.overall.rates.pending").
		AssertProp("placement_summary.by_provider.gmail.total", 6).
		AssertProp("placement_summary.by_provider.outlook.counts.spam", 2).
		AssertProp("placement_summary.by_provider.imap.counts.error", 1)

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("tests.0.placement_summary.total", 10).
		AssertProp("tests.0.placement_summary.rates.inbox", 40.0).
		AssertProp("tests.0.placements.inbox", 4)
}

func TestSeedPlacementRatesProvisionalAndEmpty(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	pending := seedTestFixture(t, client, team, "Still polling")
	gmail := seedInbox("gmail", "wait@gmail.com")
	if err := model.Create(client.Context(), &gmail); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SeedPlacement{
		SeedTestID: pending.ID, SeedInboxID: gmail.ID, Status: "pending",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/seed-tests/"+itoa(pending.ID)).AssertOK().
		AssertProp("placement_summary.overall.provisional", true).
		AssertProp("placement_summary.overall.rates.pending", 100.0)

	empty := seedTestFixture(t, client, team, "No inboxes")
	client.ActingAs(&user).Get("/seed-tests/"+itoa(empty.ID)).AssertOK().
		AssertProp("placement_summary.overall.total", 0).
		AssertPropMissing("placement_summary.overall.rates")
}

func TestSeedPlacementRatesDeactivatedInboxStillCounts(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedTestFixture(t, client, team, "Retired inbox")
	inbox := seedInbox("imap", "retired@corp.test")
	inbox.Active = false
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SeedPlacement{
		SeedTestID: test.ID, SeedInboxID: inbox.ID, Status: "spam",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("placement_summary.overall.total", 1).
		AssertProp("placement_summary.overall.rates.spam", 100.0).
		AssertProp("placements.0.address", "retired@corp.test")
}

func TestSeedPlacementRatesHideAnotherTeamsTests(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	other, _ := member(client, false)
	test := seedTestFixture(t, client, team, "Owner only")
	inbox := seedInbox("gmail", "owner@gmail.com")
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SeedPlacement{
		SeedTestID: test.ID, SeedInboxID: inbox.ID, Status: "inbox",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/dashboard").AssertOK().
		AssertProp("tests.0.placement_summary.counts.inbox", 1)
	client.ActingAs(&other).Get("/dashboard").AssertOK().
		AssertProp("tests", []any{})
	client.ActingAs(&other).Get("/seed-tests/" + itoa(test.ID)).AssertNotFound()
}

func seedTestFixture(t *testing.T, client *laraveltest.Client, team models.Team, subject string) models.SeedTest {
	t.Helper()
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-" + subject + "@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<" + subject + ">",
		FromAddress: "news@example.com", Subject: subject, ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	return test
}

func seedInbox(provider, address string) models.SeedInbox {
	inbox := newInbox()
	inbox.Provider = provider
	inbox.Address = address
	inbox.Username = address
	if provider == "outlook" {
		inbox.Host = "outlook.office365.com"
	} else if provider == "imap" {
		inbox.Host = "imap.corp.test"
	}
	return inbox
}
