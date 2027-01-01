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
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, "monitored_ip", 1, 1, models.ListingAlertStateUnknown, date.Now(ctx), nil); err != nil {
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

func TestSyncListingAlertDeliveryAfterRecipientSendNoOps(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)
	if err := actions.SyncListingAlertDeliveryAfterRecipientSendForTest(ctx, now, false); err != nil {
		t.Fatal(err)
	}
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.222", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	if err := model.Create(ctx, &listed); err != nil {
		t.Fatal(err)
	}
	if err := actions.SyncListingAlertDeliveryAfterRecipientSendPlanForTest(
		ctx, ip.MorphName(), ip.ID, zen.ID, listed.ID, models.ListingAlertStateClear, now, false,
	); err != nil {
		t.Fatal(err)
	}
	n, err := model.Query[models.ListingAlertDelivery]().WhereEq("target_id", ip.ID).Count(ctx)
	if err != nil || n != 0 {
		t.Fatalf("partial clear sync must skip: rows=%d err=%v", n, err)
	}
	if err := actions.SyncListingAlertDeliveryAfterRecipientSendPlanForTest(
		ctx, ip.MorphName(), ip.ID, zen.ID, listed.ID, models.ListingAlertStateListed, now, false,
	); err != nil {
		t.Fatal(err)
	}
	n, err = model.Query[models.ListingAlertDelivery]().WhereEq("target_id", ip.ID).Count(ctx)
	if err != nil || n != 0 {
		t.Fatalf("unannounced partial listed sync must skip: rows=%d", n)
	}
}

func TestSyncListingAlertDeliveryAfterRecipientSendPartialFromRecipientRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	user := client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
	})
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.220", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	if err := model.Create(ctx, &listed); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.ListingAlertRecipientDelivery{
		ListingEventID: listed.ID,
		UserID:         user.ID,
		SentAt:         &now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := actions.SyncListingAlertDeliveryAfterRecipientSendPlanForTest(
		ctx, ip.MorphName(), ip.ID, zen.ID, listed.ID, models.ListingAlertStateListed, now, false,
	); err != nil {
		t.Fatal(err)
	}
	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.AnnouncedListingEventID == nil || *delivery.AnnouncedListingEventID != listed.ID {
		t.Fatalf("delivery = %+v", delivery)
	}
}

func TestSyncListingAlertDeliveryAfterRecipientSendFinalClear(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.219", LastStatus: "clear"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	if err := model.Create(ctx, &listed); err != nil {
		t.Fatal(err)
	}
	announced := listed.ID
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, now, &announced); err != nil {
		t.Fatal(err)
	}
	if err := actions.SyncListingAlertDeliveryAfterRecipientSendPlanForTest(
		ctx, ip.MorphName(), ip.ID, zen.ID, listed.ID, models.ListingAlertStateClear, now, true,
	); err != nil {
		t.Fatal(err)
	}
	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.LastState != models.ListingAlertStateClear || delivery.AnnouncedListingEventID != nil {
		t.Fatalf("delivery after final clear = %+v", delivery)
	}
}

func TestCurrentListStateWithoutChecks(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	state, err := actions.CurrentListStateForTest(ctx, "monitored_ip", 9999, 1)
	if err != nil {
		t.Fatal(err)
	}
	if state != models.ListingAlertStateUnknown {
		t.Fatalf("state=%q", state)
	}
	ok, err := actions.ListingEpisodeAnnouncedForTest(ctx, "monitored_ip", 9999, 1)
	if err != nil || ok {
		t.Fatalf("episodeAnnounced=%v err=%v", ok, err)
	}
}

func TestUpsertListingAlertDeliveryPartialNoAnnouncedNoOp(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if err := actions.UpsertListingAlertDeliveryPartialForTest(ctx, "monitored_ip", 1, 1, models.ListingAlertStateClear, nil); err != nil {
		t.Fatal(err)
	}
}

func TestUpsertListingAlertDeliveryPartialCreatesAnnouncedRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.218", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	if err := model.Create(ctx, &listed); err != nil {
		t.Fatal(err)
	}
	announced := listed.ID
	if err := actions.UpsertListingAlertDeliveryPartialForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, &announced); err != nil {
		t.Fatal(err)
	}
	if err := actions.UpsertListingAlertDeliveryPartialForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, &announced); err != nil {
		t.Fatal(err)
	}
	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.AnnouncedListingEventID == nil || delivery.DeliveredAt.IsZero() == false && delivery.DeliveredAt.After(now) {
		// partial row should not start cooldown yet
	}
	if delivery.AnnouncedListingEventID == nil || *delivery.AnnouncedListingEventID != listed.ID {
		t.Fatalf("delivery = %+v", delivery)
	}
	if !delivery.DeliveredAt.IsZero() {
		t.Fatalf("partial create should leave DeliveredAt zero, got %v", delivery.DeliveredAt)
	}
}

func TestListingOpenEpisodeWithoutRecipientNotAnnounced(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.221", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	rc := "127.0.0.2"
	if err := model.Create(ctx, &models.BlocklistCheck{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Status: "listed", CheckedAt: now, ReturnCode: &rc,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	ok, err := actions.ListingEpisodeAnnouncedForTest(ctx, ip.MorphName(), ip.ID, zen.ID)
	if err != nil || ok {
		t.Fatalf("episodeAnnounced=%v err=%v", ok, err)
	}
}

func TestListingEpisodeAnnouncedFromRecipientOnly(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	user := client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
	})
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.217", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	if err := model.Create(ctx, &listed); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.ListingAlertRecipientDelivery{
		ListingEventID: listed.ID,
		UserID:         user.ID,
		SentAt:         &now,
	}); err != nil {
		t.Fatal(err)
	}
	ok, err := actions.ListingEpisodeAnnouncedForTest(ctx, ip.MorphName(), ip.ID, zen.ID)
	if err != nil || !ok {
		t.Fatalf("episodeAnnounced=%v err=%v", ok, err)
	}
}

func TestSyncListingAlertDeliveryForScopeSuppressedSkipsUnannouncedRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.215", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, now, nil); err != nil {
		t.Fatal(err)
	}
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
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
	if delivery.LastState != models.ListingAlertStateClear {
		t.Fatalf("unannounced suppress must not reconcile LastState to listed: %+v", delivery)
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
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now.Add(-time.Hour), DetectedAt: now.Add(-time.Hour),
	}
	if err := model.Create(ctx, &listed); err != nil {
		t.Fatal(err)
	}
	announced := listed.ID
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, now, &announced); err != nil {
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
	suppressed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now.Add(-time.Minute), DetectedAt: now.Add(-time.Minute),
	}
	if err := actions.SyncListingAlertDeliveryForScopeSuppressedForTest(ctx, []models.ListingEvent{suppressed}); err != nil {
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
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, now, nil); err != nil {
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
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateListed, t0, nil); err != nil {
		t.Fatal(err)
	}
	t1 := t0.Add(time.Hour)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, t1, nil); err != nil {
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
