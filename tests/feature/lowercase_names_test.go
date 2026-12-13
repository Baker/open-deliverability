package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestLowercaseNamesFoldsStoredNames(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	description := "Edge Pool"
	kept := models.Group{TeamID: team.ID, Name: "shared", Description: &description}
	folded := models.Group{TeamID: team.ID, Name: "KMTA Shared"}
	if err := model.Create(client.Context(), &kept); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &folded); err != nil {
		t.Fatal(err)
	}
	monitorIP(t, client, team, "203.0.113.10", "ipv4", "Edge")
	monitorIP(t, client, team, "203.0.113.11", "ipv4", "")
	monitorDomain(t, client, team, "omega.example", "Ωmail")
	monitorDomain(t, client, team, "news.example", "news")

	if err := migrations.LowercaseNames(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("groups", db.Values{"id": kept.ID, "name": "shared", "description": "Edge Pool"})
	client.AssertDatabaseHas("groups", db.Values{"id": folded.ID, "name": "kmta shared"})
	client.AssertDatabaseHas("monitored_ips", db.Values{"team_id": team.ID, "address": "203.0.113.10", "label": "edge"})
	client.AssertDatabaseHas("monitored_ips", db.Values{"team_id": team.ID, "address": "203.0.113.11", "label": ""})
	client.AssertDatabaseHas("monitored_domains", db.Values{"team_id": team.ID, "domain": "omega.example", "label": "ωmail"})
	client.AssertDatabaseHas("monitored_domains", db.Values{"team_id": team.ID, "domain": "news.example", "label": "news"})
}
