package actions

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

func listingAlertPendingRecipients(ctx context.Context, eventIDs []int64, users []models.User) ([]models.User, error) {
	if len(eventIDs) == 0 {
		return users, nil
	}
	out := make([]models.User, 0, len(users))
	for _, user := range users {
		count, err := model.Query[models.ListingAlertRecipientDelivery]().
			WhereEq("user_id", user.ID).
			WhereIn("listing_event_id", eventIDs).
			Count(ctx)
		if err != nil {
			return nil, err
		}
		if int(count) < len(eventIDs) {
			out = append(out, user)
		}
	}
	return out, nil
}

func listingAlertAllRecipientsDelivered(ctx context.Context, eventIDs []int64, users []models.User) (bool, error) {
	if len(users) == 0 {
		return true, nil
	}
	for _, user := range users {
		count, err := model.Query[models.ListingAlertRecipientDelivery]().
			WhereEq("user_id", user.ID).
			WhereIn("listing_event_id", eventIDs).
			Count(ctx)
		if err != nil {
			return false, err
		}
		if int(count) < len(eventIDs) {
			return false, nil
		}
	}
	return true, nil
}

func recordListingAlertRecipientDeliveries(ctx context.Context, eventIDs []int64, userID int64, sentAt time.Time) error {
	for _, eventID := range eventIDs {
		row := models.ListingAlertRecipientDelivery{
			ListingEventID: eventID,
			UserID:         userID,
			SentAt:         sentAt,
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	return nil
}
