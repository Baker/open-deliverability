package commands

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// DevLinkHostsS3Demo seeds link-host screenshot fixtures for the regular local user.
type DevLinkHostsS3Demo struct{}

func (*DevLinkHostsS3Demo) Name() string { return "dev:link-hosts-s3-demo" }
func (*DevLinkHostsS3Demo) Description() string {
	return "Seed S3 link-hosts demo tests for screenshots (local only)"
}

func (*DevLinkHostsS3Demo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("dev:link-hosts-s3-demo only runs when APP_ENV is local")
	}
	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(ctx)
	if err != nil {
		return fmt.Errorf("user@example.com not found (run dev:users first): %w", err)
	}
	if user.CurrentTeamID == nil {
		return fmt.Errorf("user@example.com has no current team")
	}
	teamID := *user.CurrentTeamID

	htmlOnly, err := upsertS3DemoTest(ctx, teamID, demoHTMLOnlySubject, "", demoHTMLOnlyBody())
	if err != nil {
		return err
	}
	mixed, err := upsertS3DemoTest(ctx, teamID, demoMixedLinkSubject, "", demoMixedLinkBody())
	if err != nil {
		return err
	}
	legacy, err := upsertS3LegacyTest(ctx, teamID, demoLegacySubject)
	if err != nil {
		return err
	}
	truncated, err := upsertS3DemoTest(ctx, teamID, demoTruncatedSubject, demoTruncatedText(), "")
	if err != nil {
		return err
	}
	noLinks, err := upsertS3DemoTest(ctx, teamID, demoNoLinksSubject, "Plain text with no URLs.", "")
	if err != nil {
		return err
	}

	c.Line("S3 link-hosts demo seed tests (user team):")
	c.Line(fmt.Sprintf("  html_only=%d", htmlOnly.ID))
	c.Line(fmt.Sprintf("  mixed=%d", mixed.ID))
	c.Line(fmt.Sprintf("  legacy=%d", legacy.ID))
	c.Line(fmt.Sprintf("  truncated=%d", truncated.ID))
	c.Line(fmt.Sprintf("  no_links=%d", noLinks.ID))
	return nil
}

const (
	demoHTMLOnlySubject  = "S3 demo — HTML-only link"
	demoMixedLinkSubject = "S3 demo — same org and third-party"
	demoLegacySubject    = "S3 demo — legacy (no diagnostics)"
	demoTruncatedSubject = "S3 demo — over 50 hosts"
	demoNoLinksSubject   = "S3 demo — no links"
)

func demoHTMLOnlyBody() string {
	return `<html><body><p>See <a href="https://Track.Example.com/x?token=secret">offer</a>.</p></body></html>`
}

func demoMixedLinkBody() string {
	return `<a href="https://news.example.co.uk/page">us</a><a href="https://widgets.vendor.example">them</a>` +
		`<a href="https://8.8.8.8/dns">dns</a>`
}

func demoTruncatedText() string {
	var parts []string
	for i := range 55 {
		parts = append(parts, fmt.Sprintf("https://host-%d.trunc.example", i))
	}
	return stringsJoinSpace(parts)
}

func stringsJoinSpace(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for _, part := range parts[1:] {
		out += " " + part
	}
	return out
}

func upsertS3DemoTest(ctx context.Context, teamID int64, subject, text, html string) (models.SeedTest, error) {
	diag := db.NewJSON(actions.BuildSeedDiagnostics("ada@news.example.co.uk", text, html))
	existing, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WhereEq("subject", subject).
		First(ctx)
	if err == nil {
		existing.Diagnostics = &diag
		existing.FromAddress = "ada@news.example.co.uk"
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		return existing, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}
	address := models.SeedAddress{TeamID: teamID, Address: "s3-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s3-" + slugAddress(subject) + ">",
		FromAddress: "ada@news.example.co.uk", Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}

func upsertS3LegacyTest(ctx context.Context, teamID int64, subject string) (models.SeedTest, error) {
	existing, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WhereEq("subject", subject).
		First(ctx)
	if err == nil {
		existing.Diagnostics = nil
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		return existing, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}
	address := models.SeedAddress{TeamID: teamID, Address: "s3-legacy-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s3-legacy-" + slugAddress(subject) + ">",
		FromAddress: "ada@news.example.co.uk", Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}
