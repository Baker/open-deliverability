package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestASecondRegistrantIsNotTheOperator(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"first_name":            {"Ada"},
		"last_name":             {"Lovelace"},
		"company_name":          {"Analytical Engines"},
		"email":                 {"ada@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/email/verify")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/register", url.Values{
		"first_name":            {"Grace"},
		"last_name":             {"Hopper"},
		"company_name":          {"US Navy"},
		"email":                 {"grace@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/email/verify")

	client.AssertDatabaseHas("users", db.Values{"email": "grace@example.com", "is_admin": false})
	client.Get("/admin/blocklists").AssertRedirect("/email/verify")
	grace, err := model.Query[models.User]().WhereEq("email", "grace@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &grace, db.Values{"email_verified_at": grace.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	client.Get("/admin/blocklists").AssertForbidden()
	client.Get("/admin/seed-inboxes").AssertForbidden()
}

func TestLocalAccountsSeedAfterASelfSignupOperator(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{
		"first_name":            {"Ada"},
		"last_name":             {"Lovelace"},
		"company_name":          {"Analytical Engines"},
		"email":                 {"ada@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/email/verify")

	client.Command("db:seed database").AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com", "is_admin": true})
	client.AssertDatabaseHas("users", db.Values{"email": "admin@example.com", "is_admin": false})
	client.AssertDatabaseHas("users", db.Values{"email": "user@example.com", "is_admin": false})
	client.AssertDatabaseCount("users", 3)
	client.AssertDatabaseCount("teams", 3)
	admins, err := model.Query[models.User]().WhereEq("is_admin", true).Count(client.Context())
	if err != nil || admins != 1 {
		t.Fatalf("operators = %d err=%v", admins, err)
	}
}

func TestAFailedSignupLeavesNoTeam(t *testing.T) {
	client := tests.New(t)
	form := actions.Registration{FirstName: "Ada", LastName: "Lovelace", CompanyName: "Analytical Engines", Email: "ada@example.com", Password: "password"}
	if _, err := actions.Register(client.Context(), form); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.Register(client.Context(), form); err == nil {
		t.Fatal("a second signup with the same email should fail")
	}
	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("teams", 1)
}

func TestAFailedRotationKeepsFourTriggerAddresses(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	if _, err := actions.EnsureSeedAddresses(client.Context(), team.ID); err != nil {
		t.Fatal(err)
	}
	current, err := model.Query[models.SeedAddress]().WhereEq("team_id", team.ID).WhereEq("active", true).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	services.From(client.Context()).SeedTriggerDomain = ""
	client.ActingAs(&user).Post("/seed-addresses/"+itoa(current.ID)+"/rotations", nil).AssertStatus(500)

	active, err := model.Query[models.SeedAddress]().WhereEq("team_id", team.ID).WhereEq("active", true).Count(client.Context())
	if err != nil || active != 4 {
		t.Fatalf("active addresses = %d err=%v", active, err)
	}
}

func TestAWebhookRetryPollsPendingPlacements(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	inbox := newInbox()
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}

	if _, _, created, err := actions.OpenSeedTest(client.Context(), actions.InboundMessage{
		From:      "ada@example.com",
		To:        []string{address.Address},
		Subject:   "Placement check",
		MessageID: "<retry@example.com>",
	}); err != nil || !created {
		t.Fatalf("open test: created=%v err=%v", created, err)
	}

	queued := queuetest.New(client)
	webhook(client).PostJSON("/api/webhooks/inbound-parse", seedPayload(address.Address, "<retry@example.com>", "Placement check")).AssertNoContent()
	queued.AssertPushed[jobs.PollSeedPlacement]()
	client.AssertDatabaseCount("seed_tests", 1)
}

func TestTheSweepContinuesAfterOneMonitorFails(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	broken := models.MonitoredIP{TeamID: team.ID, Address: "203.0.113.10", LastStatus: "unknown"}
	later := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.11", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &broken); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &later); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.CheckBlocklists{}).AssertSucceeded()

	updated, err := model.Find[models.MonitoredIP](client.Context(), later.ID)
	if err != nil || updated.LastStatus == "unknown" {
		t.Fatalf("later monitor status = %s err=%v", updated.LastStatus, err)
	}
}

func TestRemovingASeedInboxKeepsPastPlacements(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	admin, _ := member(client, true)
	inbox := newInbox()
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<kept@example.com>",
		ReceivedAt: time.Now(), Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{}), Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	placement := models.SeedPlacement{
		SeedTestID: test.ID, SeedInboxID: inbox.ID, Status: "inbox",
		Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{}),
	}
	if err := model.Create(client.Context(), &placement); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Delete("/admin/seed-inboxes/" + itoa(inbox.ID)).AssertRedirect("/admin/seed-inboxes")

	client.AssertDatabaseHas("seed_placements", db.Values{"id": placement.ID, "status": "inbox"})
	kept, err := model.Find[models.SeedInbox](client.Context(), inbox.ID)
	if err != nil || kept.Active {
		t.Fatalf("inbox active = %v err=%v", kept.Active, err)
	}
	client.ActingAs(&user).Get("/seed-tests/" + itoa(test.ID)).AssertOK().AssertSee(inbox.Address)
}
