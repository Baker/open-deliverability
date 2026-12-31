package feature_test

import (
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/dnsbl"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestListingAlertTwoFailedSyncsThenRecovered(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.61", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}

	for range 2 {
		t.Setenv("OD_LISTING_SYNC_FAIL", "1")
		services.From(client.Context()).DNS = dns
		if err := actions.CheckIP(client.Context(), &ip); err != nil {
			t.Fatal(err)
		}
		t.Setenv("OD_LISTING_SYNC_FAIL", "")
		client.Travel(time.Minute)
	}

	ctx := client.Context()
	services.From(ctx).DNS = dns
	if err := actions.CheckIP(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventListed).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Source != models.ListingEventSourceRecovered {
		t.Fatalf("source = %q, want recovered", event.Source)
	}
}

func TestListingAlertFirstSyncReplaySilent(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	ip, zen := listingListed(t, client, team, "203.0.113.62")
	now := date.Now(client.Context())
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{
		"notified_at": now, "digest_sent_at": now,
	}); err != nil {
		t.Fatal(err)
	}
	backfill := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceBackfill,
		OccurredAt:  date.Now(client.Context()).Add(-48 * time.Hour),
		DetectedAt:  date.Now(client.Context()),
	}
	if err := model.Create(client.Context(), &backfill); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
}

func TestListingAlertConcurrentNotifySendsOnce(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "concurrent@example.com")
	_, _ = listingListed(t, client, team, "203.0.113.63")

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
		}()
	}
	wg.Wait()

	if len(emails.Emails()) != 1 {
		t.Fatalf("sent %d emails, want 1", len(emails.Emails()))
	}
	_ = user
}

func TestListingAlertInitialThenConfirmedDelist(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "initial-delist@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.64")
	if _, err := db.Table("listing_events").WhereEq("target_id", ip.ID).Update(client.Context(), db.Values{
		"source": models.ListingEventSourceInitial,
	}); err != nil {
		t.Fatal(err)
	}

	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			strings.Contains(body, "Already listed when monitoring started") &&
			strings.Contains(body, "Confirmed delist") &&
			strings.Contains(body, zen.Name)
	})
}
