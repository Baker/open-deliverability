package actions

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// listingAlertMissedSyncGrace is how long after occurred_at a backfill row may
// still be treated as a real alert when listing event sync was skipped on an
// earlier check. Gaps wider than this are first-deploy historical replay.
const listingAlertMissedSyncGrace = 45 * time.Minute

func shouldEmailListingEvent(ctx context.Context, event models.ListingEvent) (bool, error) {
	switch event.Source {
	case models.ListingEventSourceLive, models.ListingEventSourceInitial:
		return true, nil
	case models.ListingEventSourceBackfill:
		return emailableBackfill(ctx, event)
	default:
		return true, nil
	}
}

func missedSyncBackfillWithinGrace(event models.ListingEvent) bool {
	return event.DetectedAt.Sub(event.OccurredAt) <= listingAlertMissedSyncGrace
}

func emailableBackfill(ctx context.Context, event models.ListingEvent) (bool, error) {
	if !missedSyncBackfillWithinGrace(event) {
		return false, nil
	}
	bulk, err := bulkBackfillAtDetected(ctx, event)
	if err != nil {
		return false, err
	}
	if bulk {
		return false, nil
	}
	return true, nil
}

func bulkBackfillAtDetected(ctx context.Context, event models.ListingEvent) (bool, error) {
	count, err := model.Query[models.ListingEvent]().
		WhereEq("target_type", event.TargetType).
		WhereEq("target_id", event.TargetID).
		WhereEq("blocklist_id", event.BlocklistID).
		WhereEq("detected_at", event.DetectedAt).
		WhereEq("source", models.ListingEventSourceBackfill).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 1, nil
}

func listedHeadlineAndDuration(event models.ListingEvent, now time.Time) (string, string) {
	if event.Source == models.ListingEventSourceInitial {
		return "Already listed when monitoring started", formatListingDuration(event.OccurredAt, now, true)
	}
	return "First seen listed", formatListingDuration(event.OccurredAt, now, false)
}
