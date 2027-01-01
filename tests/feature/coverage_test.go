package feature_test

import (
	"context"
	"encoding/base64"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/dnsbl"
	"app/jobs"
	"app/mailboxes"
	"app/models"
	"app/services"
	"app/tests"
)

func TestLoginLogoutAndTheRateLimit(t *testing.T) {
	client := tests.New(t)
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
	client.Post("/register", url.Values{
		"first_name":            {"Ada"},
		"last_name":             {"Lovelace"},
		"email":                 {"not-an-email"},
		"password":              {"short"},
		"password_confirmation": {"different"},
	}).AssertInvalid("email", "password", "company_name")

	client.Post("/register", url.Values{
		"first_name":            {"Ada"},
		"last_name":             {"Lovelace"},
		"company_name":          {"  Analytical   Engines  "},
		"email":                 {"ada@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/email/verify")

	registered, err := model.Query[models.User]().WhereEq("email", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if registered.FirstName == nil || *registered.FirstName != "Ada" || registered.LastName == nil || *registered.LastName != "Lovelace" {
		t.Fatal("expected the signup name")
	}
	client.AssertDatabaseHas("teams", db.Values{"id": *registered.CurrentTeamID, "name": "Analytical Engines"})
	if registered.HasVerifiedEmail() {
		t.Fatal("expected a new account to start unverified")
	}
	client.Get("/dashboard").AssertRedirect("/email/verify")

	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {"ada@example.com"},
		"password": {"password"},
		"remember": {"1"},
	}).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertRedirect("/email/verify")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {"ada@example.com"}}).AssertInvalid("password")
	for range 5 {
		client.Post("/login", url.Values{
			"email":    {"ada@example.com"},
			"password": {"wrong-password"},
		}).AssertInvalid("email")
	}
	client.Post("/login", url.Values{
		"email":    {"ada@example.com"},
		"password": {"password"},
		"remember": {"1"},
	}).AssertInvalid("email")
}

func TestAUserWithoutATeamIsRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	alone := client.ActingAs(&user)
	alone.Get("/dashboard").AssertRedirect("/team")
	alone.Get("/team").AssertOK().AssertInertia("Team/Show")
	alone.Get("/user/teams").AssertOK().AssertInertia("User/Teams")
	alone.Get("/team/members").AssertRedirect("/team")
	alone.Get("/monitored-ips").AssertForbidden()
	alone.Get("/monitored-domains").AssertForbidden()
	alone.Get("/seed-list").AssertForbidden()
	alone.Get("/seed-tests").AssertForbidden()
	alone.Post("/monitored-ips", url.Values{"address": {"203.0.113.10"}}).AssertForbidden()
	alone.Post("/monitored-domains", url.Values{"domain": {"example.com"}}).AssertForbidden()
	alone.Post("/monitored-ips/1/checks", nil).AssertForbidden()
	alone.Post("/monitored-domains/1/checks", nil).AssertForbidden()
}

