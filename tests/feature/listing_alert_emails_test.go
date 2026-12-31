package feature_test

import (
	"context"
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

func listingListedExistingIP(t *testing.T, client *laraveltest.Client, ip models.MonitoredIP) models.Blocklist {
	t.Helper()
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", ip.Kind).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host(ip.Kind, "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	return zen
}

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
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	return ip, zen
}

func markListingEventsDigested(t *testing.T, client *laraveltest.Client, ipID int64) {
	t.Helper()
	now := date.Now(client.Context())
	if _, err := db.Table("listing_events").WhereEq("target_id", ipID).Update(client.Context(), db.Values{
		"notified_at":    now,
		"digest_sent_at": now,
	}); err != nil {
		t.Fatal(err)
	}
}

func markListingAnnouncedWithoutDigest(t *testing.T, client *laraveltest.Client, ip models.MonitoredIP, zen models.Blocklist) {
	t.Helper()
	markListingEventsDigested(t, client, ip.ID)
	now := date.Now(client.Context())
	listed, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventListed).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	announcedID := listed.ID
	if err := model.Create(client.Context(), &models.ListingAlertDelivery{
		TargetType:              ip.MorphName(),
		TargetID:                ip.ID,
		BlocklistID:             zen.ID,
		LastState:               models.ListingAlertStateListed,
		DeliveredAt:             now.Add(-7 * time.Hour),
		AnnouncedListingEventID: &announcedID,
	}); err != nil {
		t.Fatal(err)
	}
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
	markListingEventsDigested(t, client, ip.ID)
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).WhereEq("kind", models.ListingEventDelisted).Update(client.Context(), db.Values{
		"notified_at": now, "digest_sent_at": now,
	}); err != nil {
		t.Fatal(err)
	}
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		if !email.HasTo(user.Email) {
			return false
		}
		if !strings.HasPrefix(email.Subject, "Listed:") {
			t.Logf("subject=%q", email.Subject)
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
		if !strings.Contains(body, "check.spamhaus.org") || !strings.Contains(body, "Delist:") {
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
	markListingEventsDigested(t, client, ip.ID)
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
	reloaded, err := model.Find[models.ListingEvent](client.Context(), backfill.ID)
	if err != nil || reloaded.NotifiedAt == nil || reloaded.DigestSentAt == nil {
		t.Fatal("historical backfill should be marked notified without email")
	}
}

func TestListingAlertFlappingSendsBothLines(t *testing.T) {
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
	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		if !email.HasTo(user.Email) {
			return false
		}
		if m.ListedCount != 1 || m.DelistedCount != 1 {
			return false
		}
		return strings.Contains(email.Subject, "delisted")
	})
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
	markListingEventsDigested(t, client, ip.ID)
	if _, err := db.Table("listing_events").WhereEq("id", delist.ID).Update(client.Context(), db.Values{"notified_at": nil}); err != nil {
		t.Fatal(err)
	}

	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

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
	ip, zen := listingListed(t, client, team, "203.0.113.46")
	markListingAnnouncedWithoutDigest(t, client, ip, zen)
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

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
			strings.Contains(body, "Confirmed delist") &&
			strings.Contains(body, "Confirmed at")
	})
}

func TestListingAlertEmailsRespectTeamSetting(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	if _, err := db.Table("teams").WhereEq("id", team.ID).Update(client.Context(), db.Values{"listing_alert_emails": false}); err != nil {
		t.Fatal(err)
	}
	ip, _ := listingListed(t, client, team, "203.0.113.42")
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	event, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).First(client.Context())
	if err != nil || event.NotifiedAt == nil {
		t.Fatal("alerts off should still mark listing_events notified")
	}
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

	signedIn.Post("/settings", url.Values{
		"listing_alert_emails": {"false"},
		"listing_alert_scope":  {models.ListingAlertScopeAll},
	}).AssertRedirect("/settings")
	teamReloaded, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil || teamReloaded.ListingAlertEmails {
		t.Fatalf("listing_alert_emails = %v, want false", teamReloaded.ListingAlertEmails)
	}

	signedIn.Post("/settings", url.Values{
		"listing_alert_emails": {"true"},
		"listing_alert_scope":  {models.ListingAlertScopeAll},
	}).AssertRedirect("/settings")
	teamReloaded, err = model.Find[models.Team](client.Context(), team.ID)
	if err != nil || !teamReloaded.ListingAlertEmails {
		t.Fatalf("listing_alert_emails = %v, want true", teamReloaded.ListingAlertEmails)
	}
}

