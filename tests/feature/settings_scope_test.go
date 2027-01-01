package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSaveTeamListingAlertScopeRollsBackTeamOnSyncFailure(t *testing.T) {
	client := tests.New(t)
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertScope = models.ListingAlertScopeAll
	})

	team.ListingAlertScope = models.ListingAlertScopeSelected
	err := actions.SaveTeamListingAlertScope(client.Context(), &team, nil, []int64{9_999_999_999}, nil)
	if err == nil {
		t.Fatal("expected sync failure for unknown monitored ip")
	}

	reloaded, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ListingAlertScope != models.ListingAlertScopeAll {
		t.Fatalf("team scope = %q, want rolled back to all", reloaded.ListingAlertScope)
	}
}

func TestSettingsListingAlertScopeRejectsZeroIDs(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	signedIn := client.ActingAs(&user)
	before, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/settings", url.Values{
		"listing_alert_emails":                  {"true"},
		"listing_alert_scope":                   {models.ListingAlertScopeSelected},
		"listing_alert_scope_monitored_ip_id[]": {"0"},
	})
	after, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.ListingAlertScope != before.ListingAlertScope {
		t.Fatal("invalid scope id must not save team scope")
	}
}
