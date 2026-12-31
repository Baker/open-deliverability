package actions_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestReclaimStaleListingClaims(t *testing.T) {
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

func TestClaimAndCompleteListingEvent(t *testing.T) {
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

func TestMarkSuppressedListingEvents(t *testing.T) {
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

func TestReleaseListingEventClaims(t *testing.T) {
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
