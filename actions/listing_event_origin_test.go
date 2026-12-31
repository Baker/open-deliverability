package actions

import (
	"testing"
	"time"

	"app/models"
)

func TestShouldEmailListingEventSkipsBackfill(t *testing.T) {
	event := models.ListingEvent{Kind: models.ListingEventListed, Source: models.ListingEventSourceBackfill}
	if shouldEmailListingEvent(event) {
		t.Fatal("backfill listing should not email")
	}
	event = models.ListingEvent{Kind: models.ListingEventListed, Source: models.ListingEventSourceLive}
	if !shouldEmailListingEvent(event) {
		t.Fatal("live listing should email")
	}
}

func TestListedHeadlineForInitialSource(t *testing.T) {
	event := models.ListingEvent{Source: models.ListingEventSourceInitial, OccurredAt: time.Now(), DetectedAt: time.Now()}
	headline, _ := listedHeadlineAndDuration(event, event.DetectedAt)
	if headline != "Already listed when monitoring started" {
		t.Fatalf("headline = %q", headline)
	}
}