func TestListingAlertPrunedDelistNeverEmailsAfterNotify(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "pruned-notified@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.49")
	markListingAnnouncedWithoutDigest(t, client, ip, zen)
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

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
		body := email.HTML + email.Text
		return email.HasTo(user.Email) && strings.Contains(body, "Confirmed delist")
	})

	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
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
	if err := actions.CheckDomain(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			strings.Contains(body, "Marketing site") &&
			strings.Contains(body, "alert-domain.example.test")
	})
}

func TestDefaultListingAlertsOnForExistingTeams(t *testing.T) {
	client := tests.New(t)
	team := client.Create(factories.Team)
	loaded, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil || !loaded.ListingAlertEmails {
		t.Fatalf("default listing_alert_emails = %v, want true", loaded.ListingAlertEmails)
	}
	if loaded.ListingAlertScope != models.ListingAlertScopeAll {
		t.Fatalf("default listing_alert_scope = %q, want all", loaded.ListingAlertScope)
	}
}

func replaceListingAlertScopeSelected(t *testing.T, ctx context.Context, teamID int64, groupIDs, ipIDs, domainIDs []int64) {
	t.Helper()
	for _, table := range []string{
		"listing_alert_scope_groups",
		"listing_alert_scope_monitored_ips",
		"listing_alert_scope_monitored_domains",
	} {
		if _, err := db.Table(table).WhereEq("team_id", teamID).Delete(ctx); err != nil {
			t.Fatal(err)
		}
	}
	setListingAlertScopeSelected(t, ctx, teamID, groupIDs, ipIDs, domainIDs)
}

func confirmMonitorClear(t *testing.T, client *laraveltest.Client, ip models.MonitoredIP) {
	t.Helper()
	dns := &scriptedDNS{hosts: nil}
	services.From(client.Context()).DNS = dns
	client.Travel(61 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
}

func assertNoRecipientDeliveriesForEvents(t *testing.T, ctx context.Context, events []models.ListingEvent) {
	t.Helper()
	for _, event := range events {
		n, err := model.Query[models.ListingAlertRecipientDelivery]().
			WhereEq("listing_event_id", event.ID).
			Count(ctx)
		if err != nil || n != 0 {
			t.Fatalf("event %d recipient delivery rows = %d, want 0", event.ID, n)
		}
	}
}

func setListingAlertScopeSelected(t *testing.T, ctx context.Context, teamID int64, groupIDs, ipIDs, domainIDs []int64) {
	t.Helper()
	if _, err := db.Table("teams").WhereEq("id", teamID).Update(ctx, db.Values{
		"listing_alert_scope": models.ListingAlertScopeSelected,
	}); err != nil {
		t.Fatal(err)
	}
	for _, id := range groupIDs {
		if err := db.Table("listing_alert_scope_groups").Insert(ctx, db.Values{"team_id": teamID, "group_id": id}); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ipIDs {
		if err := db.Table("listing_alert_scope_monitored_ips").Insert(ctx, db.Values{"team_id": teamID, "monitored_ip_id": id}); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range domainIDs {
		if err := db.Table("listing_alert_scope_monitored_domains").Insert(ctx, db.Values{
			"team_id": teamID, "monitored_domain_id": id,
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListingAlertScopeAllModeUnchanged(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "all-mode@example.com")
	listingListed(t, client, team, "203.0.113.60")
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		return email.HasTo(user.Email)
	})
}

func TestListingAlertScopeGroup(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "group-scope@example.com")
	inGroup := monitorIP(t, client, team, "203.0.113.61", "ipv4", "in pool")
	outside := monitorIP(t, client, team, "203.0.113.62", "ipv4", "outside")
	group := models.Group{TeamID: team.ID, Name: "edge"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	if err := model.AttachTo(client.Context(), &group, "ips", inGroup.ID); err != nil {
		t.Fatal(err)
	}
	setListingAlertScopeSelected(t, client.Context(), team.ID, []int64{group.ID}, nil, nil)

	listingListedExistingIP(t, client, inGroup)
	listingListedExistingIP(t, client, outside)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			strings.Contains(body, inGroup.Address) &&
			!strings.Contains(body, outside.Address)
	})

	outEvents, err := model.Query[models.ListingEvent]().WhereEq("target_id", outside.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range outEvents {
		if event.NotifiedAt == nil {
			t.Fatalf("out-of-scope event %d should be marked notified", event.ID)
		}
	}
}

func TestListingAlertScopeSingleMonitor(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "monitor-scope@example.com")
	watched := monitorIP(t, client, team, "203.0.113.63", "ipv4", "watched")
	ignored := monitorIP(t, client, team, "203.0.113.64", "ipv4", "ignored")
	setListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)

	listingListedExistingIP(t, client, watched)
	listingListedExistingIP(t, client, ignored)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			strings.Contains(body, watched.Address) &&
			!strings.Contains(body, ignored.Address)
	})
}

func TestListingAlertScopeEmptySelectionNoEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	setListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	listingListed(t, client, team, "203.0.113.65")
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
}

func TestListingAlertScopeTeamIsolationEmailsAndSettings(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	userA, teamA := member(client, false)
	userA = withEmail(t, client, userA, "scope-a@example.com")
	teamB := client.Create(factories.Team)
	userB := client.Create(factories.User, func(user *models.User) {
		user.CurrentTeamID = &teamB.ID
		user.Email = "scope-b@example.com"
	})
	ipA := monitorIP(t, client, teamA, "203.0.113.66", "ipv4", "")
	ipB := monitorIP(t, client, teamB, "203.0.113.67", "ipv4", "")
	setListingAlertScopeSelected(t, client.Context(), teamA.ID, nil, []int64{ipA.ID}, nil)

	listingListedExistingIP(t, client, ipA)
	listingListedExistingIP(t, client, ipB)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	for _, email := range emails.Emails() {
		body := email.HTML + email.Text
		if email.HasTo(userA.Email) && strings.Contains(body, ipB.Address) {
			t.Fatal("team A digest included team B monitor")
		}
	}

	signedIn := client.ActingAs(&userA)
	signedIn.Post("/settings", url.Values{
		"listing_alert_emails":                  {"true"},
		"listing_alert_scope":                   {models.ListingAlertScopeSelected},
		"listing_alert_scope_monitored_ip_id[]": {itoa(ipB.ID)},
	}).AssertNotFound()
	_ = userB
}

func TestListingAlertScopeSettingsRejectMember(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	user.Role = models.RoleMember
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Post("/settings", url.Values{
		"listing_alert_emails": {"true"},
		"listing_alert_scope":  {models.ListingAlertScopeAll},
	}).AssertForbidden()
}

