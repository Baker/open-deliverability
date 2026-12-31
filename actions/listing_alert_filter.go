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
func prepareTeamListingAlerts(ctx context.Context, events []models.ListingEvent) (mailable []models.ListingEvent, suppressed []models.ListingEvent, track listingAlertTrack, err error) {
	track, err = loadListingAlertTrack(ctx, events)
	if err != nil {
		return nil, nil, listingAlertTrack{}, err
	}
	grouped := make(map[listingEventKey][]models.ListingEvent)
	for _, event := range events {
		key := listingEventKeyFor(event)
		grouped[key] = append(grouped[key], event)
	}

	for key, bucket := range grouped {
		emailBucket, hidden, err := filterListingBucket(ctx, track, key, bucket)
		if err != nil {
			return nil, nil, listingAlertTrack{}, err
		}
		mailable = append(mailable, emailBucket...)
		suppressed = append(suppressed, hidden...)
	}
	return mailable, suppressed, track, nil
}

func filterListingBucket(ctx context.Context, track listingAlertTrack, key listingEventKey, bucket []models.ListingEvent) (email []models.ListingEvent, suppress []models.ListingEvent, err error) {
	firstCheckAt, firstListed, _ := track.firstCheck(key)
	candidates := make([]models.ListingEvent, 0, len(bucket))
	for _, event := range bucket {
		origin := listingEventOriginFor(event, firstCheckAt, firstListed)
		if !shouldEmailListingEvent(origin) {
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

type listingAlertTrack struct {
	firstChecks map[listingEventKey]time.Time
	firstListed map[listingEventKey]bool
}

func loadListingAlertTrack(ctx context.Context, events []models.ListingEvent) (listingAlertTrack, error) {
	track := listingAlertTrack{
		firstChecks: make(map[listingEventKey]time.Time),
		firstListed: make(map[listingEventKey]bool),
	}
	seen := make(map[listingEventKey]struct{})
	for _, event := range events {
		seen[listingEventKeyFor(event)] = struct{}{}
	}
	for key := range seen {
		check, err := model.Query[models.BlocklistCheck]().
			WhereEq("target_type", key.targetType).
			WhereEq("target_id", key.targetID).
			WhereEq("blocklist_id", key.blocklistID).
			Oldest("checked_at").
			OrderBy("id").
			First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				continue
			}
			return listingAlertTrack{}, err
		}
		track.firstChecks[key] = check.CheckedAt
		track.firstListed[key] = check.Status == "listed"
	}
	return track, nil
}

func (track listingAlertTrack) firstCheck(key listingEventKey) (time.Time, bool, error) {
	at, ok := track.firstChecks[key]
	if !ok {
		return time.Time{}, false, nil
	}
	return at, track.firstListed[key], nil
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
