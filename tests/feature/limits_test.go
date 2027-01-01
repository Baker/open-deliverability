package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/actions"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestSharedLimitsRefuseTheNextAttempt(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	signedIn := client.ActingAs(&user)

	signedIn.Post("/monitored-ips", url.Values{"address": {"198.51.100.20"}}).AssertRedirect("/monitored-ips")
	ip, err := model.Query[models.MonitoredIP]().WhereEq("address", "198.51.100.20").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).AssertRedirect("/monitored-ips/" + itoa(ip.ID))
	signedIn.Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).AssertRedirect("/monitored-ips/" + itoa(ip.ID))

	signedIn.Post("/monitored-domains", url.Values{"domain": {"limits.example"}}).AssertRedirect("/monitored-domains")
	domain, err := model.Query[models.MonitoredDomain]().WhereEq("domain", "limits.example").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/monitored-domains/"+itoa(domain.ID)+"/checks", nil).AssertRedirect("/monitored-domains/" + itoa(domain.ID))
	signedIn.Post("/monitored-domains/"+itoa(domain.ID)+"/checks", nil).AssertRedirect("/monitored-domains/" + itoa(domain.ID))

	for range 20 {
		client.WithHeader("Authorization", "Basic "+basic("inbound:wrong")).PostJSON("/api/webhooks/inbound-parse", map[string]any{
			"to":         []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
			"message_id": "<limit@example.com>",
		}).AssertUnauthorized()
	}
	client.WithHeader("Authorization", "Basic "+basic("inbound:wrong")).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to":         []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
		"message_id": "<limit@example.com>",
	}).AssertStatus(429)
}

func TestSeedTestsStopAtTheHourlyLimit(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "limits@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
			"to":         []map[string]string{{"Name": "", "Address": "limits@seed.test"}},
			"message_id": "<hour-" + itoa(int64(i)) + "@example.com>",
		}).AssertNoContent()
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to":         []map[string]string{{"Name": "", "Address": "limits@seed.test"}},
		"message_id": "<hour-over@example.com>",
	}).AssertStatus(429)
}

func TestDraftImportsStopAtTheTeamLimit(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	signedIn := client.ActingAs(&user)

	for i := range actions.MaxDraftImportsPerTeam {
		signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "address\n203.0.113.8\n")).
			AssertRedirect("/monitored-ips/imports/" + itoa(int64(i+1)))
	}
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "address\n203.0.113.9\n")).
		AssertInvalid("file")
	for i := range actions.MaxDraftImportsPerTeam {
		signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "domain\nmail.example\n")).
			AssertRedirect("/monitored-domains/imports/" + itoa(int64(actions.MaxDraftImportsPerTeam+i+1)))
	}
	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "domain\nnews.example\n")).
		AssertInvalid("file")
}

