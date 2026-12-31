package commands

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// DevAuthAlignmentS2Demo seeds auth-alignment screenshot fixtures for the regular local user.
type DevAuthAlignmentS2Demo struct{}

func (*DevAuthAlignmentS2Demo) Name() string { return "dev:auth-alignment-s2-demo" }
func (*DevAuthAlignmentS2Demo) Description() string {
	return "Seed S2 SPF/DKIM alignment demo tests for screenshots (local only)"
}

func (*DevAuthAlignmentS2Demo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("dev:auth-alignment-s2-demo only runs when APP_ENV is local")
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
		auth    map[string]any
		headers map[string][]string
		from    string
	}{
		{"aligned", demoAlignedSubject, demoAlignedAuth(), demoAlignedHeaders(), "ada@news.example.co.uk"},
		{"not_aligned", demoNotAlignedSubject, demoNotAlignedAuth(), nil, "ada@news.example.co.uk"},
		{"strict_not_aligned", demoStrictNotAlignedSubject, demoStrictNotAlignedAuth(), demoStrictNotAlignedHeaders(), "ada@news.example.co.uk"},
		{"unknown", demoUnknownSubject, demoUnknownAuth(), nil, "not-an-email"},
		{"no_dkim_details", demoNoDKIMDetailsSubject, map[string]any{}, nil, "ada@news.example.co.uk"},
		{"no_dkim_key", demoNoDKIMKeySubject, demoNoDKIMKeyAuth(), nil, "ada@news.example.co.uk"},
		{"dkim_failed_only", demoDKIMFailedOnlySubject, demoDKIMFailedOnlyAuth(), demoDKIMFailedOnlyHeaders(), "ada@news.example.co.uk"},
		{"dkim_failed_and_good", demoDKIMFailedAndGoodSubject, demoDKIMFailedAndGoodAuth(), demoDKIMFailedAndGoodHeaders(), "ada@news.example.co.uk"},
		{"dmarc_lookup_failed", demoDMARCLookupFailedSubject, demoDMARCLookupFailedAuth(), nil, "ada@news.example.co.uk"},
		{"dmarc_unrecognized_alignment", demoDMARCUnrecognizedSubject, demoDMARCUnrecognizedAuth(), nil, "ada@bücher.example"},
		{"from_idn", demoFromIDNSubject, demoFromIDNAuth(), nil, "ada@bücher.example"},
	}

	c.Line("S2 auth-alignment demo seed tests (user team):")
	for _, fixture := range fixtures {
		test, err := upsertS2DemoTest(ctx, teamID, fixture.subject, fixture.auth, fixture.headers, fixture.from)
		if err != nil {
			return err
		}
		c.Line(fmt.Sprintf("  %s=%d", fixture.key, test.ID))
	}
	return nil
}

const (
	demoAlignedSubject           = "S2 demo — aligned"
	demoNotAlignedSubject        = "S2 demo — not aligned"
	demoStrictNotAlignedSubject  = "S2 demo — strict not aligned"
	demoUnknownSubject           = "S2 demo — unknown"
	demoNoDKIMDetailsSubject     = "S2 demo — no dkim details"
	demoNoDKIMKeySubject         = "S2 demo — no dkim key"
	demoDKIMFailedOnlySubject    = "S2 demo — dkim failed only"
	demoDKIMFailedAndGoodSubject = "S2 demo — dkim failed and good"
	demoDMARCLookupFailedSubject      = "S2 demo — dmarc lookup failed"
	demoDMARCUnrecognizedSubject      = "S2 demo — dmarc unrecognized alignment"
	demoFromIDNSubject                = "S2 demo — IDN from domain"
)

func demoAlignedAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":         "none",
			"spf_domain":     "mail.example.co.uk",
			"spf_alignment":  "r",
			"dkim_alignment": "r",
		},
		"dkim": map[string]any{
			"valid": true,
			"details": []any{
				map[string]any{"domain": "example.co.uk", "valid": true},
			},
		},
	}
}

