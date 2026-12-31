package actions

import (
	"context"

	"go.laravel.com/db"
)

func hasListingSyncPending(ctx context.Context, targetType string, targetID, blocklistID int64) (bool, error) {
	return db.Table("listing_event_sync_pending").
		WhereEq("target_type", targetType).
		WhereEq("target_id", targetID).
		WhereEq("blocklist_id", blocklistID).
		Exists(ctx)
}

func markListingSyncPending(ctx context.Context, targetType string, targetID, blocklistID int64) error {
	err := db.Table("listing_event_sync_pending").Insert(ctx, db.Values{
		"target_type":  targetType,
		"target_id":    targetID,
		"blocklist_id": blocklistID,
	})
	if err != nil && db.IsUniqueViolation(err) {
		return nil
	}
	return err
}

func clearListingSyncPending(ctx context.Context, targetType string, targetID, blocklistID int64) error {
	_, err := db.Table("listing_event_sync_pending").
		WhereEq("target_type", targetType).
		WhereEq("target_id", targetID).
		WhereEq("blocklist_id", blocklistID).
		Delete(ctx)
	return err
}
