package actions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const listingAlertMaxRecipientDeliveryAttempts = 3

func listingAlertPendingEventIDsForUser(ctx context.Context, userID int64, eventIDs []int64) ([]int64, error) {
	out := make([]int64, 0, len(eventIDs))
	for _, eventID := range eventIDs {
		done, err := listingAlertRecipientDeliveryComplete(ctx, eventID, userID)
		if err != nil {
			return nil, err
		}
		if !done {
			out = append(out, eventID)
		}
	}
	return out, nil
}

func listingAlertPendingRecipients(ctx context.Context, eventIDs []int64, users []models.User) ([]models.User, error) {
	if len(eventIDs) == 0 {
		return users, nil
	}
	out := make([]models.User, 0, len(users))
	for _, user := range users {
		pending, err := listingAlertPendingEventIDsForUser(ctx, user.ID, eventIDs)
		if err != nil {
			return nil, err
		}
		if len(pending) > 0 {
			out = append(out, user)
		}
	}
	return out, nil
}

func listingAlertRecipientDeliveryComplete(ctx context.Context, eventID, userID int64) (bool, error) {
	delivered, err := listingAlertRecipientHasDelivery(ctx, eventID, userID)
	if err != nil || delivered {
		return delivered, err
	}
	row, err := model.Query[models.ListingAlertRecipientDelivery]().
		WhereEq("listing_event_id", eventID).
		WhereEq("user_id", userID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return row.Attempts >= listingAlertMaxRecipientDeliveryAttempts, nil
}

func listingAlertAllRecipientsDelivered(ctx context.Context, eventIDs []int64, users []models.User) (bool, error) {
	if len(users) == 0 {
		return true, nil
	}
	for _, eventID := range eventIDs {
		complete, err := listingAlertEventTeamDeliveryComplete(ctx, eventID, users)
		if err != nil {
			return false, err
		}
		if !complete {
			return false, nil
		}
	}
	return true, nil
}

func listingAlertEventTeamDeliveryComplete(ctx context.Context, eventID int64, users []models.User) (bool, error) {
	for _, user := range users {
		done, err := listingAlertRecipientDeliveryComplete(ctx, eventID, user.ID)
		if err != nil {
			return false, err
		}
		if !done {
			return false, nil
		}
	}
	return true, nil
}

func listingAlertRecipientHasDelivery(ctx context.Context, eventID, userID int64) (bool, error) {
	row, err := model.Query[models.ListingAlertRecipientDelivery]().
		WhereEq("listing_event_id", eventID).
		WhereEq("user_id", userID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return row.SentAt != nil, nil
}

func recordListingAlertRecipientDeliveries(ctx context.Context, eventIDs []int64, userID int64, sentAt time.Time) error {
	for _, eventID := range eventIDs {
		if err := recordListingAlertRecipientDelivery(ctx, eventID, userID, sentAt); err != nil {
			return err
		}
	}
	return nil
}

func recordListingAlertRecipientDelivery(ctx context.Context, eventID, userID int64, sentAt time.Time) error {
	existing, err := model.Query[models.ListingAlertRecipientDelivery]().
		WhereEq("listing_event_id", eventID).
		WhereEq("user_id", userID).
		First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		row := models.ListingAlertRecipientDelivery{
			ListingEventID: eventID,
			UserID:         userID,
			SentAt:         &sentAt,
			Attempts:       0,
		}
		if err := model.Create(ctx, &row); err != nil {
			if db.IsUniqueViolation(err) {
				return nil
			}
			return err
		}
		return nil
	}
	if existing.SentAt != nil {
		return nil
	}
	existing.SentAt = &sentAt
	existing.Attempts = 0
	existing.LastError = nil
	return model.Save(ctx, &existing)
}

func noteListingAlertRecipientDeliveryFailure(ctx context.Context, eventIDs []int64, userID int64, cause error) error {
	if cause == nil {
		cause = fmt.Errorf("listing alert send failed")
	}
	msg := cause.Error()
	for _, eventID := range eventIDs {
		if err := bumpListingAlertRecipientAttempt(ctx, eventID, userID, msg); err != nil {
			return err
		}
	}
	return nil
}

func bumpListingAlertRecipientAttempt(ctx context.Context, eventID, userID int64, msg string) error {
	existing, err := model.Query[models.ListingAlertRecipientDelivery]().
		WhereEq("listing_event_id", eventID).
		WhereEq("user_id", userID).
		First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		row := models.ListingAlertRecipientDelivery{
			ListingEventID: eventID,
			UserID:         userID,
			Attempts:       1,
			LastError:      &msg,
		}
		if err := model.Create(ctx, &row); err != nil {
			if db.IsUniqueViolation(err) {
				return bumpListingAlertRecipientAttempt(ctx, eventID, userID, msg)
			}
			return err
		}
		if row.Attempts >= listingAlertMaxRecipientDeliveryAttempts {
			slog.WarnContext(ctx, "Listing alert recipient delivery abandoned.",
				"listing_event_id", eventID,
				"user_id", userID,
				"attempts", row.Attempts,
				"last_error", msg,
			)
		}
		return nil
	}
	if existing.SentAt != nil {
		return nil
	}
	existing.Attempts++
	existing.LastError = &msg
	if err := model.Save(ctx, &existing); err != nil {
		return err
	}
	if existing.Attempts >= listingAlertMaxRecipientDeliveryAttempts {
		slog.WarnContext(ctx, "Listing alert recipient delivery abandoned.",
			"listing_event_id", eventID,
			"user_id", userID,
			"attempts", existing.Attempts,
			"last_error", msg,
		)
	}
	return nil
}

func filterListingEventsByID(events []models.ListingEvent, ids map[int64]struct{}) []models.ListingEvent {
	if len(ids) == 0 {
		return nil
	}
	out := make([]models.ListingEvent, 0, len(ids))
	for _, event := range events {
		if _, ok := ids[event.ID]; ok {
			out = append(out, event)
		}
	}
	return out
}

func listingEventIDSet(ids []int64) map[int64]struct{} {
	set := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}
