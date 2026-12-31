package feature_test

import (
	"fmt"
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
	cases := []struct {
		name string
		auth map[string]any
	}{
		{"empty auth", map[string]any{}},
		{"spf only", map[string]any{"spf": map[string]any{"result": "pass"}}},
		{"dkim without details", map[string]any{"spf": map[string]any{"result": "pass"}, "dkim": map[string]any{"valid": true}}},
	}
	for i, tc := range cases {
		address := models.SeedAddress{TeamID: team.ID, Address: fmt.Sprintf("trigger-nodkim-%d@seed.test", i), Active: true}
		if err := model.Create(client.Context(), &address); err != nil {
			t.Fatal(err)
		}
		test := models.SeedTest{
			TeamID: team.ID, SeedAddressID: address.ID, MessageID: fmt.Sprintf("<nodkim-%d@example.com>", i),
			FromAddress: "ada@example.com", Subject: "No DKIM " + tc.name, ReceivedAt: date.Now(client.Context()),
			Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(tc.auth), Status: "complete",
		}
		if err := model.Create(client.Context(), &test); err != nil {
			t.Fatal(err)
		}
		client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
			AssertProp("auth_alignment.from_domain", "example.com").
			AssertProp("auth_alignment.dkim", []any{}).
			AssertPropMissing("auth_alignment.authenticated_alignment")
	}
}

func TestSeedShowDMARCLookupFailedComparisonBasis(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-dmarc-fail@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<dmarc-fail@example.com>",
		FromAddress: "ada@example.com", Subject: "DMARC fail", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{
			"dmarc": map[string]any{"result": "temperror"},
			"spf":   map[string]any{"result": "pass", "sender": "x@example.com"},
		}),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("auth_alignment.comparison_basis", "DMARC lookup failed, alignment mode unknown").
		AssertProp("auth_alignment.auth_dmarc_display", "lookup failed").
		AssertProp("auth_alignment.spf_alignment_mode", "unknown")
}

func TestSeedShowDMARCInvalidRecordComparisonBasis(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-dmarc-invalid@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<dmarc-invalid@example.com>",
		FromAddress: "ada@example.com", Subject: "DMARC invalid", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{
			"dmarc": map[string]any{
				"result": "none",
				"error":  "record is missing a 'p' parameter",
			},
		}),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("auth_alignment.comparison_basis", "DMARC record is invalid, alignment mode unknown").
		AssertProp("auth_alignment.auth_dmarc_display", "invalid")
}

func TestSeedShowDMARCLookupFailedGridUsesLookupFailedNotNone(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-dmarc-none-fail@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<dmarc-none-fail@example.com>",
		FromAddress: "ada@example.com", Subject: "DMARC none temperror", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{
			"dmarc": map[string]any{"result": "none", "error": "lookup _dmarc.example.com: i/o timeout"},
		}),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("auth_alignment.auth_dmarc_display", "lookup failed")
}

func TestSeedShowIncludesFailedDKIMSignatureRow(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger-failed-dkim@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<failed-dkim@example.com>",
		FromAddress: "ada@example.com", Subject: "Failed DKIM", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{
			"DKIM-Signature": {"v=1; d=sendgrid.net; s=sg;"},
		}),
		AuthenticationResults: db.NewJSON(map[string]any{
			"dkim": map[string]any{
				"details": []any{
					map[string]any{"valid": false, "error": "signature verification failed"},
				},
			},
		}),
		Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("auth_alignment.dkim.0.failed", true).
		AssertProp("auth_alignment.dkim.0.domain", "sendgrid.net").
		AssertProp("auth_alignment.dkim.0.error", "signature verification failed").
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
