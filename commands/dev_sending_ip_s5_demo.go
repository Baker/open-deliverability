package commands

import (
	"context"
	"fmt"
	"net/netip"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/dnsbl"
	"app/models"
	"app/services"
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
	lookup := buildS5DemoRecordLookup()
	services.From(ctx).DNSRecords = lookup

	before, err := upsertS5Demo(ctx, teamID, "S5 demo — before base", map[string]any{"spf": map[string]any{"result": "pass"}}, false)
	if err != nil {
		return err
	}
	confirmed, err := upsertS5Demo(ctx, teamID, "S5 demo — reverse DNS confirmed", s5Auth("93.184.216.34"), true)
	if err != nil {
		return err
	}
	missing, err := upsertS5Demo(ctx, teamID, "S5 demo — missing PTR", s5Auth("93.184.216.35"), true)
	if err != nil {
		return err
	}
	mismatch, err := upsertS5Demo(ctx, teamID, "S5 demo — PTR mismatch", s5Auth("93.184.216.36"), true)
	if err != nil {
		return err
	}
	scanError, err := upsertS5Demo(ctx, teamID, "S5 demo — reverse DNS error", s5Auth("93.184.216.37"), true)
	if err != nil {
		return err
	}
	skipped, err := upsertS5Demo(ctx, teamID, "S5 demo — private IP skipped", s5Auth("10.0.0.5"), true)
	if err != nil {
		return err
	}
	mappedSkip, err := upsertS5Demo(ctx, teamID, "S5 demo — mapped private skipped", s5Auth("::ffff:10.0.0.6"), true)
	if err != nil {
		return err
	}
	mappedPub, err := upsertS5Demo(ctx, teamID, "S5 demo — mapped public checked", s5Auth("::ffff:93.184.216.38"), true)
	if err != nil {
		return err
	}
	unknown, err := upsertS5Demo(ctx, teamID, "S5 demo — unknown sending IP", map[string]any{"spf": map[string]any{"result": "pass"}}, false)
	if err != nil {
		return err
	}
	ipv6, err := upsertS5Demo(ctx, teamID, "S5 demo — IPv6 confirmed", s5Auth("2620:0:862:ed1a::1"), true)
	if err != nil {
		return err
	}
	partial, err := upsertS5Demo(ctx, teamID, "S5 demo — partial no match PTR", s5Auth("93.184.216.39"), true)
	if err != nil {
		return err
	}
	singular, err := upsertS5Demo(ctx, teamID, "S5 demo — one unchecked PTR", s5Auth("93.184.216.40"), true)
	if err != nil {
		return err
	}
	translated, err := upsertS5Demo(ctx, teamID, "S5 demo — translated address skipped", s5Auth("::ffff:0:93.184.216.41"), true)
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
	c.Line(fmt.Sprintf("  mapped_skip=%d", mappedSkip.ID))
	c.Line(fmt.Sprintf("  mapped_pub=%d", mappedPub.ID))
	c.Line(fmt.Sprintf("  unknown=%d", unknown.ID))
	c.Line(fmt.Sprintf("  ipv6=%d", ipv6.ID))
	c.Line(fmt.Sprintf("  partial=%d", partial.ID))
	c.Line(fmt.Sprintf("  singular=%d", singular.ID))
	c.Line(fmt.Sprintf("  translated=%d", translated.ID))
	return nil
}

func s5Auth(ip string) map[string]any {
	return map[string]any{"spf": map[string]any{"result": "pass", "ip_address": ip}}
}

type s5DemoRecordLookup struct {
	ptr  map[string]dnsbl.PTRAnswer
	a    map[string]dnsbl.AAnswer
	aaaa map[string]dnsbl.AAAAAnswer
}

func (s s5DemoRecordLookup) LookupMX(context.Context, string) dnsbl.MXAnswer { return dnsbl.MXAnswer{} }
func (s s5DemoRecordLookup) LookupTXT(context.Context, string) dnsbl.TXTAnswer {
	return dnsbl.TXTAnswer{}
}
func (s s5DemoRecordLookup) LookupPTR(_ context.Context, addr netip.Addr) dnsbl.PTRAnswer {
	key := addr.Unmap().String()
	if ans, ok := s.ptr[key]; ok {
		return ans
	}
	return dnsbl.PTRAnswer{}
}
func (s s5DemoRecordLookup) LookupA(_ context.Context, name string) dnsbl.AAnswer {
	if ans, ok := s.a[name]; ok {
		return ans
	}
	return dnsbl.AAnswer{}
}
func (s s5DemoRecordLookup) LookupAAAA(_ context.Context, name string) dnsbl.AAAAAnswer {
	if ans, ok := s.aaaa[name]; ok {
		return ans
	}
	return dnsbl.AAAAAnswer{}
}