func TestListingAlertScopeDeletionRemovesPivot(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	signedIn := client.ActingAs(&user)
	ip := monitorIP(t, client, team, "203.0.113.68", "ipv4", "")
	group := models.Group{TeamID: team.ID, Name: "tmp"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("listing_alert_scope_monitored_ips").Insert(client.Context(), db.Values{
		"team_id": team.ID, "monitored_ip_id": ip.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("listing_alert_scope_groups").Insert(client.Context(), db.Values{
		"team_id": team.ID, "group_id": group.ID,
	}); err != nil {
		t.Fatal(err)
	}
	signedIn.Delete("/monitored-ips/" + itoa(ip.ID)).AssertRedirect("/monitored-ips")
	client.AssertDatabaseMissing("listing_alert_scope_monitored_ips", db.Values{"monitored_ip_id": ip.ID})
	signedIn.Delete("/groups/" + itoa(group.ID)).AssertRedirect("/groups")
	client.AssertDatabaseMissing("listing_alert_scope_groups", db.Values{"group_id": group.ID})
}

func TestSettingsListingAlertScopeSave(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := monitorIP(t, client, team, "203.0.113.69", "ipv4", "picked")
	group := models.Group{TeamID: team.ID, Name: "alerts"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	signedIn := client.ActingAs(&user)
	signedIn.Post("/settings", url.Values{
		"listing_alert_emails":                  {"true"},
		"listing_alert_scope":                   {models.ListingAlertScopeSelected},
		"listing_alert_scope_group_id[]":        {itoa(group.ID)},
		"listing_alert_scope_monitored_ip_id[]": {itoa(ip.ID)},
	}).AssertRedirect("/settings")
	client.AssertDatabaseHas("listing_alert_scope_groups", db.Values{"team_id": team.ID, "group_id": group.ID})
	client.AssertDatabaseHas("listing_alert_scope_monitored_ips", db.Values{"team_id": team.ID, "monitored_ip_id": ip.ID})
	reloaded, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil || reloaded.ListingAlertScope != models.ListingAlertScopeSelected {
		t.Fatalf("team scope = %q", reloaded.ListingAlertScope)
	}
}

func TestListingAlertScopeWithCooldownAndSkipsDelivery(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "scope-cooldown@example.com")
	watched := monitorIP(t, client, team, "203.0.113.70", "ipv4", "watched")
	ignored := monitorIP(t, client, team, "203.0.113.71", "ipv4", "ignored")
	setListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)

	zen := listingListedExistingIP(t, client, watched)
	listingListedExistingIP(t, client, ignored)

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	ignoredDelivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ignored.ID).
		WhereEq("blocklist_id", zen.ID).
		Count(client.Context())
	if err != nil || ignoredDelivery != 0 {
		t.Fatalf("out-of-scope delivery rows = %d, want 0", ignoredDelivery)
	}
	ignoredEvents, err := model.Query[models.ListingEvent]().WhereEq("target_id", ignored.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range ignoredEvents {
		recipientDeliveries, err := model.Query[models.ListingAlertRecipientDelivery]().
			WhereEq("listing_event_id", event.ID).
			Count(client.Context())
		if err != nil || recipientDeliveries != 0 {
			t.Fatalf("out-of-scope recipient delivery rows for event %d = %d, want 0", event.ID, recipientDeliveries)
		}
	}
	watchedDelivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", watched.ID).
		WhereEq("blocklist_id", zen.ID).
		Count(client.Context())
	if err != nil || watchedDelivery != 1 {
		t.Fatalf("in-scope delivery rows = %d, want 1", watchedDelivery)
	}

	now := date.Now(client.Context())
	delist := models.ListingEvent{
		TargetType:  watched.MorphName(),
		TargetID:    watched.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventDelisted,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(client.Context(), &delist); err != nil {
		t.Fatal(err)
	}
	ignoredAgain := models.ListingEvent{
		TargetType:  ignored.MorphName(),
		TargetID:    ignored.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(client.Context(), &ignoredAgain); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
	reloadedDelist, err := model.Find[models.ListingEvent](client.Context(), delist.ID)
	if err != nil || reloadedDelist.NotifiedAt != nil {
		t.Fatal("in-scope cooldown should hold events pending without notifying")
	}
	reloadedIgnored, err := model.Find[models.ListingEvent](client.Context(), ignoredAgain.ID)
	if err != nil || reloadedIgnored.NotifiedAt == nil || reloadedIgnored.DigestSentAt == nil {
		t.Fatal("out-of-scope event should be permanently suppressed")
	}

	client.Travel(7 * time.Hour)
	now = date.Now(client.Context())
	firstDelist := models.ListingEvent{
		TargetType:  watched.MorphName(),
		TargetID:    watched.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventDelisted,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	secondDelist := models.ListingEvent{
		TargetType:  watched.MorphName(),
		TargetID:    watched.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventDelisted,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now.Add(time.Minute),
		DetectedAt:  now.Add(2 * time.Minute),
	}
	for _, row := range []models.ListingEvent{firstDelist, secondDelist} {
		if err := model.Create(client.Context(), &row); err != nil {
			t.Fatal(err)
		}
	}
	dns := &scriptedDNS{hosts: nil}
	services.From(client.Context()).DNS = dns
	client.Travel(61 * time.Minute)
	if err := actions.CheckIP(client.Context(), &watched); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &watched); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](2)
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return strings.Contains(body, "delisted 2 times") || strings.Contains(body, "Listing changes")
	})
}

func TestListingAlertScopeOutOfScopeSurvivesStaleClaimReclaim(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	ignored := monitorIP(t, client, team, "203.0.113.82", "ipv4", "ignored")
	setListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{}, nil)
	zen := listingListedExistingIP(t, client, ignored)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ignored.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil || event.DigestSentAt == nil {
		t.Fatal("out-of-scope listing should finish with digest_sent_at")
	}
	now := date.Now(client.Context())
	stale := now.Add(-30 * time.Minute)
	if _, err := db.Table("listing_events").WhereEq("id", event.ID).Update(client.Context(), db.Values{
		"notified_at": stale,
	}); err != nil {
		t.Fatal(err)
	}
	client.Travel(20 * time.Minute)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	reloaded, err := model.Find[models.ListingEvent](client.Context(), event.ID)
	if err != nil || reloaded.NotifiedAt == nil {
		t.Fatal("stale reclaim must not resurrect permanently suppressed rows")
	}
	deliveries, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ignored.ID).
		WhereEq("blocklist_id", zen.ID).
		Count(client.Context())
	if err != nil || deliveries != 0 {
		t.Fatalf("out-of-scope must not create listing_alert_deliveries rows: %d", deliveries)
	}
}