func TestMonitorsCanBeAddedCheckedAndRemoved(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	other, _ := member(client, false)
	services.From(client.Context()).DNS = mapDNS{}
	signedIn := client.ActingAs(&user)

	signedIn.Post("/monitored-domains", url.Values{"domain": {"not a domain"}}).AssertInvalid("domain")
	signedIn.Post("/monitored-ips", url.Values{"label": {"Edge"}, "address": {"198.51.100.10"}}).AssertRedirect("/monitored-ips")
	signedIn.Post("/monitored-ips", url.Values{"label": {"Again"}, "address": {"198.51.100.10"}}).AssertInvalid("address")

	ip, err := model.Query[models.MonitoredIP]().WhereEq("team_id", team.ID).First(client.Context())
	if err != nil || ip.Kind != "ipv4" {
		t.Fatalf("kind = %s err=%v", ip.Kind, err)
	}
	signedIn.Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).AssertRedirect("/monitored-ips/" + itoa(ip.ID))
	signedIn.Get("/dashboard").AssertOK().AssertSee("198.51.100.10")

	signedIn.Post("/monitored-domains", url.Values{"label": {"Site"}, "domain": {"example.com"}}).AssertRedirect("/monitored-domains")
	domain, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", team.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/monitored-domains/"+itoa(domain.ID)+"/checks", nil).AssertRedirect("/monitored-domains/" + itoa(domain.ID))
	signedIn.Get("/dashboard").AssertOK().AssertSee("example.com")
	client.ActingAs(&other).Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).AssertNotFound()
	client.ActingAs(&other).Delete("/monitored-domains/" + itoa(domain.ID)).AssertNotFound()

	checked, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || checked.LastStatus != "clean" {
		t.Fatalf("status = %s err=%v", checked.LastStatus, err)
	}
	signedIn.Delete("/monitored-ips/" + itoa(ip.ID)).AssertRedirect("/monitored-ips")
	signedIn.Get("/dashboard").AssertOK().AssertSee("example.com")
	signedIn.Delete("/monitored-domains/" + itoa(domain.ID)).AssertRedirect("/monitored-domains")
	if n, err := model.Query[models.MonitoredIP]().Count(client.Context()); err != nil || n != 0 {
		t.Fatalf("ips left = %d err=%v", n, err)
	}
}

func TestTheSweepChecksEveryMonitor(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{}).AssertSucceeded()

	updated, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || updated.LastStatus != "listed" {
		t.Fatalf("ip status = %s err=%v", updated.LastStatus, err)
	}
	listed, err := model.Query[models.BlocklistCheck]().WhereEq("status", "listed").First(client.Context())
	if err != nil || listed.ReturnCode == nil || *listed.ReturnCode != "127.0.0.2" {
		t.Fatalf("return code = %v err=%v", listed.ReturnCode, err)
	}
	missing := int64(99999)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &missing}).AssertFailed()
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &missing}).AssertFailed()
}

func TestSeedInboxesCanBeAddedTestedAndRemoved(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	memberUser, _ := member(client, false)
	signedIn := client.ActingAs(&admin)

	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&memberUser).Post("/admin/seed-inboxes", url.Values{
		"provider":   {"gmail"},
		"address":    {"seed@gmail.com"},
		"encryption": {"tls"},
		"username":   {"seed@gmail.com"},
		"password":   {"secret"},
	}).AssertForbidden()

	signedIn.Post("/admin/seed-inboxes", url.Values{
		"provider":   {"imap"},
		"address":    {"seed@example.com"},
		"encryption": {"tls"},
		"username":   {"seed@example.com"},
		"password":   {"secret"},
	}).AssertInvalid("host")
	signedIn.Post("/admin/seed-inboxes", url.Values{
		"provider":   {"gmail"},
		"address":    {"seed@gmail.com"},
		"port":       {"0"},
		"encryption": {"tls"},
		"username":   {"seed@gmail.com"},
		"password":   {"secret"},
	}).AssertRedirect("/admin/seed-inboxes")
	signedIn.Post("/admin/seed-inboxes", url.Values{
		"provider":   {"outlook"},
		"address":    {"seed@outlook.com"},
		"encryption": {"tls"},
		"username":   {"seed@outlook.com"},
		"password":   {"secret"},
	}).AssertRedirect("/admin/seed-inboxes")

	inbox, err := model.Query[models.SeedInbox]().WhereEq("address", "seed@gmail.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if inbox.Host != "imap.gmail.com" || inbox.Port != 993 || inbox.Password.Value != "secret" {
		t.Fatalf("inbox stored as host=%s port=%d", inbox.Host, inbox.Port)
	}
	signedIn.Get("/seed-list").AssertOK().AssertSee("seed@gmail.com").AssertSee("trigger@seed.test")

	services.From(client.Context()).Mailboxes = okMailbox{}
	signedIn.Post("/admin/seed-inboxes/"+itoa(inbox.ID)+"/tests", nil).AssertRedirect("/admin/seed-inboxes")
	services.From(client.Context()).Mailboxes = errMailbox{err: errors.New("login failed")}
	signedIn.Post("/admin/seed-inboxes/"+itoa(inbox.ID)+"/tests", nil).AssertInvalid("connection")
	client.ActingAs(&memberUser).Post("/admin/seed-inboxes/"+itoa(inbox.ID)+"/tests", nil).AssertForbidden()

	signedIn.Delete("/admin/seed-inboxes/" + itoa(inbox.ID)).AssertRedirect("/admin/seed-inboxes")
	if n, err := model.Query[models.SeedInbox]().WhereEq("active", true).Count(client.Context()); err != nil || n != 1 {
		t.Fatalf("active inboxes left = %d err=%v", n, err)
	}
	signedIn.Get("/seed-list").AssertOK().AssertDontSee("seed@gmail.com")
}

