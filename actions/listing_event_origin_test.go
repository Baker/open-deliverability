package actions

import (
	"context"
	"testing"
	"time"

	"app/models"
)

func TestShouldEmailLiveInitialRecovered(t *testing.T) {
	ctx := context.Background()
	for _, source := range []string{
		models.ListingEventSourceLive,
		models.ListingEventSourceInitial,
		models.ListingEventSourceRecovered,
	} {
		ok, err := shouldEmailListingEvent(ctx, models.ListingEvent{Source: source})
		if err != nil || !ok {
			t.Fatalf("source %s: ok=%v err=%v", source, ok, err)
		}
	}
}

func TestShouldNotEmailBackfill(t *testing.T) {
	ok, err := shouldEmailListingEvent(context.Background(), models.ListingEvent{Source: models.ListingEventSourceBackfill})
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestListedHeadlineForInitialSource(t *testing.T) {
	event := models.ListingEvent{Source: models.ListingEventSourceInitial, OccurredAt: time.Now(), DetectedAt: time.Now()}
	headline, _ := listedHeadlineAndDuration(context.Background(), event, event.DetectedAt)
	if headline != "Already listed when monitoring started" {
		t.Fatalf("headline = %q", headline)
	}
}
