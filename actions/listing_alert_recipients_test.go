package actions_test

import (
	"errors"
	"testing"
	"time"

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
	row := models.ListingAlertRecipientDelivery{ListingEventID: event.ID, UserID: userA.ID, SentAt: &now}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}
	ok, err = actions.ListingAlertAllRecipientsDeliveredForTest(ctx, []int64{event.ID}, users)
	if err != nil || ok {
		t.Fatalf("want still pending for user b, ok=%v err=%v", ok, err)
	}
	sentB := now
	if err := model.Create(ctx, &models.ListingAlertRecipientDelivery{
		ListingEventID: event.ID, UserID: userB.ID, SentAt: &sentB,
	}); err != nil {
		t.Fatal(err)
	}
	ok, err = actions.ListingAlertAllRecipientsDeliveredForTest(ctx, []int64{event.ID}, users)
	if err != nil || !ok {
		t.Fatalf("want all delivered, ok=%v err=%v", ok, err)
	}

	userC := client.Create(factories.User, func(u *models.User) { u.CurrentTeamID = &team.ID })
	usersWithStraggler := append(users, userC)
	ok, err = actions.ListingAlertAllRecipientsDeliveredForTest(ctx, []int64{event.ID}, usersWithStraggler)
	if err != nil || ok {
		t.Fatalf("undelivered straggler keeps event open: ok=%v err=%v", ok, err)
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

func TestListingAlertRecipientDeliveryIdempotentAndAttemptCap(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	user := client.Create(factories.User, func(u *models.User) { u.CurrentTeamID = &team.ID })
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.101", LastStatus: "unknown"}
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
	if err := actions.NoteListingAlertRecipientDeliveryFailureForTest(ctx, []int64{event.ID}, user.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := actions.NoteListingAlertRecipientDeliveryFailureForTest(ctx, []int64{event.ID}, user.ID, errors.New("smtp")); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < actions.ListingAlertMaxRecipientDeliveryAttemptsForTest(); i++ {
		if err := actions.NoteListingAlertRecipientDeliveryFailureForTest(ctx, []int64{event.ID}, user.ID, errors.New("smtp")); err != nil {
			t.Fatal(err)
		}
	}
	done, err := actions.ListingAlertRecipientDeliveryCompleteForTest(ctx, event.ID, user.ID)
	if err != nil || !done {
		t.Fatalf("want cap to mark recipient complete: done=%v err=%v", done, err)
	}

	event2 := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now.Add(time.Minute), DetectedAt: now.Add(time.Minute),
	}
	if err := model.Create(ctx, &event2); err != nil {
		t.Fatal(err)
	}
	if err := actions.RecordListingAlertRecipientDeliveriesForTest(ctx, []int64{event2.ID}, user.ID, now); err != nil {
		t.Fatal(err)
	}
	if err := actions.RecordListingAlertRecipientDeliveriesForTest(ctx, []int64{event2.ID}, user.ID, now); err != nil {
		t.Fatalf("duplicate delivery insert should be ignored: %v", err)
	}
	pending, err := actions.ListingAlertPendingEventIDsForUserForTest(ctx, user.ID, []int64{event.ID, event2.ID})
	if err != nil || len(pending) != 0 {
		t.Fatalf("delivered events should not be pending: %+v err=%v", pending, err)
	}
}
