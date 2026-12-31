package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestSeedShowAuthAlignmentEmptyDKIMWhenNoDetails(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-nodkim@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<nodkim@example.com>",
		FromAddress: "ada@example.com", Subject: "No DKIM details", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{
			"spf":  map[string]any{"result": "pass"},
			"dkim": map[string]any{"valid": true},
		}),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("auth_alignment.from_domain", "example.com").
		AssertProp("auth_alignment.spf.result", "pass").
		AssertProp("auth_alignment.dkim", []any{}).
		AssertPropMissing("auth_alignment.authenticated_alignment")
}

func TestSeedShowIncludesAuthAlignment(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	auth := map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":        "none",
			"spf_domain":    "mail.example.co.uk",
			"spf_alignment": "s",
		},
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"domain": "example.co.uk", "valid": true},
			},
		},
	}
	headers := map[string][]string{
		"DKIM-Signature": {"v=1; d=example.co.uk; s=mx;"},
	}
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-align@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<alignment@example.com>",
		FromAddress: "ada@news.example.co.uk", Subject: "Alignment", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(headers), AuthenticationResults: db.NewJSON(auth), Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("auth_alignment.from_domain", "news.example.co.uk").
		AssertProp("auth_alignment.spf.result", "pass").
		AssertProp("auth_alignment.spf.aligned", "not_aligned").
		AssertProp("auth_alignment.spf.authenticated", true).
		AssertProp("auth_alignment.dkim.0.selector", "mx").
		AssertProp("auth_alignment.dkim.0.aligned", "aligned").
		AssertProp("auth_alignment.authenticated_alignment.dkim", true).
		AssertProp("auth_alignment.comparison_basis", "DMARC policy (SPF strict, DKIM relaxed)").
		AssertProp("test.authentication_results.dmarc.policy", "none")
}
