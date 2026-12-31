package feature_test

import (
	"context"
	"encoding/base64"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/dnsbl"
	"app/jobs"
	"app/mailboxes"
	"app/models"
	"app/services"
	"app/tests"
)

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestRegistrationCreatesATeamAndTriggerAddress(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"first_name":            {"Ada"},
		"last_name":             {"Lovelace"},
		"company_name":          {"  Analytical   Engines  "},
		"email":                 {"ada@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/email/verify")

	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com", "is_admin": true})
	client.AssertDatabaseCount("teams", 1)
	client.AssertDatabaseHas("teams", db.Values{"name": "Analytical Engines"})
	client.AssertDatabaseHas("team_memberships", db.Values{"role": "owner"})
	client.AssertDatabaseCount("seed_addresses", 4)
}

func TestAnInvalidIPIsRejected(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)

	client.ActingAs(&user).Post("/monitored-ips", url.Values{"address": {"not-an-ip"}}).AssertInvalid("address")
	client.AssertDatabaseCount("monitored_ips", 0)
}

func TestTeamsCannotReadEachOthersMonitors(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	other, _ := member(client, false)
	monitor := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &monitor); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/monitored-ips/" + itoa(monitor.ID)).AssertOK()
	client.ActingAs(&other).Get("/monitored-ips/" + itoa(monitor.ID)).AssertNotFound()

	address := models.SeedAddress{TeamID: team.ID, Address: "owner@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	seedTest := models.SeedTest{
		TeamID:                team.ID,
		SeedAddressID:         address.ID,
		MessageID:             "<private@example.com>",
		ReceivedAt:            time.Now(),
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{}),
		Status:                "open",
	}
	if err := model.Create(client.Context(), &seedTest); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&other).Get("/seed-tests/" + itoa(seedTest.ID)).AssertNotFound()
}

func TestMembersCanOpenTheApp(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}

	signedIn := client.ActingAs(&user)
	signedIn.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	signedIn.Get("/monitored-ips").AssertOK().AssertInertia("Monitors/IPs")
	signedIn.Get("/monitored-domains").AssertOK().AssertInertia("Monitors/Domains")
	signedIn.Get("/seed-list").AssertOK().AssertInertia("Seeds/List").AssertSee("trigger@seed.test").AssertProp("can_rotate", true)
	signedIn.Get("/seed-tests").AssertOK().AssertInertia("Seeds/Index")
	signedIn.Get("/login").AssertRedirect("/dashboard")
}

func TestSeedListDownloadsAsCSV(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	inbox := newInbox()
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}

	client.Get("/seed-list.csv").AssertRedirect("/login")

	addresses, err := model.Query[models.SeedAddress]().
		WhereEq("team_id", *user.CurrentTeamID).
		WhereEq("active", true).
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(addresses) != 0 {
		t.Fatalf("addresses before download = %d err=%v", len(addresses), err)
	}

	name := "seed-list-" + date.Now(client.Context()).Format(time.DateOnly) + ".csv"
	response := client.ActingAs(&user).Get("/seed-list.csv").
		AssertOK().
		AssertDownload(name).
		AssertSee("address,kind,provider").
		AssertSee("panel,gmail").
		AssertSee(inbox.Address).
		AssertDontSee(inbox.Password.Value)

	addresses, err = model.Query[models.SeedAddress]().
		WhereEq("team_id", *user.CurrentTeamID).
		WhereEq("active", true).
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(addresses) != 4 {
		t.Fatalf("addresses = %d err=%v", len(addresses), err)
	}
	for _, address := range addresses {
		response.AssertSee(address.Address + ",trigger,")
	}
}

func TestOnlyAdminsManageSeedInboxes(t *testing.T) {
	client := tests.New(t)
	memberUser, _ := member(client, false)
	admin, _ := member(client, true)

	client.ActingAs(&memberUser).Get("/admin/seed-inboxes").AssertForbidden()
	client.ActingAs(&admin).Get("/admin/seed-inboxes").AssertOK().AssertInertia("Admin/SeedInboxes")
}

