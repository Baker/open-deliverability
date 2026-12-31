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

func TestSplitScopeSkippedSuppressesDelistWithoutAnnouncedEpisode(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.99", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	blocklist, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, blocklist.ID, models.ListingAlertStateListed, now, nil); err != nil {
		t.Fatal(err)
	}
	delist := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: blocklist.ID,
		Kind: models.ListingEventDelisted, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	suppress, closing, err := actions.SplitScopeSkippedForTest(ctx, []models.ListingEvent{delist})
	if err != nil {
		t.Fatal(err)
	}
	if len(closing) != 0 || len(suppress) != 1 {
		t.Fatalf("suppress=%+v closing=%+v", suppress, closing)
	}
}

func TestSplitScopeSkippedClosingDelistOnlyWithDeliveryRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.94", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Seed("blocklists")
	blocklist, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	listedAnnounced := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: blocklist.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	if err := model.Create(ctx, &listedAnnounced); err != nil {
		t.Fatal(err)
	}
	announcedID := listedAnnounced.ID
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, blocklist.ID, models.ListingAlertStateListed, now, &announcedID); err != nil {
		t.Fatal(err)
	}
	delist := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: blocklist.ID,
		Kind: models.ListingEventDelisted, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	listed := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: blocklist.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		OccurredAt: now, DetectedAt: now,
	}
	suppress, closing, err := actions.SplitScopeSkippedForTest(ctx, []models.ListingEvent{delist, listed})
	if err != nil {
		t.Fatal(err)
	}
	if len(closing) != 1 || closing[0].Kind != models.ListingEventDelisted {
		t.Fatalf("closing = %+v", closing)
	}
	if len(suppress) != 1 || suppress[0].Kind != models.ListingEventListed {
		t.Fatalf("suppress = %+v", suppress)
	}
}