func TestListingAlertScopeChangeToAllDoesNotRetroSend(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "scope-retro@example.com")
	watched := monitorIP(t, client, team, "203.0.113.83", "ipv4", "watched")
	ignored := monitorIP(t, client, team, "203.0.113.84", "ipv4", "ignored")
	setListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)

	listingListedExistingIP(t, client, ignored)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()

	if _, err := db.Table("teams").WhereEq("id", team.ID).Update(client.Context(), db.Values{
		"listing_alert_scope": models.ListingAlertScopeAll,
	}); err != nil {
		t.Fatal(err)
	}

	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
	last := emails.Emails()[len(emails.Emails())-1]
	combined := last.Subject + last.HTML + last.Text
	if strings.Contains(combined, ignored.Address) {
		t.Fatal("digest must not retroactively include rows suppressed while scope was selected")
	}

	ignoredEvents, err := model.Query[models.ListingEvent]().WhereEq("target_id", ignored.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range ignoredEvents {
		if event.DigestSentAt == nil {
			t.Fatalf("event %d should stay finished while scope is all", event.ID)
		}
	}
	ignoredDeliveries, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ignored.ID).
		Count(client.Context())
	if err != nil || ignoredDeliveries != 0 {
		t.Fatalf("suppressed out-of-scope events must never upsert delivery state: %d rows", ignoredDeliveries)
	}
}

