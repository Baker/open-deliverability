package actions_test

import (
	"strings"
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

func TestCurrentListStateUnknownWithoutChecks(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.98", LastStatus: "unknown"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, err := actions.CurrentListStateForTest(ctx, ip.MorphName(), ip.ID, zen.ID)
	if err != nil || state != models.ListingAlertStateUnknown {
		t.Fatalf("state=%q err=%v", state, err)
	}
}

func TestCurrentListStateNewestErrorKeepsListed(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.96", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	for _, row := range []struct {
		status string
		at     time.Time
	}{
		{dnsbl.Listed, now},
		{dnsbl.Error, now.Add(time.Hour)},
	} {
		check := models.BlocklistCheck{BlocklistID: zen.ID, Status: row.status, DurationMS: 1, CheckedAt: row.at}
		if row.status == dnsbl.Error {
			reason := "timed out"
			check.Error = &reason
		}
		if row.status == dnsbl.Listed {
			rc := "127.0.0.2"
			check.ReturnCode = &rc
		}
		if err := model.CreateRelated(ctx, &ip, &check, "checks"); err != nil {
			t.Fatal(err)
		}
	}
	state, err := actions.CurrentListStateForTest(ctx, ip.MorphName(), ip.ID, zen.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state == models.ListingAlertStateClear {
		t.Fatal("newest errored check must not read as clear")
	}
	if state != models.ListingAlertStateListed {
		t.Fatalf("state = %q, want listed", state)
	}
}

func TestCurrentListStateErrorThenClean(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.97", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	rc := "127.0.0.2"
	for _, row := range []struct {
		status string
		at     time.Time
	}{
		{dnsbl.Listed, now},
		{dnsbl.Error, now.Add(20 * time.Minute)},
		{dnsbl.Clean, now.Add(40 * time.Minute)},
	} {
		check := models.BlocklistCheck{BlocklistID: zen.ID, Status: row.status, DurationMS: 1, CheckedAt: row.at}
		if row.status == dnsbl.Error {
			reason := "timed out"
			check.Error = &reason
		}
		if row.status == dnsbl.Listed {
			check.ReturnCode = &rc
		}
		if err := model.CreateRelated(ctx, &ip, &check, "checks"); err != nil {
			t.Fatal(err)
		}
	}
	state, err := actions.CurrentListStateForTest(ctx, ip.MorphName(), ip.ID, zen.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state != models.ListingAlertStateListed {
		t.Fatalf("state = %q, want listed while delist is unconfirmed after one clean check", state)
	}
}

func TestPlanListingAlertBucketSkipsClearWhenNewestCheckErrored(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.96", LastStatus: "listed"}
	if err := model.Create(ctx, &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	rc := "127.0.0.2"
	for _, row := range []struct {
		status string
		at     time.Time
	}{
		{dnsbl.Listed, now},
		{dnsbl.Error, now.Add(time.Hour)},
	} {
		check := models.BlocklistCheck{BlocklistID: zen.ID, Status: row.status, DurationMS: 1, CheckedAt: row.at}
		if row.status == dnsbl.Error {
			reason := "timed out"
			check.Error = &reason
		} else {
			check.ReturnCode = &rc
		}
		if err := model.CreateRelated(ctx, &ip, &check, "checks"); err != nil {
			t.Fatal(err)
		}
	}
	if err := actions.UpsertListingAlertDeliveryForTest(ctx, ip.MorphName(), ip.ID, zen.ID, models.ListingAlertStateClear, now.Add(-7*time.Hour), nil); err != nil {
		t.Fatal(err)
	}
	flap := now.Add(2 * time.Hour)
	bucket := []models.ListingEvent{
		{
			TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
			Kind: models.ListingEventDelisted, Source: models.ListingEventSourceLive,
			OccurredAt: flap, DetectedAt: flap, Blocklist: &zen,
		},
		{
			TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
			Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
			OccurredAt: flap, DetectedAt: flap, Blocklist: &zen,
		},
	}
	monitors := map[string]actions.MonitorRefForTest{
		actions.MonitorKeyForTest(ip.MorphName(), ip.ID): {TeamID: team.ID, Target: ip.Address},
	}
	shouldSend, headline, _, lastState, err := actions.PlanListingAlertBucketForTest(ctx, ip.MorphName(), ip.ID, zen.ID, bucket, monitors, flap.Add(7*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !shouldSend {
		t.Fatal("expected send")
	}
	if strings.Contains(strings.ToLower(headline), "currently clear") {
		t.Fatalf("headline=%q", headline)
	}
	if lastState == models.ListingAlertStateClear {
		t.Fatal("plan must not record clear when newest check errored")
	}
}
