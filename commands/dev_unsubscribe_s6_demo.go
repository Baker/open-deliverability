package commands

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// DevUnsubscribeS6Demo seeds List-Unsubscribe screenshot fixtures through real models + presenter path.
type DevUnsubscribeS6Demo struct{}

func (*DevUnsubscribeS6Demo) Name() string { return "dev:unsubscribe-s6-demo" }
func (*DevUnsubscribeS6Demo) Description() string {
	return "Seed S6 List-Unsubscribe demo tests for screenshots (local only)"
}

func (*DevUnsubscribeS6Demo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("dev:unsubscribe-s6-demo only runs when APP_ENV is local")
	}

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(ctx)
	if err != nil {
		return fmt.Errorf("user@example.com not found (run dev:users first): %w", err)
	}
	if user.CurrentTeamID == nil {
		return fmt.Errorf("user@example.com has no current team")
	}
	teamID := *user.CurrentTeamID

	fixtures := []struct {
		key     string
		subject string
		headers map[string][]string
		auth    map[string]any
		omitHdr bool
	}{
		{
			key: "pass", subject: demoUnsubPassSubject,
			headers: map[string][]string{
				"List-Unsubscribe":      {"<mailto:unsub@example.com>, <https://example.com/unsub>"},
				"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
			},
			auth: demoUnsubPassAuth(),
		},
		{key: "absent", subject: demoUnsubAbsentSubject, headers: map[string][]string{"Subject": {"Hi"}}, auth: map[string]any{}},
		{key: "malformed", subject: demoUnsubMalformedSubject, headers: map[string][]string{"List-Unsubscribe": {"https://example.com"}}, auth: map[string]any{}},
		{key: "mailto_only", subject: demoUnsubMailtoSubject, headers: map[string][]string{"List-Unsubscribe": {"<mailto:unsub@example.com>"}}, auth: map[string]any{}},
		{key: "http_only", subject: demoUnsubHTTPSubject, headers: map[string][]string{"List-Unsubscribe": {"<http://example.com/unsub>"}}, auth: map[string]any{}},
		{
			key: "no_one_click", subject: demoUnsubNoPostSubject,
			headers: map[string][]string{"List-Unsubscribe": {"<https://example.com/unsub>"}},
			auth:    map[string]any{},
		},
		{
			key: "dkim_headers_unknown", subject: demoUnsubDKIMUnknownSubject,
			headers: map[string][]string{
				"List-Unsubscribe":      {"<https://example.com/unsub>"},
				"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
			},
			auth: demoUnsubDKIMUnknownAuth(),
		},
		{
			key: "dkim_unsigned", subject: demoUnsubDKIMUnsignedSubject,
			headers: map[string][]string{
				"List-Unsubscribe":      {"<https://example.com/unsub>"},
				"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
			},
			auth: demoUnsubDKIMUnsignedAuth(),
		},
		{
			key: "dkim_no_passing", subject: demoUnsubDKIMNoPassingSubject,
			headers: map[string][]string{
				"List-Unsubscribe":      {"<https://example.com/unsub>"},
				"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
			},
			auth: demoUnsubDKIMNoPassingAuth(),
		},
		{
			key: "dkim_split", subject: demoUnsubDKIMSplitSubject,
			headers: map[string][]string{
				"List-Unsubscribe":      {"<https://example.com/unsub>"},
				"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
			},
			auth: demoUnsubDKIMSplitAuth(),
		},
		{
			key: "header_cap", subject: demoUnsubHeaderCapSubject,
			headers: demoUnsubHeaderCapHeaders(),
			auth:    map[string]any{},
		},
		{
			key: "clipped_value", subject: demoUnsubClippedSubject,
			headers: map[string][]string{
				"List-Unsubscribe":      {demoUnsubClippedListValue()},
				"List-Unsubscribe-Post": {"List-Unsubscribe=One-Click"},
			},
			auth: map[string]any{},
		},
		{
			key: "not_recorded", subject: demoUnsubNotRecordedSubject, omitHdr: true,
			auth: map[string]any{"headers_recorded": false},
		},
	}

	c.Line("S6 List-Unsubscribe demo seed tests (user team):")
	for _, fixture := range fixtures {
		test, err := upsertS6DemoTest(ctx, teamID, fixture.subject, fixture.auth, fixture.headers, fixture.omitHdr)
		if err != nil {
			return err
		}
		auth := test.AuthenticationResults.V
		check := actions.DiagnoseSeedUnsubscribe(
			test.Headers.V,
			auth,
			actions.SeedHeadersRecordedForUnsubscribe(auth, test.Headers.V),
		)
		c.Line(fmt.Sprintf("  %s=%d (%s)", fixture.key, test.ID, check.Status))
	}
	return nil
}