func TestRegistrationStopsAfterFiveAttempts(t *testing.T) {
	client := tests.New(t)
	for i := range 5 {
		email := "limit-" + itoa(int64(i)) + "@example.com"
		client.Post("/register", url.Values{
			"first_name":            {"Limit"},
			"last_name":             {"User"},
			"company_name":          {"Limit Co"},
			"email":                 {email},
			"password":              {"password"},
			"password_confirmation": {"password"},
		}).AssertRedirect("/email/verify")
		client.Post("/logout", nil).AssertRedirect("/login")
	}
	client.Post("/register", url.Values{
		"first_name":            {"Limit"},
		"last_name":             {"User"},
		"company_name":          {"Limit Co"},
		"email":                 {"limit-over@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertInvalid("email")
}

func TestInboundMailIsClippedAndAStaleTimestampIsReplaced(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "clip@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}

	headers := map[string][]string{}
	for i := range 101 {
		headers["X-"+itoa(int64(i))] = []string{"ok"}
	}

	future := time.Now().Add(2 * time.Hour)
	test, _, created, err := actions.OpenSeedTest(client.Context(), actions.InboundMessage{
		From:       strings.Repeat("f", 400) + "@example.com",
		To:         []string{"clip@seed.test"},
		Subject:    strings.Repeat("s", 1200),
		MessageID:  "<clip@example.com>",
		ReceivedAt: future,
		Headers:    headers,
		TextBody:   "clipped",
	})
	if err != nil || !created {
		t.Fatalf("open: created=%v err=%v", created, err)
	}
	if len([]rune(test.Subject)) != 998 || len([]rune(test.FromAddress)) != 320 {
		t.Fatalf("subject=%d from=%d", len([]rune(test.Subject)), len([]rune(test.FromAddress)))
	}
	if test.ReceivedAt.After(time.Now().Add(time.Minute)) || test.ReceivedAt.Equal(future) {
		t.Fatalf("received_at = %s", test.ReceivedAt)
	}
	if len(test.Headers.V) != 100 {
		t.Fatalf("header names = %d", len(test.Headers.V))
	}

	values := make([]string, 21)
	for i := range values {
		values[i] = "v"
	}
	detailed, _, created, err := actions.OpenSeedTest(client.Context(), actions.InboundMessage{
		From:      "sender@example.com",
		To:        []string{"clip@seed.test"},
		Subject:   "headers",
		MessageID: "<headers@example.com>",
		Headers: map[string][]string{
			"X-Long": {strings.Repeat("h", 2001)},
			"X-Many": values,
		},
	})
	if err != nil || !created {
		t.Fatalf("headers: created=%v err=%v", created, err)
	}
	if got := detailed.Headers.V["X-Long"]; len(got) != 1 || len([]rune(got[0])) != 2000 {
		t.Fatalf("long header = %v", got)
	}
	if got := detailed.Headers.V["X-Many"]; len(got) != 20 {
		t.Fatalf("header values = %d", len(got))
	}
}

func TestTheMonitorMigrationDropsDuplicatesAndUpgradesDelistLinks(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	ctx := client.Context()

	if err := schema.Alter(ctx, "monitored_ips", func(table *schema.Blueprint) {
		table.DropUnique("monitored_ips_team_address_unique")
	}); err != nil {
		t.Fatal(err)
	}
	if err := schema.Alter(ctx, "monitored_domains", func(table *schema.Blueprint) {
		table.DropUnique("monitored_domains_team_domain_unique")
	}); err != nil {
		t.Fatal(err)
	}

	keptIP := monitorIP(t, client, team, "203.0.113.40", "ipv4", "kept")
	monitorIP(t, client, team, " 203.0.113.40", "ipv4", "dup")
	keptDomain := monitorDomain(t, client, team, "dup.example", "kept")
	monitorDomain(t, client, team, " dup.example", "dup")

	list, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	plain := "https://check.spamhaus.org/"
	insecure := "http://www.spamhaus.org/lookup/"
	if _, err := db.Table("blocklists").WhereEq("id", list.ID).Update(ctx, db.Values{"delist_url": insecure}); err != nil {
		t.Fatal(err)
	}
	other, err := model.Query[models.Blocklist]().WhereEq("zone", "bl.spamcop.net").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("blocklists").WhereEq("id", other.ID).Update(ctx, db.Values{"delist_url": plain}); err != nil {
		t.Fatal(err)
	}

	if err := migrations.HardenMonitorAndDelistURLs(ctx); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("monitored_ips", 1)
	client.AssertDatabaseHas("monitored_ips", db.Values{"id": keptIP.ID, "address": "203.0.113.40"})
	client.AssertDatabaseCount("monitored_domains", 1)
	client.AssertDatabaseHas("monitored_domains", db.Values{"id": keptDomain.ID, "domain": "dup.example"})
	client.AssertDatabaseHas("blocklists", db.Values{"id": list.ID, "delist_url": "https://www.spamhaus.org/lookup/"})
	client.AssertDatabaseHas("blocklists", db.Values{"id": other.ID, "delist_url": plain})
}
