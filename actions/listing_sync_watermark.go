package actions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func hasListingSyncPending(ctx context.Context, targetType string, targetID, blocklistID, newCheckID int64) (bool, error) {
	watermark, ok, err := loadListingSyncWatermark(ctx, targetType, targetID, blocklistID)
	if err != nil {
		return false, err
	}
	prev, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", targetType).
		WhereEq("target_id", targetID).
		WhereEq("blocklist_id", blocklistID).
		WhereLt("id", newCheckID).
		Latest("id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	syncedThrough := int64(0)
	if ok {
		syncedThrough = watermark.LastSyncedCheckID
	}
	if syncedThrough >= prev.ID {
		return false, nil
	}
	if !ok {
		count, err := model.Query[models.ListingEvent]().
			WhereEq("target_type", targetType).
			WhereEq("target_id", targetID).
			WhereEq("blocklist_id", blocklistID).
			Count(ctx)
		if err != nil {
			return false, err
		}
		return count > 0, nil
	}
	return true, nil
}

func recoverySinceTime(ctx context.Context, targetType string, targetID, blocklistID int64) (time.Time, bool, error) {
	watermark, ok, err := loadListingSyncWatermark(ctx, targetType, targetID, blocklistID)
	if err != nil || !ok || watermark.LastSyncedCheckID == 0 {
		return time.Time{}, false, err
	}
	check, err := model.Find[models.BlocklistCheck](ctx, watermark.LastSyncedCheckID)
	if err != nil {
		if db.IsNotFound(err) {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	return check.CheckedAt, true, nil
}

func loadListingSyncWatermark(ctx context.Context, targetType string, targetID, blocklistID int64) (models.ListingSyncWatermark, bool, error) {
	row, err := model.Query[models.ListingSyncWatermark]().
		WhereEq("target_type", targetType).
		WhereEq("target_id", targetID).
		WhereEq("blocklist_id", blocklistID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.ListingSyncWatermark{}, false, nil
		}
		return models.ListingSyncWatermark{}, false, err
	}
	return row, true, nil
}

func noteListingSyncFailed(ctx context.Context, targetType string, targetID, blocklistID, newCheckID int64) error {
	prev, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", targetType).
		WhereEq("target_id", targetID).
		WhereEq("blocklist_id", blocklistID).
		WhereLt("id", newCheckID).
		Latest("id").
		First(ctx)
	syncedThrough := int64(0)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}
	} else {
		syncedThrough = prev.ID
	}
	existing, ok, err := loadListingSyncWatermark(ctx, targetType, targetID, blocklistID)
	if err != nil {
		return err
	}
	if ok && existing.LastSyncedCheckID >= syncedThrough {
		return nil
	}
	if ok {
		existing.LastSyncedCheckID = syncedThrough
		return model.Save(ctx, &existing)
	}
	return model.Create(ctx, &models.ListingSyncWatermark{
		TargetType:        targetType,
		TargetID:          targetID,
		BlocklistID:       blocklistID,
		LastSyncedCheckID: syncedThrough,
		LastSyncedAt:      time.Time{},
	})
}

func setListingSyncWatermark(ctx context.Context, targetType string, targetID, blocklistID, checkID int64, syncedAt time.Time) error {
	existing, ok, err := loadListingSyncWatermark(ctx, targetType, targetID, blocklistID)
	if err != nil {
		return err
	}
	if ok {
		existing.LastSyncedCheckID = checkID
		existing.LastSyncedAt = syncedAt
		return model.Save(ctx, &existing)
	}
	return model.Create(ctx, &models.ListingSyncWatermark{
		TargetType:        targetType,
		TargetID:          targetID,
		BlocklistID:       blocklistID,
		LastSyncedCheckID: checkID,
		LastSyncedAt:      syncedAt,
	})
}
