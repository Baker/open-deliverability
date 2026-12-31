package actions

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

func listingEpisodeAnnounced(ctx context.Context, key listingEventKey) (bool, error) {
	delivery, hasRow, err := loadListingAlertDelivery(ctx, key)
	if err != nil {
		return false, err
	}
	if hasRow && delivery.AnnouncedListingEventID != nil {
		return true, nil
	}
	return listingOpenEpisodeHasRecipientSent(ctx, key)
}

func listingOpenEpisodeHasRecipientSent(ctx context.Context, key listingEventKey) (bool, error) {
	since, open, err := currentOpenEpisodeSince(ctx, key)
	if err != nil {
		return false, err
	}
	query := model.Query[models.ListingEvent]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		WhereEq("kind", models.ListingEventListed)
	if open {
		query = query.Where("detected_at", ">=", since)
	}
	events, err := query.OrderByDesc("detected_at").OrderByDesc("id").Get(ctx)
	if err != nil {
		return false, err
	}
	for _, event := range events {
		sent, err := listingEventHasRecipientSent(ctx, event.ID)
		if err != nil {
			return false, err
		}
		if sent {
			return true, nil
		}
	}
	return false, nil
}

func listingEventHasRecipientSent(ctx context.Context, listingEventID int64) (bool, error) {
	n, err := model.Query[models.ListingAlertRecipientDelivery]().
		WhereEq("listing_event_id", listingEventID).
		WhereNotNull("sent_at").
		Count(ctx)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func currentOpenEpisodeSince(ctx context.Context, key listingEventKey) (time.Time, bool, error) {
	checks, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		With("blocklist").
		Oldest("checked_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return time.Time{}, false, err
	}
	open, _ := listingSpans(checks)
	listing, ok := open[key.blocklistID]
	if !ok || listing == nil {
		return time.Time{}, false, nil
	}
	return listing.StartedAt, true, nil
}

func announcedListingEventIDFromEvents(events []models.ListingEvent) *int64 {
	for _, event := range events {
		if event.Kind != models.ListingEventListed || !eventEmailableSource(event.Source) {
			continue
		}
		id := event.ID
		return &id
	}
	return nil
}

func announcedListingEventIDFromPlan(plan bucketPlan) *int64 {
	return announcedListingEventIDFromEvents(plan.send)
}

func syncListingAlertDeliveryAfterRecipientSend(ctx context.Context, deliveries []bucketPlan, now time.Time, recordClearState bool) error {
	for _, plan := range deliveries {
		if !plan.recordState || !plan.shouldSend {
			continue
		}
		announcedID := announcedListingEventIDFromPlan(plan)
		state := plan.lastState
		if state == models.ListingAlertStateClear && !recordClearState {
			continue
		}
		if announcedID != nil {
			sent, err := listingEventHasRecipientSent(ctx, *announcedID)
			if err != nil {
				return err
			}
			if !sent && !recordClearState {
				announcedID = nil
			}
		}
		if announcedID == nil && state != models.ListingAlertStateClear {
			for _, event := range plan.send {
				if event.Kind != models.ListingEventListed {
					continue
				}
				sent, err := listingEventHasRecipientSent(ctx, event.ID)
				if err != nil {
					return err
				}
				if sent {
					id := event.ID
					announcedID = &id
					break
				}
			}
		}
		if state != models.ListingAlertStateClear && announcedID == nil {
			continue
		}
		if recordClearState {
			if err := upsertListingAlertDelivery(ctx, plan.key, state, now, announcedID); err != nil {
				return err
			}
			continue
		}
		if err := upsertListingAlertDeliveryPartial(ctx, plan.key, state, announcedID); err != nil {
			return err
		}
	}
	return nil
}

func upsertListingAlertDeliveryPartial(ctx context.Context, key listingEventKey, state string, announcedListingEventID *int64) error {
	if announcedListingEventID == nil && state != models.ListingAlertStateListed {
		return nil
	}
	existing, ok, err := loadListingAlertDelivery(ctx, key)
	if err != nil {
		return err
	}
	if ok {
		if announcedListingEventID != nil {
			existing.AnnouncedListingEventID = announcedListingEventID
		}
		if state == models.ListingAlertStateListed {
			existing.LastState = state
		}
		return model.Save(ctx, &existing)
	}
	if announcedListingEventID == nil {
		return nil
	}
	return model.Create(ctx, &models.ListingAlertDelivery{
		TargetType:              key.targetType,
		TargetID:                key.targetID,
		BlocklistID:             key.blocklistID,
		LastState:               models.ListingAlertStateListed,
		AnnouncedListingEventID: announcedListingEventID,
	})
}

