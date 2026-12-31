package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/models"
)

// SyncListingEvents writes listed and delisted events for the blocklists that
// were just checked. It replays listing history, prunes stale delists, and
// inserts any missing events; duplicates are ignored at the database.
func SyncListingEvents(ctx context.Context, targetType string, targetID int64, blocklistIDs []int64) error {
	if len(blocklistIDs) == 0 {
		return nil
	}
	detectedAt := date.Now(ctx)
	for _, blocklistID := range blocklistIDs {
		if err := syncBlocklistEvents(ctx, targetType, targetID, blocklistID, detectedAt); err != nil {
			return err
		}
	}
	return nil
}

func syncBlocklistEvents(ctx context.Context, targetType string, targetID, blocklistID int64, detectedAt time.Time) error {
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

	priorCount, err := model.Query[models.ListingEvent]().
		WhereEq("target_type", targetType).
		WhereEq("target_id", targetID).
		WhereEq("blocklist_id", blocklistID).
		Count(ctx)
	if err != nil {
		return err
	}

	open, closed := listingSpans(checks)
	if err := pruneStaleDelisted(ctx, targetType, targetID, blocklistID, closed); err != nil {
		return err
	}

	for _, listing := range open {
		source := listingEventSource(priorCount, models.ListingEventListed, listing.StartedAt, detectedAt, isInitialListedObservation(checks, listing.StartedAt))
		if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventListed, source, listing.StartedAt, detectedAt); err != nil {
			return err
		}
	}
	for _, listing := range closed {
		source := listingEventSource(priorCount, models.ListingEventListed, listing.StartedAt, detectedAt, false)
		if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventListed, source, listing.StartedAt, detectedAt); err != nil {
			return err
		}
		if listing.EndedAt != nil {
			source := listingEventSource(priorCount, models.ListingEventDelisted, *listing.EndedAt, detectedAt, false)
			if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventDelisted, source, *listing.EndedAt, detectedAt); err != nil {
				return err
			}
		}
	}
	return nil
}

func isInitialListedObservation(checks []models.BlocklistCheck, startedAt time.Time) bool {
	if len(checks) != 1 {
		return false
	}
	return checks[0].Status == dnsbl.Listed && startedAt.Equal(checks[0].CheckedAt)
}

func listingEventSource(priorCount int, kind string, occurredAt, detectedAt time.Time, initialListed bool) string {
	if priorCount == 0 {
		if kind == models.ListingEventListed && initialListed {
			return models.ListingEventSourceInitial
		}
		return models.ListingEventSourceBackfill
	}
	if occurredAt.Before(detectedAt.Add(-sweepGap)) {
		return models.ListingEventSourceBackfill
	}
	return models.ListingEventSourceLive
}

func pruneStaleDelisted(ctx context.Context, targetType string, targetID, blocklistID int64, closed []Listing) error {
	valid := make(map[time.Time]struct{})
	for _, listing := range closed {
		if listing.EndedAt != nil {
			valid[*listing.EndedAt] = struct{}{}
		}
	}
	rows, err := model.Query[models.ListingEvent]().
		WhereEq("target_type", targetType).
		WhereEq("target_id", targetID).
		WhereEq("blocklist_id", blocklistID).
		WhereEq("kind", models.ListingEventDelisted).
		Get(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if _, ok := valid[row.OccurredAt]; ok {
			continue
		}
		if err := model.Delete(ctx, &row); err != nil {
			return err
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

func insertListingEvent(ctx context.Context, targetType string, targetID, blocklistID int64, kind, source string, occurredAt, detectedAt time.Time) error {
	event := models.ListingEvent{
		TargetType:  targetType,
		TargetID:    targetID,
		BlocklistID: blocklistID,
		Kind:        kind,
		Source:      source,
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
