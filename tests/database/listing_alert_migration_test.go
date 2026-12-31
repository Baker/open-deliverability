package database_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestMigration027DeployReplaySQL(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if _, err := db.Table("listing_event_sync_pending").Count(ctx); err != nil {
		t.Fatalf("listing_event_sync_pending: %v", err)
	}
	if _, err := db.Table("listing_alert_deliveries").Count(ctx); err != nil {
		t.Fatalf("listing_alert_deliveries: %v", err)
	}
	cols, err := db.From(ctx).QueryContext(ctx, "PRAGMA table_info(listing_events)")
	if err != nil {
		t.Fatal(err)
	}
	defer cols.Close()
	foundDigest := false
	for cols.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if err := cols.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		if name == "digest_sent_at" {
			foundDigest = true
		}
	}
	if !foundDigest {
		t.Fatal("listing_events.digest_sent_at missing from migration 000027")
	}
}