func TestWebhookEdgesAndAFailedPoll(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to": []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
	}).AssertInvalid("message_id")

	body := strings.Repeat("é", 2001)
	webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to":         []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
		"message_id": "<nobody-home@example.com>",
		"text_body":  body,
	}).AssertNoContent()
	opened, err := model.Query[models.SeedTest]().WhereEq("message_id", "<nobody-home@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if opened.Status != "complete" || opened.TextPreview == nil || utf8.RuneCountInString(*opened.TextPreview) != 2000 {
		t.Fatalf("status=%s preview=%v", opened.Status, opened.TextPreview)
	}

	inactive := newInbox()
	inactive.Active = false
	inactive.Address = "off@gmail.com"
	if err := model.Create(client.Context(), &inactive); err != nil {
		t.Fatal(err)
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to":         []map[string]string{{"Name": "", "Address": "  "}, {"Name": "", "Address": "trigger@seed.test"}},
		"message_id": "<still-nobody@example.com>",
	}).AssertNoContent()

	inbox := newInbox()
	if err := model.Create(client.Context(), &inbox); err != nil {
		t.Fatal(err)
	}
	testRow := models.SeedTest{
		TeamID:                team.ID,
		SeedAddressID:         address.ID,
		MessageID:             "<err@example.com>",
		ReceivedAt:            time.Now(),
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{}),
		Status:                "open",
	}
	if err := model.Create(client.Context(), &testRow); err != nil {
		t.Fatal(err)
	}
	pending := models.SeedPlacement{
		SeedTestID:  testRow.ID,
		SeedInboxID: inbox.ID,
		Status:      "pending",
		Metadata:    db.NewJSON(models.PlacementMetadata{}),
		Headers:     db.NewJSON(map[string][]string{}),
	}
	if err := model.Create(client.Context(), &pending); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).Mailboxes = errMailbox{err: errors.New("mailbox offline")}
	client.Attempt(jobs.PollSeedPlacement{Placement: pending}).AssertReleasedAfter(time.Minute)
	client.Travel(31 * time.Minute)
	client.Attempt(jobs.PollSeedPlacement{Placement: pending}).AssertSucceeded()
	failed, err := model.Find[models.SeedPlacement](client.Context(), pending.ID)
	if err != nil || failed.Status != "error" {
		t.Fatalf("status = %s err=%v", failed.Status, err)
	}

	done := pending
	done.ID = 0
	done.Status = "inbox"
	done.SeedTestID = opened.ID
	if err := model.Create(client.Context(), &done); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.PollSeedPlacement{Placement: done}).AssertSucceeded()

	cfg := services.From(client.Context())
	cfg.WebhookUser = ""
	webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to":         []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
		"message_id": "<closed@example.com>",
	}).AssertUnauthorized()
	cfg.WebhookUser = "inbound"
	client.WithHeader("Authorization", "Basic "+basic("inbounx:secret")).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to":         []map[string]string{{"Name": "", "Address": "trigger@seed.test"}},
		"message_id": "<closed@example.com>",
	}).AssertUnauthorized()

	second := newInbox()
	second.Address = "other@gmail.com"
	second.Username = "other@gmail.com"
	if err := model.Create(client.Context(), &second); err != nil {
		t.Fatal(err)
	}
	fresh := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<two@example.com>",
		ReceivedAt: time.Now(), Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{}), Status: "open",
	}
	if err := model.Create(client.Context(), &fresh); err != nil {
		t.Fatal(err)
	}
	left := models.SeedPlacement{SeedTestID: fresh.ID, SeedInboxID: inbox.ID, Status: "pending", Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{})}
	right := models.SeedPlacement{SeedTestID: fresh.ID, SeedInboxID: second.ID, Status: "pending", Metadata: db.NewJSON(models.PlacementMetadata{}), Headers: db.NewJSON(map[string][]string{})}
	if err := model.Create(client.Context(), &left); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &right); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).Mailboxes = foundMailbox{}
	client.Attempt(jobs.PollSeedPlacement{Placement: left}).AssertSucceeded()
	if row, err := model.Find[models.SeedTest](client.Context(), fresh.ID); err != nil || row.Status != "open" {
		t.Fatalf("test status = %s err=%v", row.Status, err)
	}

	client.ActingAs(&user).Get("/seed-tests/" + itoa(opened.ID)).AssertOK()
	client.Command("inspire").AssertSuccessful()
	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("CheckBlocklists")
	client.Seed("database")
	client.Seed("database")
	client.Seed("blocklists")
}

