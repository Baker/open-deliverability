package migrations

import (
	"context"

	"go.laravel.com/db"
)

// ListingAlertEmailsDeployBackfill marks pre-existing listing_events as already notified
// so stale-claim reclaim cannot email deploy-era history.
func ListingAlertEmailsDeployBackfill(ctx context.Context) error {
	_, err := db.From(ctx).ExecContext(ctx, `UPDATE listing_events SET notified_at = CURRENT_TIMESTAMP, digest_sent_at = CURRENT_TIMESTAMP WHERE notified_at IS NULL`)
	return err
}

// ListingAlertEmailsSeedSyncWatermarks inserts a watermark per target/blocklist for checks
// that already existed at deploy time.
func ListingAlertEmailsSeedSyncWatermarks(ctx context.Context) error {
	_, err := db.From(ctx).ExecContext(ctx, `
		INSERT INTO listing_sync_watermarks (target_type, target_id, blocklist_id, last_synced_check_id, last_synced_at, created_at, updated_at)
		SELECT target_type, target_id, blocklist_id, MAX(id), MAX(checked_at), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM blocklist_checks
		GROUP BY target_type, target_id, blocklist_id`)
	return err
}

func listingAlertEmailsDeployData(ctx context.Context) error {
	if err := ListingAlertEmailsDeployBackfill(ctx); err != nil {
		return err
	}
	return ListingAlertEmailsSeedSyncWatermarks(ctx)
}
