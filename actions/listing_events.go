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
// were just checked. newChecks maps each blocklist ID to the check row created
// on this sync.

type syncListingEventsFunc func(ctx context.Context, targetType string, targetID int64, newChecks map[int64]int64) error

type syncListingEventsCtxKey struct{}

func defaultSyncListingEvents(ctx context.Context, targetType string, targetID int64, newChecks map[int64]int64) error {
	if len(newChecks) == 0 {
		return nil
	}
	detectedAt := date.Now(ctx)
	for blocklistID, newCheckID := range newChecks {
		if err := syncBlocklistEvents(ctx, targetType, targetID, blocklistID, newCheckID, detectedAt); err != nil {
			if noteErr := noteListingSyncFailed(ctx, targetType, targetID, blocklistID, newCheckID); noteErr != nil {
				return noteErr
			}
			return err
		}
	}
	return nil
}

func SyncListingEvents(ctx context.Context, targetType string, targetID int64, newChecks map[int64]int64) error {
	if fn, ok := ctx.Value(syncListingEventsCtxKey{}).(syncListingEventsFunc); ok && fn != nil {
		return fn(ctx, targetType, targetID, newChecks)
	}
	return defaultSyncListingEvents(ctx, targetType, targetID, newChecks)
}

func syncBlocklistEvents(ctx context.Context, targetType string, targetID, blocklistID, newCheckID int64, detectedAt time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		recovering, err := hasListingSyncPending(ctx, targetType, targetID, blocklistID, newCheckID)
		if err != nil {
			return err
		}
		recoverySince, hasRecoverySince, err := recoverySinceTime(ctx, targetType, targetID, blocklistID)
		if err != nil {
			return err
		}
		if !recovering {
			hasRecoverySince = false
		}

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
		before := checksWithoutID(checks, newCheckID)

		openFull, closedFull := listingSpans(checks)
		openBefore, closedBefore := listingSpans(before)
		if err := pruneStaleDelisted(ctx, targetType, targetID, blocklistID, closedFull); err != nil {
			return err
		}

		beforeStarts := spanStartKeys(openBefore, closedBefore)
		fullStarts := spanStartKeys(openFull, closedFull)

		for _, listing := range openFull {
			source := listedEventSource(checks, newCheckID, listing.StartedAt, beforeStarts, fullStarts)
			isNew := hasStartAt(fullStarts, listing.StartedAt) && !hasStartAt(beforeStarts, listing.StartedAt)
			source = recoverySource(source, recovering, listing.StartedAt, recoverySince, hasRecoverySince, isNew, true)
			if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventListed, source, listing.StartedAt, detectedAt); err != nil {
				return err
			}
		}
		for _, listing := range closedFull {
			source := listedEventSource(checks, newCheckID, listing.StartedAt, beforeStarts, fullStarts)
			isNewListed := hasStartAt(fullStarts, listing.StartedAt) && !hasStartAt(beforeStarts, listing.StartedAt)
			source = recoverySource(source, recovering, listing.StartedAt, recoverySince, hasRecoverySince, isNewListed, false)
			if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventListed, source, listing.StartedAt, detectedAt); err != nil {
				return err
			}
			if listing.EndedAt != nil {
				source := delistedEventSource(*listing.EndedAt, closedBefore, closedFull)
				isNewDelist := delistClosedAt(closedFull, *listing.EndedAt) && !delistClosedAt(closedBefore, *listing.EndedAt)
				source = recoverySource(source, recovering, *listing.EndedAt, recoverySince, hasRecoverySince, isNewDelist, false)
				if err := insertListingEvent(ctx, targetType, targetID, blocklistID, models.ListingEventDelisted, source, *listing.EndedAt, detectedAt); err != nil {
					return err
				}
			}
		}

		newCheck, err := model.Find[models.BlocklistCheck](ctx, newCheckID)
		if err != nil {
			return err
		}
		return setListingSyncWatermark(ctx, targetType, targetID, blocklistID, newCheckID, newCheck.CheckedAt)
	})
}

func recoverySource(source string, recovering bool, occurredAt, recoverySince time.Time, hasRecoverySince, isNewTransition, openSpan bool) string {
	if !recovering {
		return source
	}
	if openSpan {
		switch source {
		case models.ListingEventSourceLive, models.ListingEventSourceInitial:
			return models.ListingEventSourceRecovered
		}
	}
	if isNewTransition {
		switch source {
		case models.ListingEventSourceLive, models.ListingEventSourceInitial:
			return models.ListingEventSourceRecovered
		case models.ListingEventSourceBackfill:
			if openSpan {
				return models.ListingEventSourceRecovered
			}
		}
	}
	if source == models.ListingEventSourceBackfill && hasRecoverySince && !occurredAt.Before(recoverySince) {
		return models.ListingEventSourceRecovered
	}
	if openSpan && source == models.ListingEventSourceBackfill {
		return models.ListingEventSourceRecovered
	}
	return source
}

func checksWithoutID(checks []models.BlocklistCheck, id int64) []models.BlocklistCheck {
	if id == 0 {
		return checks
	}
	out := make([]models.BlocklistCheck, 0, len(checks))
	for _, check := range checks {
		if check.ID != id {
			out = append(out, check)
		}
	}
	return out
}

func occurredAtKey(t time.Time) int64 {
	return t.UTC().UnixNano()
}

func spanStartKeys(open map[int64]*Listing, closed []Listing) map[int64]struct{} {
	out := make(map[int64]struct{})
	for _, listing := range open {
		out[occurredAtKey(listing.StartedAt)] = struct{}{}
	}
	for _, listing := range closed {
		out[occurredAtKey(listing.StartedAt)] = struct{}{}
	}
	return out
}

func hasStartAt(keys map[int64]struct{}, startedAt time.Time) bool {
	_, ok := keys[occurredAtKey(startedAt)]
	return ok
}

func firstSuccessfulCheck(checks []models.BlocklistCheck) *models.BlocklistCheck {
	for i := range checks {
		if checks[i].Status != dnsbl.Error {
			return &checks[i]
		}
	}
	return nil
}

func listedEventSource(checks []models.BlocklistCheck, newCheckID int64, startedAt time.Time, beforeStarts, fullStarts map[int64]struct{}) string {
	if first := firstSuccessfulCheck(checks); first != nil &&
		first.ID == newCheckID &&
		first.Status == dnsbl.Listed &&
		startedAt.Equal(first.CheckedAt) {
		return models.ListingEventSourceInitial
	}
	if hasStartAt(fullStarts, startedAt) && !hasStartAt(beforeStarts, startedAt) {
		return models.ListingEventSourceLive
	}
	return models.ListingEventSourceBackfill
}

func delistedEventSource(endedAt time.Time, closedBefore, closedFull []Listing) string {
	if delistClosedAt(closedFull, endedAt) && !delistClosedAt(closedBefore, endedAt) {
		return models.ListingEventSourceLive
	}
	return models.ListingEventSourceBackfill
}

func delistClosedAt(closed []Listing, endedAt time.Time) bool {
	for _, listing := range closed {
		if listing.EndedAt != nil && listing.EndedAt.Equal(endedAt) {
			return true
		}
	}
	return false
}

func pruneStaleDelisted(ctx context.Context, targetType string, targetID, blocklistID int64, closed []Listing) error {
	valid := make(map[int64]struct{})
	for _, listing := range closed {
		if listing.EndedAt != nil {
			valid[occurredAtKey(*listing.EndedAt)] = struct{}{}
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
		if _, ok := valid[occurredAtKey(row.OccurredAt)]; ok {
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
