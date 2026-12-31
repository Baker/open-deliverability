package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestListingAlertCooldownSuppresses(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "cooldown@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.71")

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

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

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
	reloaded, err := model.Find[models.ListingEvent](client.Context(), delist.ID)
	if err != nil || reloaded.NotifiedAt != nil {
		t.Fatal("cooldown should hold events without marking notified")
	}
}

func TestListingAlertCooldownClearsAfterSixHours(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "cooldown-clear@example.com")
	ip, _ := listingListed(t, client, team, "203.0.113.72")

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	client.Travel(61 * time.Minute)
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

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)

	client.Travel(6 * time.Hour)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](2)
	sent := emails.Sent[mails.ListingAlertDigest]()
	second := sent[1].HTML + sent[1].Text
	if !strings.Contains(strings.ToLower(second), "listing changes") {
		t.Fatalf("post-cooldown digest should use Listing changes, not Confirmed delists: %q", second)
	}
	if strings.Contains(strings.ToLower(second), "confirmed delists") {
		t.Fatalf("post-cooldown digest should not use Confirmed delists section: %q", second)
	}
	if !strings.Contains(second, "1 hour") || strings.Contains(second, "6 hour") || strings.Contains(second, "7 hour") {
		t.Fatalf("held delist should measure list span to delist, not send time: %q", second)
	}
}

func TestListingAlertSuppressesUnchangedListedState(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "same-state@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.73")

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil || delivery.LastState != models.ListingAlertStateListed {
		t.Fatalf("delivery row after first digest: %+v err=%v", delivery, err)
	}
	client.Travel(7 * time.Hour)

	now := date.Now(client.Context())
	again := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(client.Context(), &again); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
}

func TestListingAlertOrphanEventMarkedNotified(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	orphan := models.ListingEvent{
		TargetType:  models.MonitoredIP{}.MorphName(),
		TargetID:    9_999_999,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  date.Now(client.Context()),
		DetectedAt:  date.Now(client.Context()),
	}
	if err := model.Create(client.Context(), &orphan); err != nil {
		t.Fatal(err)
	}
	_ = team

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	reloaded, err := model.Find[models.ListingEvent](client.Context(), orphan.ID)
	if err != nil || reloaded.NotifiedAt == nil {
		t.Fatal("orphan listing_event should be marked notified")
	}
}

func TestListingAlertTeamWithNoMembersClearsQueue(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	team := client.Create(factories.Team)
	other := client.Create(factories.Team)
	_ = client.Create(factories.User, func(user *models.User) {
		user.CurrentTeamID = &other.ID
		user.Email = "elsewhere@example.com"
	})
	ip, _ := listingListed(t, client, team, "203.0.113.74")

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
	events, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if event.NotifiedAt == nil {
			t.Fatalf("event %d should be notified for memberless team", event.ID)
		}
	}
}
