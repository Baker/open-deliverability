package actions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/models"
)

func shouldEmailListingEvent(_ context.Context, event models.ListingEvent) (bool, error) {
	return models.ListingEvent{}.EmailableSource(event.Source), nil
}

func listedHeadlineAndDuration(ctx context.Context, event models.ListingEvent, asOf time.Time) (headline, duration string) {
	if event.Source == models.ListingEventSourceInitial || isRecoveredInitialListing(ctx, event) {
		atLeast := asOf.Sub(event.OccurredAt) >= time.Minute
		return "Already listed when monitoring started", formatListingDuration(event.OccurredAt, asOf, atLeast)
	}
	when := event.OccurredAt.Format(time.RFC1123)
	headline = "First seen listed: " + when
	duration = formatListingDuration(event.OccurredAt, asOf, false)
	return headline, duration
}

func isRecoveredInitialListing(ctx context.Context, event models.ListingEvent) bool {
	if event.Source != models.ListingEventSourceRecovered || event.Kind != models.ListingEventListed {
		return false
	}
	check, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", event.TargetType).
		WhereEq("target_id", event.TargetID).
		WhereEq("blocklist_id", event.BlocklistID).
		Where("status", "!=", dnsbl.Error).
		Oldest("checked_at").
		OrderBy("id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false
		}
		return false
	}
	return check.Status == dnsbl.Listed && event.OccurredAt.Equal(check.CheckedAt)
}