func TestBlocklistResultsAreListedCleanOrBlocked(t *testing.T) {
	listed := netip.MustParseAddr("127.0.0.2")
	policy := netip.MustParseAddr("127.255.255.254")
	if dnsbl.Interpret([]netip.Addr{listed}, nil).Status != dnsbl.Listed {
		t.Fatal("expected a listing return code to be listed")
	}
	if dnsbl.Interpret([]netip.Addr{policy}, nil).Status != dnsbl.Error {
		t.Fatal("expected a policy return code to be an error")
	}
	if dnsbl.Interpret(nil, &net.DNSError{IsNotFound: true}).Status != dnsbl.Clean {
		t.Fatal("expected NXDOMAIN to be clean")
	}

	host, err := dnsbl.Host("ipv6", "zen.spamhaus.org", "2001:db8::1")
	if err != nil {
		t.Fatal(err)
	}
	if host != "1.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.8.b.d.0.1.0.0.2.zen.spamhaus.org" {
		t.Fatalf("ipv6 reverse host = %s", host)
	}
	if _, err := dnsbl.Host("ipv4", "zen.spamhaus.org", "2001:db8::1"); err == nil {
		t.Fatal("an ipv4 list does not take an ipv6 address")
	}
	if _, err := dnsbl.Host("ipv6", "zen.spamhaus.org", "203.0.113.10"); err == nil {
		t.Fatal("an ipv6 list does not take an ipv4 address")
	}
	mapped, err := dnsbl.Host("ipv4", "zen.spamhaus.org", "::ffff:203.0.113.10")
	if err != nil {
		t.Fatal(err)
	}
	if mapped != "10.113.0.203.zen.spamhaus.org" {
		t.Fatalf("ipv4-mapped reverse host = %s", mapped)
	}
}

func TestCheckingAnIPRecordsTheRollup(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.4")},
	}}

	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)

	updated, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LastStatus != "listed" {
		t.Fatalf("last status = %s, want listed", updated.LastStatus)
	}

	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.255.255.254")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	updated, err = model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LastStatus != "clean" {
		t.Fatalf("last status = %s, want clean", updated.LastStatus)
	}
}

func TestURIBLBlockedQueryIsNotAListing(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "multi.uribl.com", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	dns := mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.1")},
	}}
	services.From(client.Context()).DNS = dns

	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
		AssertProp("monitor.last_status", "clean").
		AssertProp("checks.2.status", "error").
		AssertProp("checks.2.return_code", "127.0.0.1").
		AssertProp("checks.2.note", "query blocked").
		AssertProp("listings", []any{})

	dns.hosts[host] = []netip.Addr{netip.MustParseAddr("127.0.0.6")}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
		AssertProp("monitor.last_status", "listed").
		AssertProp("checks.2.status", "listed").
		AssertProp("checks.2.return_code", "127.0.0.6").
		AssertProp("checks.2.note", "black, grey").
		AssertProp("listings.0.note", "black, grey").
		AssertPropMissing("listings.0.ended_at")
}

func TestSURBLBlockedQueryIsNotAListing(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "multi.surbl.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	dns := mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.1")},
	}}
	services.From(client.Context()).DNS = dns

	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
		AssertProp("monitor.last_status", "clean").
		AssertProp("checks.1.status", "error").
		AssertProp("checks.1.return_code", "127.0.0.1").
		AssertProp("checks.1.note", "query blocked").
		AssertProp("listings", []any{})

	dns.hosts[host] = []netip.Addr{netip.MustParseAddr("127.0.0.80")}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
		AssertProp("monitor.last_status", "listed").
		AssertProp("checks.1.status", "listed").
		AssertProp("checks.1.note", "MW, ABUSE").
		AssertProp("listings.0.note", "MW, ABUSE").
		AssertPropMissing("listings.1")
}

func TestBlockedSURBLQueryLeavesAnotherListingIntact(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	dbl, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	surbl, err := dnsbl.Host("domain", "multi.surbl.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		dbl:   {netip.MustParseAddr("127.0.0.2")},
		surbl: {netip.MustParseAddr("127.0.0.1")},
	}}

	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
		AssertProp("monitor.last_status", "listed").
		AssertProp("checks.0.status", "listed").
		AssertProp("checks.0.return_code", "127.0.0.2").
		AssertPropMissing("checks.0.note").
		AssertProp("checks.1.status", "error").
		AssertProp("checks.1.note", "query blocked").
		AssertProp("listings.0.name", "Spamhaus DBL").
		AssertProp("listings.0.return_code", "127.0.0.2").
		AssertPropMissing("listings.0.note").
		AssertPropMissing("listings.1")
}