const (
	demoUnsubPassSubject          = "S6 demo — one-click pass"
	demoUnsubAbsentSubject        = "S6 demo — absent"
	demoUnsubMalformedSubject     = "S6 demo — malformed"
	demoUnsubMailtoSubject        = "S6 demo — mailto only"
	demoUnsubHTTPSubject          = "S6 demo — http only"
	demoUnsubNoPostSubject        = "S6 demo — no one-click post"
	demoUnsubDKIMUnknownSubject   = "S6 demo — dkim headers unknown"
	demoUnsubDKIMUnsignedSubject  = "S6 demo — dkim unsigned"
	demoUnsubDKIMNoPassingSubject = "S6 demo — dkim no passing"
	demoUnsubDKIMSplitSubject     = "S6 demo — dkim split"
	demoUnsubHeaderCapSubject     = "S6 demo — header cap"
	demoUnsubClippedSubject       = "S6 demo — clipped value"
	demoUnsubNotRecordedSubject   = "S6 demo — not recorded"

	demoUnsubStoredHeaderNamesCap      = 100
	demoUnsubStoredHeaderValueRunesCap = 2000
)

func demoUnsubPassAuth() map[string]any {
	return map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid":          true,
					"domain":         "example.com",
					"headers_signed": []any{"from", "list-unsubscribe", "list-unsubscribe-post"},
				},
			},
		},
	}
}

func demoUnsubDKIMUnknownAuth() map[string]any {
	return map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "domain": "example.com"},
			},
		},
	}
}

func demoUnsubDKIMUnsignedAuth() map[string]any {
	return map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid":          true,
					"domain":         "example.com",
					"headers_signed": []any{"list-unsubscribe"},
				},
			},
		},
	}
}

func demoUnsubDKIMNoPassingAuth() map[string]any {
	return map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{
					"valid":          false,
					"error":          "signature verification failed",
					"headers_signed": []any{"list-unsubscribe", "list-unsubscribe-post"},
				},
			},
		},
	}
}

func demoUnsubDKIMSplitAuth() map[string]any {
	return map[string]any{
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": true, "domain": "example.com", "headers_signed": []any{"list-unsubscribe"}},
				map[string]any{"valid": true, "domain": "example.org", "headers_signed": []any{"list-unsubscribe-post"}},
			},
		},
	}
}

func demoUnsubHeaderCapHeaders() map[string][]string {
	headers := map[string][]string{"Subject": {"S6 header cap"}}
	for i := 0; i < demoUnsubStoredHeaderNamesCap-1; i++ {
		headers[fmt.Sprintf("X-Cap-%d", i)] = []string{"1"}
	}
	return headers
}

func demoUnsubClippedListValue() string {
	prefix := "<mailto:unsub@example.com>, "
	suffix := "<https://example.com/" + strings.Repeat("x", 80)
	for utf8.RuneCountInString(prefix+suffix) > demoUnsubStoredHeaderValueRunesCap {
		suffix = strings.TrimSuffix(suffix, "x")
	}
	value := prefix + suffix
	for utf8.RuneCountInString(value) < demoUnsubStoredHeaderValueRunesCap {
		value += "y"
	}
	return value
}

func upsertS6DemoTest(
	ctx context.Context,
	teamID int64,
	subject string,
	auth map[string]any,
	headers map[string][]string,
	omitHeaders bool,
) (models.SeedTest, error) {
	existing, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WhereEq("subject", subject).
		First(ctx)
	if err == nil {
		existing.FromAddress = "news@example.com"
		if omitHeaders {
			existing.Headers = db.JSON[map[string][]string]{}
			existing.AuthenticationResults = db.NewJSON(auth)
		} else {
			if headers == nil {
				headers = map[string][]string{}
			}
			existing.Headers = db.NewJSON(headers)
		}
		existing.AuthenticationResults = db.NewJSON(auth)
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		return existing, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}

	address := models.SeedAddress{TeamID: teamID, Address: "s6-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s6-" + slugAddress(subject) + ">",
		FromAddress: "news@example.com", Subject: subject, ReceivedAt: date.Now(ctx),
		AuthenticationResults: db.NewJSON(auth), Status: "complete",
	}
	if !omitHeaders {
		if headers == nil {
			headers = map[string][]string{}
		}
		test.Headers = db.NewJSON(headers)
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}
