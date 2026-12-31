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

func TestHasListingSyncPendingWithoutWatermark(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.70", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	rc := "127.0.0.2"
	first := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when, ReturnCode: &rc}
	if err := model.CreateRelated(client.Context(), &ip, &first, "checks"); err != nil {
		t.Fatal(err)
	}
	second := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when.Add(time.Minute), ReturnCode: &rc}
	if err := model.CreateRelated(client.Context(), &ip, &second, "checks"); err != nil {
		t.Fatal(err)
	}

	pending, err := actions.HasListingSyncPendingForTest(client.Context(), ip.MorphName(), ip.ID, zen.ID, second.ID)
	if err != nil || !pending {
		t.Fatalf("older checks without watermark should be pending: pending=%v err=%v", pending, err)
	}
}

func TestHasListingSyncPendingIncompleteWatermark(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.72", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	rc := "127.0.0.2"
	first := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when, ReturnCode: &rc}
	second := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when.Add(time.Minute), ReturnCode: &rc}
	for _, c := range []models.BlocklistCheck{first, second} {
		if err := model.CreateRelated(client.Context(), &ip, &c, "checks"); err != nil {
			t.Fatal(err)
		}
	}
	if err := actions.NoteListingSyncFailedForTest(client.Context(), ip.MorphName(), ip.ID, zen.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	third := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Clean, CheckedAt: when.Add(2 * time.Minute)}
	if err := model.CreateRelated(client.Context(), &ip, &third, "checks"); err != nil {
		t.Fatal(err)
	}
	pending, err := actions.HasListingSyncPendingForTest(client.Context(), ip.MorphName(), ip.ID, zen.ID, third.ID)
	if err != nil || !pending {
		t.Fatalf("incomplete watermark should leave sync pending: pending=%v err=%v", pending, err)
	}
}

func TestHasListingSyncPendingFirstCheckNotPending(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	team := client.Create(factories.Team)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.71", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	check := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: date.Now(client.Context())}
	if err := model.CreateRelated(client.Context(), &ip, &check, "checks"); err != nil {
		t.Fatal(err)
	}

	pending, err := actions.HasListingSyncPendingForTest(client.Context(), ip.MorphName(), ip.ID, zen.ID, check.ID)
	if err != nil || pending {
		t.Fatalf("first check on a target should not be pending: pending=%v err=%v", pending, err)
	}
}