func TestListingAlertScopeHeldCooldownOutOfScopeNeverSentLater(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "held-outscope@example.com")
	watched := monitorIP(t, client, team, "203.0.113.85", "ipv4", "watched")
	ignored := monitorIP(t, client, team, "203.0.113.86", "ipv4", "ignored")
	setListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	zen := listingListedExistingIP(t, client, watched)

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	now := date.Now(client.Context())
	if err := model.Create(client.Context(), &models.ListingEvent{
		TargetType: ignored.MorphName(), TargetID: ignored.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.ListingEvent{
		TargetType: watched.MorphName(), TargetID: watched.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now.Add(time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	out, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ignored.ID).
		WhereNull("notified_at").
		Count(client.Context())
	if err != nil || out != 0 {
		t.Fatal("out-of-scope events during cooldown must not stay pending")
	}

	client.Travel(7 * time.Hour)
	now = date.Now(client.Context())
	if err := model.Create(client.Context(), &models.ListingEvent{
		TargetType: watched.MorphName(), TargetID: watched.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventDelisted, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: nil}
	services.From(client.Context()).DNS = dns
	client.Travel(61 * time.Minute)
	if err := actions.CheckIP(client.Context(), &watched); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &watched); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if len(emails.Emails()) < 2 {
		t.Fatalf("expected second digest after cooldown, got %d", len(emails.Emails()))
	}
	for _, email := range emails.Emails() {
		body := email.HTML + email.Text
		if strings.Contains(body, ignored.Address) {
			t.Fatal("out-of-scope monitor must never appear in digest after cooldown")
		}
	}
}

func TestListingAlertScopeOutOfScopeDelistReconcileThenRelistEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "oos-delist-scan@example.com")
	watched := monitorIP(t, client, team, "203.0.113.90", "ipv4", "watched")
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	zen := listingListedExistingIP(t, client, watched)

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", watched.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil || delivery.LastState != models.ListingAlertStateListed {
		t.Fatalf("delivery after first digest: %+v err=%v", delivery, err)
	}

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	confirmMonitorClear(t, client, watched)
	oosEvents, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", watched.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereNull("notified_at").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](2)
	for _, event := range oosEvents {
		if event.Kind == models.ListingEventListed {
			assertNoRecipientDeliveriesForEvents(t, client.Context(), []models.ListingEvent{event})
		}
	}
	lastDelist := emails.Emails()[len(emails.Emails())-1]
	body := lastDelist.Subject + lastDelist.HTML + lastDelist.Text
	if !strings.Contains(strings.ToLower(body), "clear") && !strings.Contains(strings.ToLower(body), "delist") {
		t.Fatalf("announced listing must get closing delist while OOS: %q", body)
	}
	delivery, err = model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", watched.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil || delivery.LastState != models.ListingAlertStateClear {
		t.Fatalf("delivery after OOS closing delist: %+v err=%v", delivery, err)
	}

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	client.Travel(7 * time.Hour)
	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](3)
	last := emails.Emails()[len(emails.Emails())-1]
	if !strings.Contains(last.Subject+last.HTML+last.Text, watched.Address) {
		t.Fatal("relists after scope restore must be emailed")
	}
}

func TestListingAlertScopeRemovedWhileListedDelistOOSThenRelistEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "oos-listed-delist@example.com")
	watched := monitorIP(t, client, team, "203.0.113.91", "ipv4", "watched")
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	_ = listingListedExistingIP(t, client, watched)

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	confirmMonitorClear(t, client, watched)
	oosEvents, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", watched.ID).
		WhereNull("notified_at").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](2)
	for _, event := range oosEvents {
		if event.Kind == models.ListingEventListed {
			assertNoRecipientDeliveriesForEvents(t, client.Context(), []models.ListingEvent{event})
		}
	}

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	client.Travel(7 * time.Hour)
	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](3)
}

func TestListingAlertScopeSuppressesDelistWithoutPriorDelivery(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "never-announced@example.com")
	watched := monitorIP(t, client, team, "203.0.113.92", "ipv4", "watched")
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	zen := listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	confirmMonitorClear(t, client, watched)
	oosEvents, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", watched.ID).
		WhereNull("notified_at").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	assertNoRecipientDeliveriesForEvents(t, client.Context(), oosEvents)
	n, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", watched.ID).
		WhereEq("blocklist_id", zen.ID).
		Count(client.Context())
	if err != nil || n != 0 {
		t.Fatalf("delivery rows without announcement = %d, want 0", n)
	}
}