func demoAlignedHeaders() map[string][]string {
	return map[string][]string{
		"DKIM-Signature": {"v=1; a=rsa-sha256; d=example.co.uk; s=mx;"},
	}
}

func demoNotAlignedAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.other.co.uk"},
		"dmarc": map[string]any{
			"policy":        "none",
			"spf_domain":    "mail.other.co.uk",
			"spf_alignment": "r",
		},
		"dkim": map[string]any{
			"valid": true,
			"details": []any{
				map[string]any{"domain": "other.co.uk", "valid": true},
			},
		},
	}
}

func demoStrictNotAlignedAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":         "none",
			"spf_domain":     "mail.example.co.uk",
			"spf_alignment":  "s",
			"dkim_alignment": "s",
		},
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"domain": "example.co.uk", "valid": true},
			},
		},
	}
}

func demoStrictNotAlignedHeaders() map[string][]string {
	return map[string][]string{
		"DKIM-Signature": {"v=1; d=example.co.uk; s=mx;"},
	}
}

func demoUnknownAuth() map[string]any {
	return map[string]any{"spf": "pass"}
}

func demoNoDKIMKeyAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
	}
}

func demoDKIMFailedOnlyAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":     "none",
			"spf_domain": "mail.example.co.uk",
		},
		"dkim": map[string]any{
			"valid": false,
			"details": []any{
				map[string]any{"valid": false, "error": "signature verification failed"},
			},
		},
	}
}

func demoDKIMFailedOnlyHeaders() map[string][]string {
	return map[string][]string{
		"DKIM-Signature": {"v=1; d=sendgrid.net; s=sg;"},
	}
}

func demoDKIMFailedAndGoodAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dmarc": map[string]any{
			"policy":     "none",
			"spf_domain": "mail.example.co.uk",
		},
		"dkim": map[string]any{
			"details": []any{
				map[string]any{"valid": false, "error": "body hash did not verify"},
				map[string]any{"domain": "example.co.uk", "valid": true},
			},
		},
	}
}

func demoDKIMFailedAndGoodHeaders() map[string][]string {
	return map[string][]string{
		"DKIM-Signature": {
			"v=1; d=sendgrid.net; s=sg;",
			"v=1; d=example.co.uk; s=mx;",
		},
	}
}

func demoDMARCUnrecognizedAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@xn--bcher-kva.example"},
		"dmarc": map[string]any{
			"policy":        "none",
			"spf_alignment": "bad-tag",
			"spf_domain":    "xn--bcher-kva.example",
		},
	}
}

func demoFromIDNAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@xn--bcher-kva.example"},
		"dmarc": map[string]any{
			"policy":     "none",
			"spf_domain": "xn--bcher-kva.example",
		},
	}
}

func demoDMARCLookupFailedAuth() map[string]any {
	return map[string]any{
		"spf": map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dmarc": map[string]any{
			"result": "none",
			"error":  "DNS timeout looking up _dmarc.news.example.co.uk",
		},
	}
}

func upsertS2DemoTest(
	ctx context.Context,
	teamID int64,
	subject string,
	auth map[string]any,
	headers map[string][]string,
	from string,
) (models.SeedTest, error) {
	existing, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WhereEq("subject", subject).
		First(ctx)
	if err == nil {
		existing.FromAddress = from
		if headers == nil {
			headers = map[string][]string{}
		}
		existing.Headers = db.NewJSON(headers)
		existing.AuthenticationResults = db.NewJSON(auth)
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		return existing, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}

	address := models.SeedAddress{TeamID: teamID, Address: "s2-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	if headers == nil {
		headers = map[string][]string{}
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s2-" + slugAddress(subject) + ">",
		FromAddress: from, Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(headers), AuthenticationResults: db.NewJSON(auth), Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}
