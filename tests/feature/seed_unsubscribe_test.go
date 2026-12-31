package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func seedUnsubscribeTest(t *testing.T, client *laraveltest.Client, user models.User, team models.Team, subject string, headers map[string][]string, auth map[string]any) models.SeedTest {
	t.Helper()
	address := models.SeedAddress{TeamID: team.ID, Address: fmt.Sprintf("unsub-%s@seed.test", slug(subject)), Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: fmt.Sprintf("<%s@example.com>", slug(subject)),
		FromAddress: "news@example.com", Subject: subject, ReceivedAt: date.Now(client.Context()),
		AuthenticationResults: db.NewJSON(auth), Status: "complete",
	}
	if headers != nil {
		test.Headers = db.NewJSON(headers)
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	return test
}

func slug(s string) string {
	out := ""
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out += string(r)
		}
	}
	if out == "" {
		return "x"
	}
	return out
}

func dkimPassAuthSigned(headersSigned []any) map[string]any {
	return map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "domain": "example.com", "headers_signed": headersSigned},
			},
		},
	}
}

func TestSeedShowUnsubscribePass(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub pass", map[string][]string{
		"List-Unsubscribe":      {"<mailto:a@example.com>, <https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}, dkimPassAuthSigned([]any{"from", "list-unsubscribe", "list-unsubscribe-post"}))
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.status", "pass").
		AssertProp("unsubscribe_check.label", "One-click unsubscribe")
}

func TestSeedShowUnsubscribeAbsent(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub absent", map[string][]string{"Subject": {"Hi"}}, map[string]any{})
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "absent").
		AssertProp("unsubscribe_check.label", "Needs attention")
}

func TestSeedShowUnsubscribeMalformed(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub malformed", map[string][]string{
		"List-Unsubscribe": {"https://example.com/no-brackets"},
	}, map[string]any{})
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "malformed")
}

func TestSeedShowUnsubscribeMailtoOnly(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub mailto", map[string][]string{
		"List-Unsubscribe": {"<mailto:unsub@example.com>"},
	}, map[string]any{})
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "mailto_only")
}

func TestSeedShowUnsubscribeHTTPOOnly(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub http", map[string][]string{
		"List-Unsubscribe": {"<http://example.com/unsub>"},
	}, map[string]any{})
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "http_only")
}

func TestSeedShowUnsubscribePostOneClickCaseInsensitive(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub post case", map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"list-unsubscribe=one-click"},
	}, dkimPassAuthSigned([]any{"list-unsubscribe", "list-unsubscribe-post"}))
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.status", "pass")
}

func TestSeedShowUnsubscribeMissingOneClick(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub no post", map[string][]string{
		"List-Unsubscribe": {"<https://example.com/unsub>"},
	}, map[string]any{})
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "missing_one_click")
}

func TestSeedShowUnsubscribeDKIMUnsigned(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub dkim unsigned", map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}, dkimPassAuthSigned([]any{"list-unsubscribe"}))
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "dkim_unsigned").
		AssertSee("List-Unsubscribe-Post")
}

func TestSeedShowUnsubscribeDKIMMixedCaseHeadersSigned(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	test := seedUnsubscribeTest(t, client, user, team, "Unsub dkim mixed", map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}, dkimPassAuthSigned([]any{"list-unsubscribe:List-Unsubscribe-POST"}))
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.status", "pass")
}

func TestSeedShowUnsubscribeFailedDKIMStillWarns(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid":          false,
					"error":          "signature verification failed",
					"headers_signed": []any{"List-Unsubscribe", "List-Unsubscribe-Post"},
				},
			},
		},
	}
	test := seedUnsubscribeTest(t, client, user, team, "Unsub fail dkim", map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}, auth)
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "dkim_no_passing")
}

func TestSeedShowUnsubscribeSplitDKIMSignaturesWarn(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "headers_signed": []any{"list-unsubscribe"}},
				map[string]any{"valid": true, "headers_signed": []any{"list-unsubscribe-post"}},
			},
		},
	}
	test := seedUnsubscribeTest(t, client, user, team, "Unsub dkim split", map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}, auth)
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.warning_code", "dkim_unsigned").
		AssertProp("unsubscribe_check.message", "One-click headers are present, but a passing DKIM signature does not cover List-Unsubscribe-Post.")
}

func TestSeedShowUnsubscribeDKIMHeadersSignedUnknownNeutral(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	auth := map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "domain": "example.com"},
			},
		},
	}
	test := seedUnsubscribeTest(t, client, user, team, "Unsub dkim unknown", map[string][]string{
		"List-Unsubscribe":      {"<https://example.com/unsub>"},
		"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
	}, auth)
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.status", "unknown").
		AssertProp("unsubscribe_check.label", "One-click headers present").
		AssertPropMissing("unsubscribe_check.warning_code")
}

func TestSeedShowUnsubscribeTooManyHeadersNeutral(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	headers := map[string][]string{}
	for i := 0; i < 100; i++ {
		headers[fmt.Sprintf("Hdr-%d", i)] = []string{"v"}
	}
	test := seedUnsubscribeTest(t, client, user, team, "Unsub header cap", headers, map[string]any{})
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.status", "unknown").
		AssertSee("too many headers")
}

func TestSeedShowUnsubscribeNotRecorded(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "unsub-notrec@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<notrec@example.com>",
		FromAddress: "news@example.com", Subject: "Unsub not recorded", ReceivedAt: date.Now(client.Context()),
		AuthenticationResults: db.NewJSON(map[string]any{"headers_recorded": false}), Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("unsubscribe_check.status", "not_recorded").
		AssertProp("unsubscribe_check.label", "Not recorded").
		AssertPropMissing("unsubscribe_check.warning_code")
}
