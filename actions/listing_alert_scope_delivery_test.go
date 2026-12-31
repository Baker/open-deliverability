package actions_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/dnsbl"
	"app/models"
	"app/tests"
)

func TestSyncListingAlertDeliveryForScopeSuppressedEmpty(t *testing.T) {
	client := tests.New(t)
	if err := actions.SyncListingAlertDeliveryForScopeSuppressedForTest(client.Context(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestUpsertListingAlertDeliveryIgnoresUnknownState(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, "monitored_ip", 1, 1, models.ListingAlertStateUnknown, date.Now(ctx)); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateListingAlertDeliveryStateIgnoresUnknownAndMissingRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if err := actions.UpdateListingAlertDeliveryStateForTest(ctx, "monitored_ip", 1, 1, models.ListingAlertStateUnknown); err != nil {
		t.Fatal(err)
	}
	if err := actions.UpdateListingAlertDeliveryStateForTest(ctx, "monitored_ip", 1, 1, models.ListingAlertStateClear); err != nil {
		t.Fatal(err)
	}
}

func TestSyncListingAlertDeliveryForScopeSuppressedUpdatesExistingRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.212", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, now); err != nil {
		t.Fatal(err)
	}
	check := models.BlocklistCheck{
		BlocklistID: zen.ID,
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		Status:      dnsbl.Clean,
		CheckedAt:   now,
	}
	if err := model.Create(ctx, &check); err != nil {
		t.Fatal(err)
	}
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now.Add(-time.Hour), DetectedAt: now.Add(-time.Hour),
	}
	if err := actions.SyncListingAlertDeliveryForScopeSuppressedForTest(ctx, []models.ListingEvent{listed}); err != nil {
		t.Fatal(err)
	}
	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.LastState == models.ListingAlertStateListed {
		t.Fatalf("LastState = %q, want reconciled away from listed", delivery.LastState)
	}
	if err := actions.UpdateListingAlertDeliveryStateForTest(ctx, ip.MorphName(), ip.ID, zen.ID, delivery.LastState); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateListingAlertDeliveryStateNoOpWhenUnchanged(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.213", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, now); err != nil {
		t.Fatal(err)
	}
	if err := actions.UpdateListingAlertDeliveryStateForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed); err != nil {
		t.Fatal(err)
	}
}

func TestUpsertListingAlertDeliveryUpdatesExistingRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.214", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t0 := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, t0); err != nil {
		t.Fatal(err)
	}
	t1 := t0.Add(time.Hour)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, t1); err != nil {
		t.Fatal(err)
	}
	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.LastState != models.ListingAlertStateClear {
		t.Fatalf("LastState = %q, want clear", delivery.LastState)
	}
	if delivery.DeliveredAt.Sub(t1) > time.Second || t1.Sub(delivery.DeliveredAt) > time.Second {
		t.Fatalf("DeliveredAt = %v, want ~%v", delivery.DeliveredAt, t1)
	}
}
