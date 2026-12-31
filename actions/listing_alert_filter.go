package actions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// listingAlertCooldown is the minimum quiet period between digest lines for the
// same monitor and blocklist after a notification included that pair.
const listingAlertCooldown = 6 * time.Hour

type listingEventKey struct {
	targetType  string
	targetID    int64
	blocklistID int64
}

func listingEventKeyFor(event models.ListingEvent) listingEventKey {
	return listingEventKey{
		targetType:  event.TargetType,
		targetID:    event.TargetID,
		blocklistID: event.BlocklistID,
	}
}

// prepareTeamListingAlerts drops rows that must not email yet and returns the
// events that should appear in the digest. Suppressed rows are still marked
// notified so they do not accumulate.
func prepareTeamListingAlerts(ctx context.Context, events []models.ListingEvent) (mailable []models.ListingEvent, suppressed []models.ListingEvent, err error) {
	grouped := make(map[listingEventKey][]models.ListingEvent)
	for _, event := range events {
		key := listingEventKeyFor(event)
		grouped[key] = append(grouped[key], event)
	}

	for key, bucket := range grouped {
		emailBucket, hidden, err := filterListingBucket(ctx, key, bucket)
		if err != nil {
			return nil, nil, err
		}
		mailable = append(mailable, emailBucket...)
		suppressed = append(suppressed, hidden...)
	}
	return mailable, suppressed, nil
}

func filterListingBucket(ctx context.Context, key listingEventKey, bucket []models.ListingEvent) (email []models.ListingEvent, suppress []models.ListingEvent, err error) {
	candidates := make([]models.ListingEvent, 0, len(bucket))
	for _, event := range bucket {
		email, err := shouldEmailListingEvent(ctx, event)
		if err != nil {
			return nil, nil, err
		}
		if !email {
			suppress = append(suppress, event)
			continue
		}
		cooldown, err := inListingAlertCooldown(ctx, key, event)
		if err != nil {
			return nil, nil, err
		}
		if cooldown {
			suppress = append(suppress, event)
			continue
		}
		candidates = append(candidates, event)
	}

	hasListed, hasDelisted := false, false
	for _, event := range candidates {
		switch event.Kind {
		case models.ListingEventListed:
			hasListed = true
		case models.ListingEventDelisted:
			hasDelisted = true
		}
	}
	if hasListed && hasDelisted {
		return nil, append(suppress, bucket...), nil
	}
	return candidates, suppress, nil
}

func inListingAlertCooldown(ctx context.Context, key listingEventKey, event models.ListingEvent) (bool, error) {
	recent, err := model.Query[models.ListingEvent]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		WhereNotNull("notified_at").
		Latest("notified_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if recent.NotifiedAt == nil || event.DetectedAt.Sub(*recent.NotifiedAt) >= listingAlertCooldown {
		return false, nil
	}
	return recent.Kind == event.Kind, nil
}
