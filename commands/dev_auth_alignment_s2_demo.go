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

	aligned, err := upsertS2DemoTest(ctx, teamID, demoAlignedSubject, demoAlignedAuth(), demoAlignedHeaders())
	if err != nil {
		return err
	}
	notAligned, err := upsertS2DemoTest(ctx, teamID, demoNotAlignedSubject, demoNotAlignedAuth(), nil)
	if err != nil {
		return err
	}
	unknown, err := upsertS2DemoTest(ctx, teamID, demoUnknownSubject, demoUnknownAuth(), nil)
	if err != nil {
		return err
	}
	noDKIM, err := upsertS2DemoTest(ctx, teamID, demoNoDKIMDetailsSubject, demoNoDKIMDetailsAuth(), nil)
	if err != nil {
		return err
	}

	c.Line("S2 auth-alignment demo seed tests (user team):")
	c.Line(fmt.Sprintf("  aligned=%d", aligned.ID))
	c.Line(fmt.Sprintf("  not_aligned=%d", notAligned.ID))
	c.Line(fmt.Sprintf("  unknown=%d", unknown.ID))
	c.Line(fmt.Sprintf("  no_dkim_details=%d", noDKIM.ID))
	return nil
}

const (
	demoAlignedSubject       = "S2 demo — aligned"
	demoNotAlignedSubject    = "S2 demo — not aligned"
	demoUnknownSubject       = "S2 demo — unknown"
	demoNoDKIMDetailsSubject = "S2 demo — no dkim details"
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

func demoUnknownAuth() map[string]any {
	return map[string]any{"spf": "pass"}
}

func demoNoDKIMDetailsAuth() map[string]any {
	return map[string]any{
		"spf":  map[string]any{"result": "pass", "sender": "bounce@mail.example.co.uk"},
		"dkim": map[string]any{"valid": true},
		"dmarc": map[string]any{
			"policy":        "none",
			"spf_domain":    "mail.example.co.uk",
			"spf_alignment": "r",
		},
	}
}

func upsertS2DemoTest(ctx context.Context, teamID int64, subject string, auth map[string]any, headers map[string][]string) (models.SeedTest, error) {
	existing, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WhereEq("subject", subject).
		First(ctx)
	if err == nil {
		existing.FromAddress = s2FromAddress(subject)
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
		FromAddress: s2FromAddress(subject), Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(headers), AuthenticationResults: db.NewJSON(auth), Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}

func s2FromAddress(subject string) string {
	if subject == demoUnknownSubject {
		return "not-an-email"
	}
	return "ada@news.example.co.uk"
}
