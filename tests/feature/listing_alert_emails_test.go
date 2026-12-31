package feature_test

import (
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/dnsbl"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func listingListed(t *testing.T, client *laraveltest.Client, team models.Team, address string) (models.MonitoredIP, models.Blocklist) {
	t.Helper()
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: address, LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	return ip, zen
}

func withEmail(t *testing.T, client *laraveltest.Client, user models.User, email string) models.User {
	t.Helper()
	if err := model.Update(client.Context(), &user, db.Values{"email": email}); err != nil {
		t.Fatal(err)
	}
	user.Email = email
	return user
}

func TestListingAlertEmailDigest(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "digest@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.41")
	now := date.Now(client.Context())
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{"notified_at": now}); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).WhereEq("kind", models.ListingEventDelisted).Update(client.Context(), db.Values{"notified_at": now}); err != nil {
		t.Fatal(err)
	}
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		if !email.HasTo(user.Email) {
			return false
		}
		body := email.HTML + email.Text
		if !strings.Contains(body, "First seen listed") {
			return false
		}
		if !strings.Contains(body, ip.Address) || !strings.Contains(body, zen.Name) {
			return false
		}
		if !strings.Contains(body, "127.0.0.2") {
			return false
		}
		if !strings.Contains(body, "check.spamhaus.org") || !strings.Contains(body, "Request removal") {
			return false
		}
		return true
	})

	events, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if event.NotifiedAt == nil {
			t.Fatalf("event %d was not marked notified", event.ID)
		}
	}

	if len(emails.Emails()) != 1 {
		t.Fatalf("sent %d emails, want 1", len(emails.Emails()))
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if len(emails.Emails()) != 1 {
		t.Fatalf("idempotent notify sent another email, now %d", len(emails.Emails()))
	}
}

func TestListingAlertAlreadyListedWhenMonitoringStarted(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "started-listed@example.com")
	_, _ = listingListed(t, client, team, "203.0.113.43")

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		return email.HasTo(user.Email) && strings.Contains(email.HTML+email.Text, "Already listed when monitoring started")
	})
}

func TestListingAlertSkipsHistoricalBackfill(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	ip, zen := listingListed(t, client, team, "203.0.113.44")
	now := date.Now(client.Context())
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{"notified_at": now}); err != nil {
		t.Fatal(err)
	}
	backfill := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceBackfill,
		OccurredAt:  now.Add(-72 * time.Hour),
		DetectedAt:  now,
	}
	if err := model.Create(client.Context(), &backfill); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("listing_events").WhereEq("id", backfill.ID).Update(client.Context(), db.Values{"notified_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
}

func TestListingAlertFlappingWashesPair(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "flap@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.45")
	now := date.Now(client.Context())
	delist := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventDelisted,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(client.Context(), &delist); err != nil {
		t.Fatal(err)
	}
	events, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if event.NotifiedAt != nil {
			if _, err := db.Table("listing_events").WhereEq("id", event.ID).Update(client.Context(), db.Values{"notified_at": nil}); err != nil {
				t.Fatal(err)
			}
		}
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	for _, event := range events {
		reloaded, err := model.Find[models.ListingEvent](client.Context(), event.ID)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil || reloaded.NotifiedAt == nil {
			t.Fatalf("event %d should be marked notified after flap wash", event.ID)
		}
	}
	_ = user
}

func TestListingAlertNotifyAfterPrunedDelist(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "pruned-delist@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.47")
	now := date.Now(client.Context())
	delist := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventDelisted,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(client.Context(), &delist); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{"notified_at": now}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("listing_events").WhereEq("id", delist.ID).Update(client.Context(), db.Values{"notified_at": nil}); err != nil {
		t.Fatal(err)
	}

	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if _, err := model.Query[models.ListingEvent]().WhereEq("id", delist.ID).First(client.Context()); !db.IsNotFound(err) {
		t.Fatalf("stale delist should be pruned, err=%v", err)
	}
	emails.AssertNothingSent()
}

func TestListingAlertDelistWording(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "delist@example.com")
	ip, _ := listingListed(t, client, team, "203.0.113.46")
	now := date.Now(client.Context())
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{"notified_at": now}); err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(31 * time.Minute)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	delistEvent, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventDelisted).
		WhereNull("notified_at").
		First(client.Context())
	if err != nil {
		t.Fatalf("unnotified delist: %v", err)
	}
	if delistEvent.Source != models.ListingEventSourceLive {
		t.Fatalf("delist source = %q, want live", delistEvent.Source)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if len(emails.Emails()) != 1 {
		t.Fatalf("sent %d emails, want 1", len(emails.Emails()))
	}
	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			strings.Contains(body, "First seen clear") &&
			strings.Contains(body, "Confirmed")
	})
}

func TestListingAlertEmailsRespectTeamSetting(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	if _, err := db.Table("teams").WhereEq("id", team.ID).Update(client.Context(), db.Values{"listing_alert_emails": false}); err != nil {
		t.Fatal(err)
	}
	listingListed(t, client, team, "203.0.113.42")
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
}

