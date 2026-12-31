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

	"app/actions"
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

	state, err := actions.CurrentListingAlertStateForTest(client.Context(), ip.MorphName(), ip.ID, zen.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state == models.ListingAlertStateClear {
		t.Fatalf("current state = clear with newest errored check on listed target")
	}
	if state != models.ListingAlertStateListed && state != models.ListingAlertStateUnknown {
		t.Fatalf("current state = %q, want listed or unknown", state)
	}

	// Stale delivery still says clear; newest check errored so current state must stay listed.
	if err := actions.UpsertListingAlertDeliveryForTest(client.Context(), ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, now.Add(-7*time.Hour)); err != nil {
		t.Fatal(err)
	}
	flap := now.Add(2 * time.Hour)
	events := []models.ListingEvent{
		{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        models.ListingEventDelisted,
			Source:      models.ListingEventSourceLive,
			OccurredAt:  flap,
			DetectedAt:  flap,
			Blocklist:   &zen,
		},
		{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        models.ListingEventListed,
			Source:      models.ListingEventSourceLive,
			OccurredAt:  flap,
			DetectedAt:  flap,
			Blocklist:   &zen,
		},
	}
	for i := range events {
		if err := model.Create(client.Context(), &events[i]); err != nil {
			t.Fatal(err)
		}
	}

	lookup := map[string]actions.MonitorRefExport{
		actions.MonitorKeyForTest(ip.MorphName(), ip.ID): {TeamID: team.ID, Target: ip.Address},
	}
	plan, err := actions.PlanListingAlertBucketSnapshot(client.Context(), ip.MorphName(), ip.ID, zen.ID, events, lookup, flap.Add(7*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !plan.ShouldSend {
		t.Fatalf("expected digest plan to send, snapshot=%+v", plan)
	}
	headline := strings.ToLower(plan.ListedHeadline)
	if strings.Contains(headline, "currently clear") {
		t.Fatalf("grouped headline must not say clear: %q", plan.ListedHeadline)
	}
	if plan.LastState == models.ListingAlertStateClear {
		t.Fatalf("plan last_state = clear, want listed or unknown")
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := strings.ToLower(email.HTML + email.Text)
		if !email.HasTo(user.Email) {
			return false
		}
		return strings.Contains(body, "listing changes") &&
			!strings.Contains(body, "currently clear") &&
			!strings.Contains(body, "now clear:")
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
	markListingEventsDigested(t, client, ip.ID)

	now := date.Now(client.Context())
	insertBlocklistCheck(t, client, ip, zen, dnsbl.Error, now.Add(20*time.Minute))
	insertBlocklistCheck(t, client, ip, zen, dnsbl.Clean, now.Add(40*time.Minute))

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

	state, err := actions.CurrentListingAlertStateForTest(client.Context(), ip.MorphName(), ip.ID, zen.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state != models.ListingAlertStateClear {
		t.Fatalf("current state = %q, want clear after clean check that follows error", state)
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
