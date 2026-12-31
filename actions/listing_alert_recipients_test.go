package actions_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestListingAlertAllRecipientsDelivered(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	userA := client.Create(factories.User, func(u *models.User) { u.CurrentTeamID = &team.ID })
	userB := client.Create(factories.User, func(u *models.User) { u.CurrentTeamID = &team.ID })
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.99", LastStatus: "unknown"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	event := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	users := []models.User{userA, userB}
	ok, err := actions.ListingAlertAllRecipientsDeliveredForTest(ctx, []int64{event.ID}, users)
	if err != nil || ok {
		t.Fatalf("want pending delivery, ok=%v err=%v", ok, err)
	}
	row := models.ListingAlertRecipientDelivery{ListingEventID: event.ID, UserID: userA.ID, SentAt: now}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}
	ok, err = actions.ListingAlertAllRecipientsDeliveredForTest(ctx, []int64{event.ID}, users)
	if err != nil || ok {
		t.Fatalf("want still pending for user b, ok=%v err=%v", ok, err)
	}
	if err := model.Create(ctx, &models.ListingAlertRecipientDelivery{
		ListingEventID: event.ID, UserID: userB.ID, SentAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	ok, err = actions.ListingAlertAllRecipientsDeliveredForTest(ctx, []int64{event.ID}, users)
	if err != nil || !ok {
		t.Fatalf("want all delivered, ok=%v err=%v", ok, err)
	}

	pending, err := actions.ListingAlertPendingRecipientsForTest(ctx, nil, users)
	if err != nil || len(pending) != 2 {
		t.Fatalf("no events means everyone pending: %+v err=%v", pending, err)
	}
	pending, err = actions.ListingAlertPendingRecipientsForTest(ctx, []int64{event.ID}, users)
	if err != nil || len(pending) != 0 {
		t.Fatalf("both users delivered: %+v err=%v", pending, err)
	}
}