func TestListingAlertEmailsTeamIsolation(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	userA, teamA := member(client, false)
	userA = withEmail(t, client, userA, "team-a@example.com")
	teamB := client.Create(factories.Team)
	_ = client.Create(factories.User, func(user *models.User) {
		user.CurrentTeamID = &teamB.ID
		user.Email = "team-b@example.com"
	})

	listingListed(t, client, teamA, "203.0.113.51")
	listingListed(t, client, teamB, "203.0.113.52")

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	for _, email := range emails.Emails() {
		recipients := email.HTML + email.Text
		if email.HasTo(userA.Email) && strings.Contains(recipients, "203.0.113.52") {
			t.Fatal("team A recipient saw team B monitor")
		}
		if email.HasTo("team-b@example.com") && strings.Contains(recipients, "203.0.113.51") {
			t.Fatal("team B recipient saw team A monitor")
		}
	}
}

func TestSettingsToggleListingAlerts(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	signedIn := client.ActingAs(&user)
	signedIn.Get("/settings").AssertOK().AssertInertia("Settings/Show").
		AssertProp("listing_alert_emails", true).
		AssertProp("can_manage", true)

	signedIn.Post("/settings", url.Values{"listing_alert_emails": {"false"}}).AssertRedirect("/settings")
	teamReloaded, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil || teamReloaded.ListingAlertEmails {
		t.Fatalf("listing_alert_emails = %v, want false", teamReloaded.ListingAlertEmails)
	}

	signedIn.Post("/settings", url.Values{"listing_alert_emails": {"true"}}).AssertRedirect("/settings")
	teamReloaded, err = model.Find[models.Team](client.Context(), team.ID)
	if err != nil || !teamReloaded.ListingAlertEmails {
		t.Fatalf("listing_alert_emails = %v, want true", teamReloaded.ListingAlertEmails)
	}
}

func TestListingAlertEmailsMissedSyncBackfill(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "missed-sync@example.com")
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.48", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns

	actions.SetListingEventSyncFailOnce()
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventListed).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Source != models.ListingEventSourceBackfill {
		t.Fatalf("source = %q, want backfill after failed sync", event.Source)
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		return email.HasTo(user.Email) && strings.Contains(email.HTML+email.Text, "First seen listed")
	})
}

func TestListingAlertPrunedDelistNeverEmailsAfterNotify(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "pruned-notified@example.com")
	ip, _ := listingListed(t, client, team, "203.0.113.49")
	now := date.Now(client.Context())
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{"notified_at": now}); err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(31 * time.Minute)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	delist, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventDelisted).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if len(emails.Emails()) != 1 {
		t.Fatalf("expected delist digest, got %d emails", len(emails.Emails()))
	}
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		return email.HasTo(user.Email) && strings.Contains(email.HTML+email.Text, "First seen clear")
	})

	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	if _, err := model.Find[models.ListingEvent](client.Context(), delist.ID); !db.IsNotFound(err) {
		t.Fatalf("delist row should be pruned on relist, err=%v", err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if len(emails.Emails()) != 1 {
		t.Fatalf("pruned delist must not send retraction email, got %d", len(emails.Emails()))
	}
}

func TestListingAlertDomainDigest(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "domain-list@example.com")
	client.Seed("blocklists")
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "alert-domain.example.test", LastStatus: "unknown", Label: "Marketing site"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	_, err := model.Query[models.Blocklist]().WhereEq("zone", "dbl.spamhaus.org").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &scriptedDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			strings.Contains(body, "Marketing site") &&
			strings.Contains(body, "alert-domain.example.test")
	})
}

func TestListingAlertBulkBackfillNotEmailed(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	ip, zen := listingListed(t, client, team, "203.0.113.51")
	now := date.Now(client.Context())
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{"notified_at": now}); err != nil {
		t.Fatal(err)
	}
	for _, offset := range []time.Duration{0, time.Hour} {
		row := models.ListingEvent{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        models.ListingEventListed,
			Source:      models.ListingEventSourceBackfill,
			OccurredAt:  now.Add(-offset - 10*time.Minute),
			DetectedAt:  now,
		}
		if err := model.Create(client.Context(), &row); err != nil {
			t.Fatal(err)
		}
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
}

func TestListingAlertCooldownSuppressesSameKind(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	ip, zen := listingListed(t, client, team, "203.0.113.52")
	now := date.Now(client.Context())
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	sent := len(emails.Emails())

	repeat := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now.Add(time.Minute),
		DetectedAt:  now.Add(2 * time.Minute),
	}
	if err := model.Create(client.Context(), &repeat); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if len(emails.Emails()) != sent {
		t.Fatalf("cooldown sent another email, had %d now %d", sent, len(emails.Emails()))
	}
	reloaded, err := model.Find[models.ListingEvent](client.Context(), repeat.ID)
	if err != nil || reloaded.NotifiedAt == nil {
		t.Fatal("cooldown suppression should still mark notified_at")
	}
}

func TestDefaultListingAlertsOnForExistingTeams(t *testing.T) {
	client := tests.New(t)
	team := client.Create(factories.Team)
	loaded, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil || !loaded.ListingAlertEmails {
		t.Fatalf("default listing_alert_emails = %v, want true", loaded.ListingAlertEmails)
	}
}