func buildS5DemoRecordLookup() s5DemoRecordLookup {
	partialNames := make([]string, 12)
	for i := range partialNames {
		partialNames[i] = fmt.Sprintf("partial%d.example.com", i)
	}
	singularNames := make([]string, 11)
	for i := range singularNames {
		singularNames[i] = fmt.Sprintf("one%d.example.com", i)
	}
	wrongA := map[string]dnsbl.AAnswer{}
	for _, n := range partialNames {
		wrongA[n] = dnsbl.AAnswer{Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")}}
	}
	for _, n := range singularNames {
		wrongA[n] = dnsbl.AAnswer{Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")}}
	}
	pub38 := netip.MustParseAddr("93.184.216.38")
	v6 := netip.MustParseAddr("2620:0:862:ed1a::1")
	return s5DemoRecordLookup{
		ptr: map[string]dnsbl.PTRAnswer{
			"93.184.216.34":      {Names: []string{"mail.example.com"}},
			"93.184.216.35":      {},
			"93.184.216.36":      {Names: []string{"wrong.example.com"}},
			"93.184.216.37":      dnsbl.PTRAnswerTimeout(context.DeadlineExceeded),
			"93.184.216.38":      {Names: []string{"mapped-mail.example.com"}},
			"93.184.216.39":      {Names: partialNames},
			"93.184.216.40":      {Names: singularNames},
			"2620:0:862:ed1a::1": {Names: []string{"mail6.example.com"}},
		},
		a: mergeAAnswers(map[string]dnsbl.AAnswer{
			"mail.example.com":        {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.34")}},
			"wrong.example.com":       {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")}},
			"mapped-mail.example.com": {Addrs: []netip.Addr{pub38}},
		}, wrongA),
		aaaa: map[string]dnsbl.AAAAAnswer{
			"mail6.example.com": {Addrs: []netip.Addr{v6}},
		},
	}
}

func upsertS5Demo(ctx context.Context, teamID int64, subject string, auth map[string]any, runFCrDNS bool) (models.SeedTest, error) {
	diag := actions.BuildSeedDiagnostics("sender@example.com", "https://clean-links.example/x", "")
	actions.AttachSeedSendingIP(&diag, auth)
	encoded := db.NewJSON(diag)
	existing, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).WhereEq("subject", subject).First(ctx)
	var test models.SeedTest
	if err == nil {
		existing.AuthenticationResults = db.NewJSON(auth)
		existing.Diagnostics = &encoded
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		test = existing
	} else if !db.IsNotFound(err) {
		return models.SeedTest{}, err
	} else {
		address := models.SeedAddress{TeamID: teamID, Address: "s5-" + slugAddress(subject), Active: true}
		if err := model.Create(ctx, &address); err != nil {
			return models.SeedTest{}, err
		}
		test = models.SeedTest{
			TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s5-" + slugAddress(subject) + ">",
			FromAddress: "sender@example.com", Subject: subject, ReceivedAt: date.Now(ctx),
			Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(auth),
			Diagnostics: &encoded, Status: "complete",
		}
		if err := model.Create(ctx, &test); err != nil {
			return models.SeedTest{}, err
		}
	}
	if runFCrDNS {
		if err := actions.CheckSeedSendingFCrDNS(ctx, &test); err != nil {
			return models.SeedTest{}, err
		}
		reloaded, err := model.Find[models.SeedTest](ctx, test.ID)
		if err != nil {
			return models.SeedTest{}, err
		}
		return reloaded, nil
	}
	return test, nil
}

func mergeAAnswers(base, extra map[string]dnsbl.AAnswer) map[string]dnsbl.AAnswer {
	out := make(map[string]dnsbl.AAnswer, len(base)+len(extra))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}
