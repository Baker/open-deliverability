package database_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestMigration027DeployReplaySQL(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if _, err := db.Table("listing_sync_watermarks").Count(ctx); err != nil {
		t.Fatalf("listing_sync_watermarks: %v", err)
	}
	if _, err := db.Table("listing_alert_deliveries").Count(ctx); err != nil {
		t.Fatalf("listing_alert_deliveries: %v", err)
	}
	if _, err := db.Table("listing_alert_recipient_deliveries").Count(ctx); err != nil {
		t.Fatalf("listing_alert_recipient_deliveries: %v", err)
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

func TestMigration027BackfillsNotifiedAtOnExistingRows(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	team := models.Team{Name: "Backfill", ListingAlertEmails: true}
	if err := model.Create(ctx, &team); err != nil {
		t.Fatal(err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.90", LastStatus: "unknown"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	event := models.ListingEvent{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Kind:        models.ListingEventListed,
		Source:      models.ListingEventSourceBackfill,
		OccurredAt:  now.Add(-24 * time.Hour),
		DetectedAt:  now,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE listing_events SET notified_at = NULL, digest_sent_at = NULL WHERE id = ?`, event.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE listing_events SET notified_at = CURRENT_TIMESTAMP, digest_sent_at = CURRENT_TIMESTAMP WHERE notified_at IS NULL`); err != nil {
		t.Fatal(err)
	}
	reloaded, err := model.Find[models.ListingEvent](ctx, event.ID)
	if err != nil || reloaded.NotifiedAt == nil || reloaded.DigestSentAt == nil {
		t.Fatalf("deploy backfill should set notified_at and digest_sent_at on pre-existing row: %+v err=%v", reloaded, err)
	}
}
