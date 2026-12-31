package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

func insertBlocklistCheck(t *testing.T, client *laraveltest.Client, ip models.MonitoredIP, zen models.Blocklist, status string, checkedAt time.Time) {
	t.Helper()
	row := models.BlocklistCheck{
		BlocklistID: zen.ID,
		Status:      status,
		DurationMS:  1,
		CheckedAt:   checkedAt,
	}
	if status == dnsbl.Error {
		reason := "timed out"
		row.Error = &reason
	}
	if status == dnsbl.Listed {
		rc := "127.0.0.2"
		row.ReturnCode = &rc
	}
	if err := model.CreateRelated(client.Context(), &ip, &row, "checks"); err != nil {
		t.Fatal(err)
	}
}

func TestListingAlertErrorAwareCurrentState(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "error-state@example.com")
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.96", LastStatus: "listed"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	now := date.Now(client.Context())
	insertBlocklistCheck(t, client, ip, zen, dnsbl.Listed, now)
	insertBlocklistCheck(t, client, ip, zen, dnsbl.Error, now.Add(time.Hour))

	if err := model.Create(client.Context(), &models.ListingAlertDelivery{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		LastState:   models.ListingAlertStateClear,
		DeliveredAt: now.Add(-7 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	flap := now.Add(2 * time.Hour)
	for _, kind := range []string{models.ListingEventDelisted, models.ListingEventListed} {
		event := models.ListingEvent{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        kind,
			Source:      models.ListingEventSourceLive,
			OccurredAt:  flap,
			DetectedAt:  flap,
		}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}
	client.Travel(7 * time.Hour)

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := strings.ToLower(email.HTML + email.Text)
		if !email.HasTo(user.Email) {
			return false
		}
		lower := strings.ToLower(body)
		return strings.Contains(lower, "listing changes") &&
			strings.Contains(lower, "latest check failed") &&
			strings.Contains(lower, "currently listed") &&
			!strings.Contains(lower, "currently clear")
	})

	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if delivery.LastState == models.ListingAlertStateClear {
		t.Fatalf("delivery last_state = clear after errored newest check")
	}
}

func TestListingAlertErrorThenCleanCheckCountsAsClear(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "error-then-clear@example.com")
	ip, zen := listingListed(t, client, team, "203.0.113.97")
	markListingAnnouncedWithoutDigest(t, client, ip, zen)

	now := date.Now(client.Context())
	insertBlocklistCheck(t, client, ip, zen, dnsbl.Error, now.Add(20*time.Minute))
	insertBlocklistCheck(t, client, ip, zen, dnsbl.Clean, now.Add(40*time.Minute))
	insertBlocklistCheck(t, client, ip, zen, dnsbl.Clean, now.Add(55*time.Minute))

	delist := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventDelisted,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now.Add(40 * time.Minute),
		DetectedAt:  now.Add(40 * time.Minute),
	}
	if err := model.Create(client.Context(), &delist); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			(strings.Contains(body, "Confirmed delist") || strings.Contains(strings.ToLower(body), "currently clear"))
	})

	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if delivery.LastState != models.ListingAlertStateClear {
		t.Fatalf("delivery last_state = %q, want clear after clean check following error", delivery.LastState)
	}
}