func TestDashboardKeepsTheLatestScanSeparate(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	uribl, err := dnsbl.Host("domain", "multi.uribl.com", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host:  {netip.MustParseAddr("127.0.0.2")},
		uribl: {netip.MustParseAddr("127.0.0.1")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	services.From(client.Context()).DNS = mapDNS{}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("checks.0.target", "203.0.113.10").
		AssertProp("checks.0.listed", 0).
		AssertProp("checks.0.total", enabledCount(t, client, "ipv4")).
		AssertProp("checks.0.status", "clean").
		AssertProp("checks.0.href", "/monitored-ips/"+itoa(ip.ID)).
		AssertProp("checks.1.target", "news.example.com").
		AssertProp("checks.1.listed", 0).
		AssertProp("checks.1.total", enabledCount(t, client, "domain")).
		AssertProp("checks.1.status", "clean").
		AssertProp("checks.1.href", "/monitored-domains/"+itoa(domain.ID)).
		AssertPropMissing("checks.2")
}

func TestInboundParseOpensOneTestAndIgnoresStrangers(t *testing.T) {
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
	queued := queuetest.New(client)
	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Name": "Ada", "Address": "ada@example.com"}},
		"to":         []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
		"subject":    "Placement check",
		"message_id": "<seed-1@example.com>",
		"headers":    map[string][]string{"X-Test": {"1"}},
		"text_body":  "hello",
		"authentication_results": map[string]any{
			"spf":   map[string]any{"result": "pass"},
			"dmarc": map[string]any{"result": "pass"},
		},
	}

	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	client.PostJSON("/api/webhooks/inbound-parse", body).AssertUnauthorized()

	client.AssertDatabaseCount("seed_tests", 1)
	client.AssertDatabaseHas("seed_tests", db.Values{
		"team_id":    team.ID,
		"message_id": "<seed-1@example.com>",
		"subject":    "Placement check",
	})
	queued.AssertPushedTimes[jobs.PollSeedPlacement](2)

	stranger := map[string]any{
		"from":       []map[string]string{{"Name": "", "Address": "ada@example.com"}},
		"to":         []map[string]string{{"Name": "", "Address": "other@seed.test"}},
		"message_id": "<other@example.com>",
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", stranger).AssertNoContent()
	client.AssertDatabaseCount("seed_tests", 1)
}

func TestPlacementFollowsTheFolderAndGivesUpAtTheDeadline(t *testing.T) {
	if mailboxes.Classify("inbox", "INBOX", nil, map[string][]string{"X-GM-LABELS": {"Category Promotions"}}) != "promotions" {
		t.Fatal("gmail promotions label should win over inbox")
	}
	if mailboxes.Classify("", "[Gmail]/Spam", nil, nil) != "spam" {
		t.Fatal("spam folder")
	}
	if mailboxes.Classify("", "Junk", nil, nil) != "spam" {
		t.Fatal("junk folder")
	}
	if mailboxes.Classify("social", "[Gmail]/Social", nil, nil) != "social" {
		t.Fatal("social folder")
	}
	if mailboxes.Classify("updates", "[Gmail]/Updates", nil, nil) != "updates" {
		t.Fatal("updates folder")
	}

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
	testRow := models.SeedTest{
		TeamID:                team.ID,
		SeedAddressID:         address.ID,
		MessageID:             "<seed-2@example.com>",
		FromAddress:           "ada@example.com",
		Subject:               "Hello",
		ReceivedAt:            time.Now(),
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{}),
		Status:                "open",
	}
	if err := model.Create(client.Context(), &testRow); err != nil {
		t.Fatal(err)
	}
	placement := models.SeedPlacement{
		SeedTestID:  testRow.ID,
		SeedInboxID: inbox.ID,
		Status:      "pending",
		Metadata:    db.NewJSON(models.PlacementMetadata{}),
		Headers:     db.NewJSON(map[string][]string{}),
	}
	if err := model.Create(client.Context(), &placement); err != nil {
		t.Fatal(err)
	}

	box := &fakeMailbox{located: mailboxes.Located{
		Found:   true,
		Folder:  "[Gmail]/Promotions",
		Hint:    "promotions",
		Headers: map[string][]string{"From": {"Ada <ada@example.com>"}},
	}}
	services.From(client.Context()).Mailboxes = box
	client.Attempt(jobs.PollSeedPlacement{Placement: placement}).AssertSucceeded()

	found, err := model.Find[models.SeedPlacement](client.Context(), placement.ID)
	if err != nil {
		t.Fatal(err)
	}
	if found.Status != "promotions" {
		t.Fatalf("status = %s, want promotions", found.Status)
	}
	if found.Headers.V["From"][0] == "" {
		t.Fatal("expected stored headers")
	}

	otherInbox := newInbox()
	otherInbox.Address = "other@gmail.com"
	otherInbox.Username = "other@gmail.com"
	if err := model.Create(client.Context(), &otherInbox); err != nil {
		t.Fatal(err)
	}
	waiting := models.SeedPlacement{
		SeedTestID:  testRow.ID,
		SeedInboxID: otherInbox.ID,
		Status:      "pending",
		Metadata:    db.NewJSON(models.PlacementMetadata{}),
		Headers:     db.NewJSON(map[string][]string{}),
	}
	if err := model.Create(client.Context(), &waiting); err != nil {
		t.Fatal(err)
	}
	box.located.Found = false
	client.Attempt(jobs.PollSeedPlacement{Placement: waiting}).AssertReleasedAfter(time.Minute)

	client.Travel(31 * time.Minute)
	client.Attempt(jobs.PollSeedPlacement{Placement: waiting}).AssertSucceeded()
	missing, err := model.Find[models.SeedPlacement](client.Context(), waiting.ID)
	if err != nil {
		t.Fatal(err)
	}
	if missing.Status != "missing" {
		t.Fatalf("status = %s, want missing", missing.Status)
	}
}

func TestBrandAdminsCanRotateATriggerAddress(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	other, _ := member(client, false)

	client.ActingAs(&owner).Get("/seed-list").AssertOK().AssertProp("can_rotate", true)
	addresses, err := model.Query[models.SeedAddress]().
		WhereEq("team_id", team.ID).
		WhereEq("active", true).
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(addresses) != 4 {
		t.Fatalf("addresses = %d err=%v", len(addresses), err)
	}

	retired := addresses[0]
	client.ActingAs(&owner).Post("/seed-addresses/"+itoa(retired.ID)+"/rotations", nil).AssertRedirect("/seed-list")
	stored, err := model.Find[models.SeedAddress](client.Context(), retired.ID)
	if err != nil || stored.Active {
		t.Fatalf("retired active=%v err=%v", stored.Active, err)
	}
	client.ActingAs(&owner).Get("/seed-list").AssertOK().AssertDontSee(retired.Address)

	active, err := model.Query[models.SeedAddress]().
		WhereEq("team_id", team.ID).
		WhereEq("active", true).
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(active) != 4 {
		t.Fatalf("active = %d err=%v", len(active), err)
	}

	webhook(client).PostJSON("/api/webhooks/inbound-parse", seedPayload(retired.Address, "<retired@example.com>", "Old trigger")).AssertNoContent()
	client.AssertDatabaseCount("seed_tests", 0)
	webhook(client).PostJSON("/api/webhooks/inbound-parse", seedPayload(active[0].Address, "<fresh@example.com>", "New trigger")).AssertNoContent()
	client.AssertDatabaseCount("seed_tests", 1)

	setRole(t, client, owner, team, models.RoleAdmin)
	client.ActingAs(&owner).Post("/seed-addresses/"+itoa(active[1].ID)+"/rotations", nil).AssertRedirect("/seed-list")

	setRole(t, client, owner, team, models.RoleMember)
	client.ActingAs(&owner).Post("/seed-addresses/"+itoa(active[2].ID)+"/rotations", nil).AssertForbidden()
	client.ActingAs(&owner).Get("/seed-list").AssertOK().AssertProp("can_rotate", false)
	client.ActingAs(&other).Post("/seed-addresses/"+itoa(active[2].ID)+"/rotations", nil).AssertNotFound()
	client.ActingAs(&other).Post("/seed-addresses/"+itoa(retired.ID)+"/rotations", nil).AssertNotFound()
}

func TestBrandAdminsCanRotateEveryTriggerAddress(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	other, _ := member(client, false)
	client.ActingAs(&owner).Get("/seed-list").AssertOK()

	addresses, err := model.Query[models.SeedAddress]().
		WhereEq("team_id", team.ID).
		WhereEq("active", true).
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(addresses) != 4 {
		t.Fatalf("addresses = %d err=%v", len(addresses), err)
	}

	inbox := newInbox()
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).Mailboxes = &fakeMailbox{}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", seedPayload(addresses[0].Address, "<open@example.com>", "Already open")).AssertNoContent()
	client.AssertDatabaseCount("seed_tests", 1)
	opened, err := model.Query[models.SeedTest]().WhereEq("message_id", "<open@example.com>").First(client.Context())
	if err != nil || opened.Status != "open" {
		t.Fatalf("opened status=%s err=%v", opened.Status, err)
	}
	waiting, err := model.Query[models.SeedPlacement]().WhereEq("seed_test_id", opened.ID).First(client.Context())
	if err != nil || waiting.Status != "pending" {
		t.Fatalf("placement status=%s err=%v", waiting.Status, err)
	}

	client.ActingAs(&owner).Post("/seed-address-rotations", nil).AssertRedirect("/seed-list")
	client.AssertDatabaseCount("seed_tests", 1)
	keptTest, err := model.Find[models.SeedTest](client.Context(), opened.ID)
	if err != nil || keptTest.Status != "open" || keptTest.SeedAddressID != addresses[0].ID {
		t.Fatalf("test status=%s address=%d err=%v", keptTest.Status, keptTest.SeedAddressID, err)
	}
	keptPlacement, err := model.Find[models.SeedPlacement](client.Context(), waiting.ID)
	if err != nil || keptPlacement.Status != "pending" {
		t.Fatalf("placement status=%s err=%v", keptPlacement.Status, err)
	}

	for _, address := range addresses {
		stored, err := model.Find[models.SeedAddress](client.Context(), address.ID)
		if err != nil || stored.Active {
			t.Fatalf("address %d active=%v err=%v", address.ID, stored.Active, err)
		}
	}
	client.ActingAs(&owner).Get("/seed-list").AssertOK().AssertDontSee(addresses[0].Address)

	active, err := model.Query[models.SeedAddress]().
		WhereEq("team_id", team.ID).
		WhereEq("active", true).
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(active) != 4 {
		t.Fatalf("active = %d err=%v", len(active), err)
	}

	webhook(client).PostJSON("/api/webhooks/inbound-parse", seedPayload(addresses[0].Address, "<late@example.com>", "Too late")).AssertNoContent()
	client.AssertDatabaseCount("seed_tests", 1)
	webhook(client).PostJSON("/api/webhooks/inbound-parse", seedPayload(active[0].Address, "<fresh@example.com>", "New trigger")).AssertNoContent()
	client.AssertDatabaseCount("seed_tests", 2)

	client.ActingAs(&other).Post("/seed-address-rotations", nil).AssertRedirect("/seed-list")
	kept, err := model.Find[models.SeedAddress](client.Context(), active[0].ID)
	if err != nil || !kept.Active {
		t.Fatalf("other team retired address %d active=%v err=%v", active[0].ID, kept.Active, err)
	}

	setRole(t, client, owner, team, models.RoleMember)
	client.ActingAs(&owner).Post("/seed-address-rotations", nil).AssertForbidden()
	client.Post("/seed-address-rotations", nil).AssertRedirect("/login")
}

