package actions_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPlanListingAlertBucketGroupedLine(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.81", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rc := "127.0.0.2"
	if err := model.Create(ctx, &models.BlocklistCheck{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Status:      "listed",
		CheckedAt:   date.Now(ctx),
		ReturnCode:  &rc,
	}); err != nil {
		t.Fatal(err)
	}

	now := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, now.Add(-7*time.Hour)); err != nil {
		t.Fatal(err)
	}

	events := []models.ListingEvent{
		{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        models.ListingEventListed,
			Source:      models.ListingEventSourceLive,
			OccurredAt:  now,
			DetectedAt:  now,
			Blocklist:   &zen,
		},
		{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        models.ListingEventDelisted,
			Source:      models.ListingEventSourceLive,
			OccurredAt:  now,
			DetectedAt:  now,
			Blocklist:   &zen,
		},
	}
	lookup := map[string]actions.MonitorRefExport{
		actions.MonitorKeyForTest(ip.MorphName(), ip.ID): {TeamID: team.ID, Target: ip.Address},
	}

	plan, err := actions.PlanListingAlertBucketSnapshot(ctx, ip.MorphName(), ip.ID, zen.ID, events, lookup, now)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.ShouldSend || plan.SendCount != 2 {
		t.Fatalf("plan=%+v", plan)
	}
	if !strings.Contains(plan.ListedHeadline, "listed 1 time") || !strings.Contains(plan.ListedHeadline, "delisted 1 time") {
		t.Fatalf("headline=%q", plan.ListedHeadline)
	}
}

func TestReclaimStaleListingClaimsForTest(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)
	event := models.ListingEvent{
		TargetType:  models.MonitoredIP{}.MorphName(),
		TargetID:    2,
		BlocklistID: 1,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	stale := now.Add(-20 * time.Minute)
	if _, err := db.Table("listing_events").WhereEq("id", event.ID).Update(ctx, db.Values{
		"notified_at": stale, "digest_sent_at": nil,
	}); err != nil {
		t.Fatal(err)
	}
	if err := actions.ReclaimStaleListingClaimsForTest(ctx, now); err != nil {
		t.Fatal(err)
	}
	reloaded, err := model.Find[models.ListingEvent](ctx, event.ID)
	if err != nil || reloaded.NotifiedAt != nil {
		t.Fatalf("reclaimed=%+v err=%v", reloaded, err)
	}
}

func TestClaimAndCompleteListingEventForTest(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)
	event := models.ListingEvent{
		TargetType:  models.MonitoredIP{}.MorphName(),
		TargetID:    3,
		BlocklistID: 1,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	claimed, err := actions.ClaimListingEventsForTest(ctx, []int64{event.ID}, now)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claimed=%v err=%v", claimed, err)
	}
	if err := actions.MarkDigestCompletedForTest(ctx, claimed, now); err != nil {
		t.Fatal(err)
	}
	reloaded, err := model.Find[models.ListingEvent](ctx, event.ID)
	if err != nil || reloaded.DigestSentAt == nil {
		t.Fatalf("digest=%+v err=%v", reloaded, err)
	}
}

func TestMarkSuppressedForTest(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)
	event := models.ListingEvent{
		TargetType:  models.MonitoredIP{}.MorphName(),
		TargetID:    4,
		BlocklistID: 1,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceBackfill,
		OccurredAt:  now,
		DetectedAt:  now,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	if err := actions.MarkSuppressedForTest(ctx, []models.ListingEvent{event}, now); err != nil {
		t.Fatal(err)
	}
	reloaded, err := model.Find[models.ListingEvent](ctx, event.ID)
	if err != nil || reloaded.NotifiedAt == nil || reloaded.DigestSentAt == nil {
		t.Fatalf("suppressed=%+v err=%v", reloaded, err)
	}
}

func TestReleaseListingEventClaimsForTest(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)
	event := models.ListingEvent{
		TargetType:  models.MonitoredIP{}.MorphName(),
		TargetID:    1,
		BlocklistID: 1,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceLive,
		OccurredAt:  now,
		DetectedAt:  now,
		NotifiedAt:  &now,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	if err := actions.ReleaseListingEventClaimsForTest(ctx, []int64{event.ID}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := model.Find[models.ListingEvent](ctx, event.ID)
	if err != nil || reloaded.NotifiedAt != nil {
		t.Fatalf("released=%+v err=%v", reloaded, err)
	}
}
