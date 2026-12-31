package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SyncListingEvents writes listed and delisted events for the blocklists that
// were just checked. It replays listing history with Listings and inserts any
// missing events; duplicates are ignored at the database.
func SyncListingEvents(ctx context.Context, targetType string, targetID int64, blocklistIDs []int64) error {
	if len(blocklistIDs) == 0 {
		return nil
	}
	detectedAt := date.Now(ctx)
	for _, blocklistID := range blocklistIDs {
		checks, err := model.Query[models.BlocklistCheck]().
			With("blocklist").
			WhereEq("target_type", targetType).
			WhereEq("target_id", targetID).
			WhereEq("blocklist_id", blocklistID).
			Oldest("checked_at").
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return err
		}
		checks = enabledChecks(checks)
		open, closed := listingSpans(checks)
		for _, listing := range open {
			if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventListed, listing.StartedAt, detectedAt); err != nil {
				return err
			}
		}
		for _, listing := range closed {
			if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventListed, listing.StartedAt, detectedAt); err != nil {
				return err
			}
			if listing.EndedAt != nil {
				if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventDelisted, *listing.EndedAt, detectedAt); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func enabledChecks(checks []models.BlocklistCheck) []models.BlocklistCheck {
	out := make([]models.BlocklistCheck, 0, len(checks))
	for _, check := range checks {
		if check.Blocklist != nil && !check.Blocklist.Enabled {
			continue
		}
		out = append(out, check)
	}
	return out
}

func insertListingEvent(ctx context.Context, targetType string, targetID, blocklistID int64, kind string, occurredAt, detectedAt time.Time) error {
	event := models.ListingEvent{
		TargetType:  targetType,
		TargetID:    targetID,
		BlocklistID: blocklistID,
		Kind:        kind,
		OccurredAt:  occurredAt,
		DetectedAt:  detectedAt,
	}
	if err := model.Create(ctx, &event); err != nil {
		if db.IsUniqueViolation(err) {
			return nil
		}
		return err
	}
	return nil
}
