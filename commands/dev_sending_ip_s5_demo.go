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

// DevSendingIPS5Demo seeds sending IP and FCrDNS screenshot fixtures for the local user team.
type DevSendingIPS5Demo struct{}

func (*DevSendingIPS5Demo) Name() string { return "dev:sending-ip-s5-demo" }
func (*DevSendingIPS5Demo) Description() string {
	return "Seed S5 sending IP and FCrDNS demo tests for screenshots (local only)"
}

func (*DevSendingIPS5Demo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("dev:sending-ip-s5-demo only runs when APP_ENV is local")
	}
	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(ctx)
	if err != nil {
		return fmt.Errorf("user@example.com not found (run dev:users first): %w", err)
	}
	if user.CurrentTeamID == nil {
		return fmt.Errorf("user@example.com has no current team")
	}
	teamID := *user.CurrentTeamID
	now := date.Now(ctx)

	before, err := upsertS5Demo(ctx, teamID, "S5 demo — before base", map[string]any{"spf": map[string]any{"result": "pass"}}, nil)
	if err != nil {
		return err
	}
	confirmed, err := upsertS5Demo(ctx, teamID, "S5 demo — reverse DNS confirmed", s5Auth("192.0.2.1"), &models.SeedSendingIPFCrDNS{
		Status: "forward_confirmed", ConfirmedPTR: "mail.example.com", PTRNames: []string{"mail.example.com"}, CheckedAt: now,
	})
	if err != nil {
		return err
	}
	missing, err := upsertS5Demo(ctx, teamID, "S5 demo — missing PTR", s5Auth("192.0.2.2"), &models.SeedSendingIPFCrDNS{
		Status: "missing", CheckedAt: now,
	})
	if err != nil {
		return err
	}
	mismatch, err := upsertS5Demo(ctx, teamID, "S5 demo — PTR mismatch", s5Auth("192.0.2.3"), &models.SeedSendingIPFCrDNS{
		Status: "mismatch", PTRNames: []string{"wrong.example.com"}, CheckedAt: now,
	})
	if err != nil {
		return err
	}
	scanError, err := upsertS5Demo(ctx, teamID, "S5 demo — reverse DNS error", s5Auth("192.0.2.4"), &models.SeedSendingIPFCrDNS{
		Status: "error", ErrorMessage: "timed out", CheckedAt: now,
	})
	if err != nil {
		return err
	}
	skipped, err := upsertS5Demo(ctx, teamID, "S5 demo — private IP skipped", s5Auth("10.0.0.5"), &models.SeedSendingIPFCrDNS{
		Status: "skipped", CheckedAt: now,
	})
	if err != nil {
		return err
	}
	unknown, err := upsertS5Demo(ctx, teamID, "S5 demo — unknown sending IP", map[string]any{"spf": map[string]any{"result": "pass"}}, nil)
	if err != nil {
		return err
	}
	ipv6, err := upsertS5Demo(ctx, teamID, "S5 demo — IPv6 confirmed", s5Auth("2001:db8::1"), &models.SeedSendingIPFCrDNS{
		Status: "forward_confirmed", ConfirmedPTR: "mail6.example.com", PTRNames: []string{"mail6.example.com"}, CheckedAt: now,
	})
	if err != nil {
		return err
	}
	ptrNames := make([]string, 12)
	for i := range ptrNames {
		ptrNames[i] = fmt.Sprintf("ptr%d.example.com", i)
	}
	truncated, err := upsertS5Demo(ctx, teamID, "S5 demo — truncated PTR list", s5Auth("192.0.2.10"), &models.SeedSendingIPFCrDNS{
		Status: "mismatch", PTRNames: ptrNames, UncheckedPTR: 2, CheckedAt: now,
	})
	if err != nil {
		return err
	}

	c.Line("S5 sending-IP demo seed tests (user team):")
	c.Line(fmt.Sprintf("  before=%d", before.ID))
	c.Line(fmt.Sprintf("  confirmed=%d", confirmed.ID))
	c.Line(fmt.Sprintf("  missing=%d", missing.ID))
	c.Line(fmt.Sprintf("  mismatch=%d", mismatch.ID))
	c.Line(fmt.Sprintf("  error=%d", scanError.ID))
	c.Line(fmt.Sprintf("  skipped=%d", skipped.ID))
	c.Line(fmt.Sprintf("  unknown=%d", unknown.ID))
	c.Line(fmt.Sprintf("  ipv6=%d", ipv6.ID))
	c.Line(fmt.Sprintf("  truncated=%d", truncated.ID))
	return nil
}

func s5Auth(ip string) map[string]any {
	return map[string]any{"spf": map[string]any{"result": "pass", "ip_address": ip}}
}

func upsertS5Demo(ctx context.Context, teamID int64, subject string, auth map[string]any, fcrdns *models.SeedSendingIPFCrDNS) (models.SeedTest, error) {
	diag := actions.BuildSeedDiagnostics("sender@example.com", "https://clean-links.example/x", "")
	actions.AttachSeedSendingIP(&diag, auth)
	if fcrdns != nil && diag.SendingIP != nil {
		diag.SendingIP.FCrDNS = fcrdns
	}
	encoded := db.NewJSON(diag)
	existing, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).WhereEq("subject", subject).First(ctx)
	if err == nil {
		existing.AuthenticationResults = db.NewJSON(auth)
		existing.Diagnostics = &encoded
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}
	address := models.SeedAddress{TeamID: teamID, Address: "s5-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s5-" + slugAddress(subject) + ">",
		FromAddress: "sender@example.com", Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(auth),
		Diagnostics: &encoded, Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}