func seedPayload(address, messageID, subject string) map[string]any {
	return map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Name": "Ada", "Address": "ada@example.com"}},
		"to":         []map[string]string{{"Name": "", "Address": address}},
		"subject":    subject,
		"message_id": messageID,
	}
}

func member(client *laraveltest.Client, admin bool) (models.User, models.Team) {
	team := client.Create(factories.Team)
	user := client.Create(factories.User, func(user *models.User) {
		user.CurrentTeamID = &team.ID
		user.IsAdmin = admin
	})
	attach(client, user, team)
	return user, team
}

func attach(client *laraveltest.Client, user models.User, team models.Team) {
	membership := models.TeamMembership{TeamID: team.ID, UserID: user.ID, Role: models.RoleOwner}
	if err := model.Create(client.Context(), &membership); err != nil {
		panic(err)
	}
}

func setRole(t *testing.T, client *laraveltest.Client, user models.User, team models.Team, role string) {
	t.Helper()
	membership, err := model.Query[models.TeamMembership]().
		WhereEq("team_id", team.ID).
		WhereEq("user_id", user.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &membership, db.Values{"role": role}); err != nil {
		t.Fatal(err)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func webhook(client *laraveltest.Client) *laraveltest.Client {
	token := base64.StdEncoding.EncodeToString([]byte("inbound:secret"))
	return client.WithHeader("Authorization", "Basic "+token)
}

func newInbox() models.SeedInbox {
	return models.SeedInbox{
		Provider:   "gmail",
		Address:    "seed@gmail.com",
		Host:       "imap.gmail.com",
		Port:       993,
		Encryption: "tls",
		Username:   "seed@gmail.com",
		Password:   crypt.NewEncrypted("secret"),
		Folders:    db.NewJSON(mailboxes.DefaultFolders("gmail")),
		Active:     true,
	}
}

func TestPagesShowBlocklistAndPlacementResults(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, true)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	domain := models.MonitoredDomain{TeamID: team.ID, Label: "Marketing", Domain: "example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	host, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()

	signedIn := client.ActingAs(&user)
	signedIn.Get("/dashboard").AssertOK().AssertInertia("Dashboard").
		AssertProp("counts.listed_domains", 1).
		AssertProp("listed.0.target", "example.com").
		AssertProp("checks.0.target", "example.com").
		AssertProp("checks.0.listed", 1).
		AssertProp("checks.0.total", enabledCount(t, client, "domain")).
		AssertProp("checks.0.status", "listed").
		AssertProp("checks.0.href", "/monitored-domains/"+itoa(domain.ID)).
		AssertPropMissing("checks.1")
	signedIn.Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertSee("Spamhaus DBL").
		AssertSee("listed").
		AssertProp("listings.0.name", "Spamhaus DBL").
		AssertProp("listings.0.return_code", "127.0.0.2").
		AssertPropMissing("listings.0.ended_at").
		AssertPropMissing("listings.1")

	signedIn.Post("/monitored-domains", url.Values{"domain": {"News.Example.com."}}).AssertRedirect("/monitored-domains")
	client.AssertDatabaseHas("monitored_domains", db.Values{"team_id": team.ID, "domain": "news.example.com"})

	inbox := newInbox()
	inbox.Password = crypt.NewEncrypted("mailbox-password-should-stay-server-side")
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	stored, err := model.Find[models.SeedInbox](client.Context(), inbox.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Password.Value != "mailbox-password-should-stay-server-side" {
		t.Fatalf("password round trip = %q", stored.Password.Value)
	}

	services.From(client.Context()).Mailboxes = &fakeMailbox{located: mailboxes.Located{
		Found:        true,
		Folder:       "[Gmail]/Spam",
		Hint:         "spam",
		Headers:      map[string][]string{"From": {"Ada <ada@example.com>"}},
		Flags:        []string{`\Seen`},
		Size:         1200,
		InternalDate: time.Now(),
	}}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Name": "Ada", "Address": "ada@example.com"}},
		"to":         []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
		"subject":    "Placement check",
		"message_id": "<seed-page@example.com>",
		"headers":    map[string][]string{"X-Test": {"1"}},
		"text_body":  "hello",
		"authentication_results": map[string]any{
			"spf":  map[string]any{"result": "pass"},
			"dkim": map[string]any{"valid": true},
		},
	}).AssertNoContent()

	signedIn.Get("/seed-tests").AssertOK().AssertSee("Placement check")
	tests, err := model.Query[models.SeedTest]().WhereEq("message_id", "<seed-page@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Get("/seed-tests/"+itoa(tests.ID)).AssertOK().AssertInertia("Seeds/Show").
		AssertProp("test.authentication_results.spf.result", "pass").
		AssertProp("test.headers.X-Test.0", "1").
		AssertProp("placements.0.status", "spam").
		AssertProp("placements.0.folder", "[Gmail]/Spam").
		AssertDontSee("mailbox-password-should-stay-server-side").
		AssertDontSee("imap.gmail.com")
	signedIn.Get("/admin/seed-inboxes").AssertOK().AssertDontSee("mailbox-password-should-stay-server-side")
}

func TestIPPageShowsListingHistory(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	check := func() {
		client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
		client.Travel(time.Minute)
	}

	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	check()
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.4")}}
	check()
	dns.hosts = nil
	dns.fail = map[string]error{zenHost: &net.DNSError{Err: "timeout", Name: zenHost, IsTimeout: true}}
	check()
	dns.fail = nil
	check()
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.10")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	rows, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", ip.MorphName()).
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("zen checks = %d", len(rows))
	}
	if rows[2].Status != dnsbl.Error || rows[3].Status != dnsbl.Clean || rows[4].Status != dnsbl.Listed {
		t.Fatalf("sequence = %s, %s, %s", rows[2].Status, rows[3].Status, rows[4].Status)
	}
	if !rows[0].CheckedAt.Before(rows[2].CheckedAt) || !rows[2].CheckedAt.Before(rows[3].CheckedAt) || !rows[3].CheckedAt.Before(rows[4].CheckedAt) {
		t.Fatalf("clock did not advance: %s, %s, %s, %s", rows[0].CheckedAt, rows[2].CheckedAt, rows[3].CheckedAt, rows[4].CheckedAt)
	}

	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("checks.0.status", "listed").
		AssertProp("checks.0.return_code", "127.0.0.10").
		AssertProp("checks.0.blocklist.zone", "zen.spamhaus.org").
		AssertPropMissing("checks."+strconv.Itoa(enabledCount(t, client, "ipv4"))).
		AssertProp("listings.0.name", "Spamhaus ZEN").
		AssertProp("listings.0.zone", "zen.spamhaus.org").
		AssertProp("listings.0.return_code", "127.0.0.10").
		AssertProp("listings.0.started_at", rows[0].CheckedAt).
		AssertPropMissing("listings.0.ended_at").
		AssertPropMissing("listings.1")

	client.Travel(time.Minute)
	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	rows, err = model.Query[models.BlocklistCheck]().
		WhereEq("target_type", ip.MorphName()).
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(rows) != 7 || rows[5].Status != dnsbl.Clean || rows[6].Status != dnsbl.Clean {
		t.Fatalf("zen checks after two clears = %d err=%v", len(rows), err)
	}
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("listings.0.return_code", "127.0.0.10").
		AssertProp("listings.0.started_at", rows[0].CheckedAt).
		AssertProp("listings.0.ended_at", rows[5].CheckedAt).
		AssertPropMissing("listings.1")

	clean := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.20", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &clean); err != nil {
		t.Fatal(err)
	}
	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &clean.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(clean.ID)).AssertOK().
		AssertProp("listings", []any{})
}