func TestASweepFailsWhenABlocklistDisappears(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = deletingDNS{}
	client.Attempt(jobs.CheckBlocklists{}).AssertSucceeded()
}

type deletingDNS struct{}

func (deletingDNS) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	lists, err := model.Query[models.Blocklist]().Get(ctx)
	if err != nil {
		return nil, err
	}
	for i := range lists {
		if err := model.Delete(ctx, &lists[i]); err != nil {
			return nil, err
		}
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func TestADuplicateSignupAndAMissingMailboxFailThePoll(t *testing.T) {
	client := tests.New(t)
	form := actions.Registration{FirstName: "Ada", LastName: "Lovelace", CompanyName: "Analytical Engines", Email: "ada@example.com", Password: "password"}
	user, err := actions.Register(client.Context(), form)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.Register(client.Context(), form); err == nil {
		t.Fatal("a second signup with the same email should fail")
	}

	if err := (jobs.PollSeedPlacement{Placement: models.SeedPlacement{Status: "pending", SeedTestID: 99999}}).Handle(client.Context()); err == nil {
		t.Fatal("polling a missing seed test should fail")
	}

	address, err := model.Query[models.SeedAddress]().WhereEq("team_id", *user.CurrentTeamID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	opened := models.SeedTest{
		TeamID: *user.CurrentTeamID, SeedAddressID: address.ID, MessageID: "<missing-inbox@example.com>",
		ReceivedAt: time.Now(), Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{}), Status: "open",
	}
	if err := model.Create(client.Context(), &opened); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.PollPlacement(client.Context(), &models.SeedPlacement{
		Status: "pending", SeedTestID: opened.ID, SeedInboxID: 99999,
	}); err == nil {
		t.Fatal("polling a missing inbox should fail")
	}
}

func basic(pair string) string {
	return base64.StdEncoding.EncodeToString([]byte(pair))
}

type okMailbox struct{}

func (okMailbox) Find(context.Context, mailboxes.Account, mailboxes.Query) (mailboxes.Located, error) {
	return mailboxes.Located{}, nil
}

func (okMailbox) Ping(context.Context, mailboxes.Account) error { return nil }

type foundMailbox struct{}

func (foundMailbox) Find(context.Context, mailboxes.Account, mailboxes.Query) (mailboxes.Located, error) {
	return mailboxes.Located{Found: true, Folder: "INBOX", Hint: "inbox", Headers: map[string][]string{}}, nil
}

func (foundMailbox) Ping(context.Context, mailboxes.Account) error { return nil }

type errMailbox struct{ err error }

func (e errMailbox) Find(context.Context, mailboxes.Account, mailboxes.Query) (mailboxes.Located, error) {
	return mailboxes.Located{}, e.err
}

func (e errMailbox) Ping(context.Context, mailboxes.Account) error { return e.err }