func TestListingAlertScopeInScopeDelistNoNowClearWithoutPriorDelivery(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "no-now-clear@example.com")
	watched := monitorIP(t, client, team, "203.0.113.93", "ipv4", "watched")
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	_ = listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	for _, msg := range emails.Emails() {
		if strings.Contains(msg.Subject, "Now clear") {
			t.Fatal("must not send Now clear without a prior announced listing")
		}
	}
}

func countNowClearDigests(t *testing.T, emails *mailtest.Fake) int {
	t.Helper()
	n := 0
	for _, msg := range emails.Emails() {
		if strings.Contains(msg.Subject, "Now clear") {
			n++
		}
	}
	return n
}

func TestListingAlertScopeReAddAfterOOSSilentListingNoSecondNowClear(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "n1-readd@example.com")
	watched := monitorIP(t, client, team, "203.0.113.95", "ipv4", "watched")
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	_ = listingListedExistingIP(t, client, watched)

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	client.Travel(7 * time.Hour)
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if countNowClearDigests(t, emails) != 1 {
		t.Fatalf("want one Now clear after announced listing, got %d", countNowClearDigests(t, emails))
	}

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	client.Travel(7 * time.Hour)
	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if countNowClearDigests(t, emails) != 1 {
		t.Fatal("out-of-scope relist must not send email")
	}

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if countNowClearDigests(t, emails) != 1 {
		t.Fatalf("must not send a second Now clear after silent OOS cycle; count=%d", countNowClearDigests(t, emails))
	}
}

func TestListingAlertScopeWidenToAllSilentOOSEpisodeNoDelistEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "widen-all@example.com")
	watched := monitorIP(t, client, team, "203.0.113.96", "ipv4", "watched")
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	_ = listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	client.Travel(7 * time.Hour)
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	client.Travel(7 * time.Hour)
	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	beforeWiden := len(emails.Emails())

	if _, err := db.Table("teams").WhereEq("id", team.ID).Update(client.Context(), db.Values{
		"listing_alert_scope": models.ListingAlertScopeAll,
	}); err != nil {
		t.Fatal(err)
	}
	client.Travel(7 * time.Hour)
	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if len(emails.Emails()) <= beforeWiden {
		t.Fatal("new in-scope listing after widening must email")
	}
}

func TestListingAlertScopeAddToGroupSilentOOSEpisodeNoDelistEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "add-group@example.com")
	watched := monitorIP(t, client, team, "203.0.113.97", "ipv4", "watched")
	group := models.Group{TeamID: team.ID, Name: "alerts"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("group_monitored_ip").Insert(client.Context(), db.Values{
		"group_id": group.ID, "monitored_ip_id": watched.ID,
	}); err != nil {
		t.Fatal(err)
	}
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, []int64{group.ID}, nil, nil)
	_ = listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	client.Travel(7 * time.Hour)
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	client.Travel(7 * time.Hour)
	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	confirmMonitorClear(t, client, watched)
	nowClearBefore := countNowClearDigests(t, emails)

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, []int64{group.ID}, nil, nil)
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if countNowClearDigests(t, emails) != nowClearBefore {
		t.Fatal("silent OOS episode delist must not email when monitor is re-added to a group")
	}
}

func TestListingAlertScopeEmptySelectedToAllSilentOOSEpisodeNoDelistEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "empty-all@example.com")
	watched := monitorIP(t, client, team, "203.0.113.98", "ipv4", "watched")
	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	_ = listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	client.Travel(7 * time.Hour)
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	replaceListingAlertScopeSelected(t, client.Context(), team.ID, nil, nil, nil)
	client.Travel(7 * time.Hour)
	listingListedExistingIP(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	nowClearBefore := countNowClearDigests(t, emails)

	if _, err := db.Table("teams").WhereEq("id", team.ID).Update(client.Context(), db.Values{
		"listing_alert_scope": models.ListingAlertScopeAll,
	}); err != nil {
		t.Fatal(err)
	}
	confirmMonitorClear(t, client, watched)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	if countNowClearDigests(t, emails) != nowClearBefore {
		t.Fatal("silent OOS episode must not send Now clear after empty-selected to all")
	}
}
