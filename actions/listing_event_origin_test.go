package actions

import (
	"context"
	"testing"
	"time"

	"app/models"
)

func TestMissedSyncBackfillWithinGrace(t *testing.T) {
	now := time.Now()
	if !missedSyncBackfillWithinGrace(models.ListingEvent{
		OccurredAt: now.Add(-2 * time.Minute),
		DetectedAt: now,
	}) {
		t.Fatal("short gap should count as missed sync")
	}
	if missedSyncBackfillWithinGrace(models.ListingEvent{
		OccurredAt: now.Add(-72 * time.Hour),
		DetectedAt: now,
	}) {
		t.Fatal("long gap should be historical backfill")
	}
}

func TestShouldEmailLiveAndInitial(t *testing.T) {
	ctx := context.Background()
	for _, source := range []string{models.ListingEventSourceLive, models.ListingEventSourceInitial} {
		ok, err := shouldEmailListingEvent(ctx, models.ListingEvent{Source: source})
		if err != nil || !ok {
			t.Fatalf("source %s: ok=%v err=%v", source, ok, err)
		}
	}
}

func TestListedHeadlineForInitialSource(t *testing.T) {
	event := models.ListingEvent{Source: models.ListingEventSourceInitial, OccurredAt: time.Now(), DetectedAt: time.Now()}
	headline, _ := listedHeadlineAndDuration(event, event.DetectedAt)
	if headline != "Already listed when monitoring started" {
		t.Fatalf("headline = %q", headline)
	}
}