func TestAnswersFromOneSweepAreOneListing(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "hostkarma.junkemailfilter.com", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	check := func(code string) {
		dns.hosts = map[string][]netip.Addr{host: {netip.MustParseAddr(code)}}
		client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
	}

	check("127.0.0.2")
	client.Travel(time.Second)
	check("127.0.0.4")
	client.Travel(time.Second)
	check("127.0.0.2")

	list, err := model.Query[models.Blocklist]().WhereEq("zone", "hostkarma.junkemailfilter.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	rows, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", domain.MorphName()).
		WhereEq("target_id", domain.ID).
		WhereEq("blocklist_id", list.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Status != dnsbl.Listed || rows[1].Status != dnsbl.Clean || rows[2].Status != dnsbl.Listed {
		t.Fatalf("hostkarma checks = %d", len(rows))
	}

	lists, err := model.Query[models.Blocklist]().WhereEq("kind", "domain").WhereEq("enabled", true).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	at := 0
	for _, item := range lists {
		if item.ID == list.ID {
			break
		}
		at++
	}

	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("monitor.last_status", "listed").
		AssertProp("checks."+strconv.Itoa(at)+".status", "listed").
		AssertProp("checks."+strconv.Itoa(at)+".return_code", "127.0.0.2").
		AssertProp("listings.0.name", "Hostkarma domain").
		AssertProp("listings.0.return_code", "127.0.0.2").
		AssertProp("listings.0.note", "blacklist").
		AssertProp("listings.0.started_at", rows[0].CheckedAt).
		AssertPropMissing("listings.0.ended_at").
		AssertPropMissing("listings.1")

	client.Travel(time.Minute)
	check("127.0.0.4")
	rows, err = model.Query[models.BlocklistCheck]().
		WhereEq("target_type", domain.MorphName()).
		WhereEq("target_id", domain.ID).
		WhereEq("blocklist_id", list.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil || len(rows) != 4 {
		t.Fatalf("hostkarma checks = %d err=%v", len(rows), err)
	}
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
		AssertProp("monitor.last_status", "clean").
		AssertProp("checks."+strconv.Itoa(at)+".status", "clean").
		AssertProp("listings.0.started_at", rows[0].CheckedAt).
		AssertProp("listings.0.ended_at", rows[3].CheckedAt).
		AssertPropMissing("listings.1")
}

func TestDomainPageShowsListingHistory(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "news.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	check := func() {
		client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()
		client.Travel(time.Minute)
	}

	dns.hosts = map[string][]netip.Addr{host: {netip.MustParseAddr("127.0.0.2")}}
	check()
	dns.hosts = map[string][]netip.Addr{host: {netip.MustParseAddr("127.0.0.4")}}
	check()
	dns.hosts = nil
	dns.fail = map[string]error{host: &net.DNSError{Err: "timeout", Name: host, IsTimeout: true}}
	check()
	dns.fail = nil
	check()
	dns.hosts = map[string][]netip.Addr{host: {netip.MustParseAddr("127.0.0.10")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()

	list, err := model.Query[models.Blocklist]().WhereEq("zone", "dbl.spamhaus.org").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	rows, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", domain.MorphName()).
		WhereEq("target_id", domain.ID).
		WhereEq("blocklist_id", list.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 || rows[2].Status != dnsbl.Error || rows[3].Status != dnsbl.Clean || rows[4].Status != dnsbl.Listed {
		t.Fatalf("dbl checks = %d", len(rows))
	}
	if !rows[0].CheckedAt.Before(rows[3].CheckedAt) || !rows[3].CheckedAt.Before(rows[4].CheckedAt) {
		t.Fatal("clock did not advance")
	}

	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("checks.0.status", "listed").
		AssertProp("checks.0.return_code", "127.0.0.10").
		AssertProp("checks.0.blocklist.zone", "dbl.spamhaus.org").
		AssertPropMissing("checks."+strconv.Itoa(enabledCount(t, client, "domain"))).
		AssertProp("listings.0.name", "Spamhaus DBL").
		AssertProp("listings.0.return_code", "127.0.0.10").
		AssertProp("listings.0.started_at", rows[0].CheckedAt).
		AssertPropMissing("listings.0.ended_at").
		AssertPropMissing("listings.1")

	clean := models.MonitoredDomain{TeamID: team.ID, Domain: "clean.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &clean); err != nil {
		t.Fatal(err)
	}
	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &clean.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-domains/"+itoa(clean.ID)).AssertOK().
		AssertProp("listings", []any{})
}

type scriptedDNS struct {
	hosts map[string][]netip.Addr
	fail  map[string]error
}

func (s *scriptedDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	if err, ok := s.fail[host]; ok {
		return nil, err
	}
	if addrs, ok := s.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

type mapDNS struct {
	hosts map[string][]netip.Addr
}

func (m mapDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	if addrs, ok := m.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

type fakeMailbox struct {
	located mailboxes.Located
}

func (f *fakeMailbox) Find(context.Context, mailboxes.Account, mailboxes.Query) (mailboxes.Located, error) {
	return f.located, nil
}

func (f *fakeMailbox) Ping(context.Context, mailboxes.Account) error {
	return nil
}
