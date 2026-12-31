package actions_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPlanListingAlertBucketGroupedLine(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.81", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rc := "127.0.0.2"
	if err := model.Create(ctx, &models.BlocklistCheck{
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		BlocklistID: zen.ID,
		Status:      "listed",
		CheckedAt:   date.Now(ctx),
		ReturnCode:  &rc,
	}); err != nil {
		t.Fatal(err)
	}

	now := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, now.Add(-7*time.Hour), nil); err != nil {
		t.Fatal(err)
	}

	bucket := []models.ListingEvent{
		{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        models.ListingEventListed,
			Source:      models.ListingEventSourceLive,
			OccurredAt:  now,
			DetectedAt:  now,
			Blocklist:   &zen,
		},
		{
			TargetType:  ip.MorphName(),
			TargetID:    ip.ID,
			BlocklistID: zen.ID,
			Kind:        models.ListingEventDelisted,
			Source:      models.ListingEventSourceLive,
			OccurredAt:  now,
			DetectedAt:  now,
			Blocklist:   &zen,
		},
	}
	monitors := map[string]actions.MonitorRefForTest{
		actions.MonitorKeyForTest(ip.MorphName(), ip.ID): {TeamID: team.ID, Target: ip.Address},
	}

	shouldSend, headline, sendCount, _, err := actions.PlanListingAlertBucketForTest(ctx, ip.MorphName(), ip.ID, zen.ID, bucket, monitors, now)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldSend || sendCount != 2 {
		t.Fatalf("send=%v count=%d", shouldSend, sendCount)
	}
	if !strings.Contains(headline, "listed 1 time") || !strings.Contains(headline, "delisted 1 time") {
		t.Fatalf("headline=%q", headline)
	}
}

func TestPlanListingAlertBucketSingleHeldDelistLatestCheckFailed(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.82", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	rc := "127.0.0.2"
	reason := "timeout"
	for _, row := range []struct {
		status string
		at     time.Time
	}{
		{"listed", now.Add(-8 * time.Hour)},
		{"error", now},
	} {
		check := models.BlocklistCheck{BlocklistID: zen.ID, Status: row.status, CheckedAt: row.at}
		if row.status == "error" {
			check.Error = &reason
		} else {
			check.ReturnCode = &rc
		}
		if err := model.CreateRelated(ctx, &ip, &check, "checks"); err != nil {
			t.Fatal(err)
		}
	}
	listedAt := now.Add(-8 * time.Hour)
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: listedAt, DetectedAt: listedAt,
	}
	if err := model.Create(ctx, &listed); err != nil {
		t.Fatal(err)
	}
	announcedID := listed.ID
	if err := model.Create(ctx, &models.ListingAlertDelivery{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		LastState: models.ListingAlertStateClear, DeliveredAt: now.Add(-7 * time.Hour),
		AnnouncedListingEventID: &announcedID,
	}); err != nil {
		t.Fatal(err)
	}
	delistAt := now.Add(-6 * time.Hour)
	bucket := []models.ListingEvent{
		{
			TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
			Kind: models.ListingEventDelisted, Source: models.ListingEventSourceLive,
			OccurredAt: delistAt, DetectedAt: delistAt, Blocklist: &zen,
		},
	}
	monitors := map[string]actions.MonitorRefForTest{
		actions.MonitorKeyForTest(ip.MorphName(), ip.ID): {TeamID: team.ID, Target: ip.Address},
	}
	shouldSend, headline, _, _, err := actions.PlanListingAlertBucketForTest(ctx, ip.MorphName(), ip.ID, zen.ID, bucket, monitors, now)
	if err != nil {
		t.Fatal(err)
	}
	if !shouldSend {
		t.Fatal("expected send")
	}
	if !strings.Contains(headline, "latest check failed") {
		t.Fatalf("headline=%q", headline)
	}
}

func TestPlanListingAlertBucketUnannouncedDelistSuppressed(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.88", LastStatus: "clear"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, now.Add(-7*time.Hour), nil); err != nil {
		t.Fatal(err)
	}
	delistAt := now.Add(-time.Hour)
	bucket := []models.ListingEvent{{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventDelisted, Source: models.ListingEventSourceLive,
		OccurredAt: delistAt, DetectedAt: delistAt, Blocklist: &zen,
	}}
	monitors := map[string]actions.MonitorRefForTest{
		actions.MonitorKeyForTest(ip.MorphName(), ip.ID): {TeamID: team.ID, Target: ip.Address},
	}
	shouldSend, _, sendCount, _, err := actions.PlanListingAlertBucketForTest(ctx, ip.MorphName(), ip.ID, zen.ID, bucket, monitors, now)
	if err != nil {
		t.Fatal(err)
	}
	if shouldSend || sendCount != 0 {
		t.Fatalf("unannounced delist should be suppressed: send=%v count=%d", shouldSend, sendCount)
	}
}
