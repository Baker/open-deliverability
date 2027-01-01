package actions_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLoadListingAlertScopeAllMonitors(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	ok, err := actions.ListingScopeIncludesForTest(ctx, team, models.ListingEvent{
		TargetType: models.MonitoredIP{}.MorphName(),
		TargetID:   99,
	})
	if err != nil || !ok {
		t.Fatalf("all mode includes any monitor: ok=%v err=%v", ok, err)
	}
}

func TestLoadListingAlertScopeGroupPivot(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	team := client.Create(factories.Team)
	team.ListingAlertScope = models.ListingAlertScopeSelected
	if _, err := db.Table("teams").WhereEq("id", team.ID).Update(ctx, db.Values{
		"listing_alert_scope": models.ListingAlertScopeSelected,
	}); err != nil {
		t.Fatal(err)
	}
	inGroup := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.77", LastStatus: "unknown"}
	outside := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.78", LastStatus: "unknown"}
	if err := model.Create(ctx, &inGroup); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &outside); err != nil {
		t.Fatal(err)
	}
	group := models.Group{TeamID: team.ID, Name: "edge"}
	if err := model.Create(ctx, &group); err != nil {
		t.Fatal(err)
	}
	if err := model.AttachTo(ctx, &group, "ips", inGroup.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("listing_alert_scope_groups").Insert(ctx, db.Values{
		"team_id": team.ID, "group_id": group.ID,
	}); err != nil {
		t.Fatal(err)
	}

	ok, err := actions.ListingScopeIncludesForTest(ctx, team, models.ListingEvent{
		TargetType: models.MonitoredIP{}.MorphName(),
		TargetID:   inGroup.ID,
	})
	if err != nil || !ok {
		t.Fatalf("group member in scope: ok=%v err=%v", ok, err)
	}
	ok, err = actions.ListingScopeIncludesForTest(ctx, team, models.ListingEvent{
		TargetType: models.MonitoredIP{}.MorphName(),
		TargetID:   outside.ID,
	})
	if err != nil || ok {
		t.Fatalf("outside group out of scope: ok=%v err=%v", ok, err)
	}
}
