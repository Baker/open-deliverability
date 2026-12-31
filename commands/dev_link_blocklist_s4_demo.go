package commands

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"time"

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

// DevLinkBlocklistS4Demo seeds link blocklist screenshot fixtures for the local user team.
type DevLinkBlocklistS4Demo struct{}

func (*DevLinkBlocklistS4Demo) Name() string { return "dev:link-blocklist-s4-demo" }
func (*DevLinkBlocklistS4Demo) Description() string {
	return "Seed S4 link blocklist demo tests for screenshots (local only)"
}

func (*DevLinkBlocklistS4Demo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("dev:link-blocklist-s4-demo only runs when APP_ENV is local")
	}
	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(ctx)
	if err != nil {
		return fmt.Errorf("user@example.com not found (run dev:users first): %w", err)
	}
	if user.CurrentTeamID == nil {
		return fmt.Errorf("user@example.com has no current team")
	}
	teamID := *user.CurrentTeamID

	disableLists(ctx)
	uribl, err := model.Query[models.Blocklist]().WhereEq("zone", "multi.uribl.com").WhereEq("kind", "domain").First(ctx)
	if err != nil {
		return err
	}
	dbl, err := model.Query[models.Blocklist]().WhereEq("zone", "dbl.spamhaus.org").WhereEq("kind", "domain").First(ctx)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &uribl, db.Values{"enabled": true}); err != nil {
		return err
	}
	if err := model.Update(ctx, &dbl, db.Values{"enabled": true}); err != nil {
		return err
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		return err
	}
	uce2, err := model.Query[models.Blocklist]().WhereEq("zone", "dnsbl-2.uceprotect.net").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		return err
	}
	uce3, err := model.Query[models.Blocklist]().WhereEq("zone", "dnsbl-3.uceprotect.net").WhereEq("kind", "ipv4").First(ctx)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &zen, db.Values{"enabled": true}); err != nil {
		return err
	}
	if err := model.Update(ctx, &uce2, db.Values{"enabled": true}); err != nil {
		return err
	}
	if err := model.Update(ctx, &uce3, db.Values{"enabled": true}); err != nil {
		return err
	}

	prevDNS := services.From(ctx).DNS
	services.From(ctx).DNS = demoLinkBlocklistDNS{
		uribl: uribl.Zone, dbl: dbl.Zone, zen: zen.Zone, uce2: uce2.Zone,
	}
	defer func() { services.From(ctx).DNS = prevDNS }()

	listed, err := upsertS4Demo(ctx, teamID, "S4 demo — link listed", []models.SeedLinkHost{{Host: "listed-bad.example", Count: 1}})
	if err != nil {
		return err
	}
	clean, err := upsertS4Demo(ctx, teamID, "S4 demo — link clean", []models.SeedLinkHost{{Host: "clean-links.example", Count: 1}})
	if err != nil {
		return err
	}
	incomplete, err := upsertS4Demo(ctx, teamID, "S4 demo — link incomplete", []models.SeedLinkHost{{Host: "mixed-links.example", Count: 1}})
	if err != nil {
		return err
	}
	scanError, err := upsertS4Demo(ctx, teamID, "S4 demo — link scan error", []models.SeedLinkHost{{Host: "dns-down.example", Count: 1}})
	if err != nil {
		return err
	}
	noLinks, err := upsertS4Demo(ctx, teamID, "S4 demo — no links", nil)
	if err != nil {
		return err
	}
	listedBroader, err := upsertS4Demo(ctx, teamID, "S4 demo — link listed broader", []models.SeedLinkHost{
		{Host: "203.0.113.77", Count: 1, IsIP: true},
		{Host: "203.0.113.78", Count: 1, IsIP: true},
	})
	if err != nil {
		return err
	}
	ipHost, err := upsertS4Demo(ctx, teamID, "S4 demo — link IP host", []models.SeedLinkHost{{Host: "203.0.113.10", Count: 1, IsIP: true}})
	if err != nil {
		return err
	}
	notChecked, err := upsertS4Demo(ctx, teamID, "S4 demo — link not checked", []models.SeedLinkHost{{Host: "203.0.113.99", Count: 1, IsIP: true}})
	if err != nil {
		return err
	}
	pending, err := upsertS4Pending(ctx, teamID, "S4 demo — scan pending", []models.SeedLinkHost{{Host: "pending.example", Count: 1}})
	if err != nil {
		return err
	}
	pendingStale, err := upsertS4PendingStale(ctx, teamID, "S4 demo — scan pending stale", []models.SeedLinkHost{{Host: "stale-pending.example", Count: 1}})
	if err != nil {
		return err
	}
	before, err := upsertS4Legacy(ctx, teamID, "S4 demo — before blocklists")
	if err != nil {
		return err
	}
	dmarcInvalid, err := upsertS4Followup(
		ctx, teamID, "S4 demo — DMARC invalid record",
		"ada@news.example.co.uk",
		map[string]any{"dmarc": map[string]any{"result": "none", "error": "record is missing a 'p' parameter"}},
		[]models.SeedLinkHost{{Host: "listed-bad.example", Count: 1}},
	)
	if err != nil {
		return err
	}
	dmarcLookupFailed, err := upsertS4Followup(
		ctx, teamID, "S4 demo — DMARC lookup failed",
		"ada@news.example.co.uk",
		map[string]any{
			"dmarc": map[string]any{
				"result": "none",
				"error":  "lookup _dmarc.news.example.co.uk: i/o timeout",
			},
		},
		[]models.SeedLinkHost{{Host: "listed-bad.example", Count: 1}},
	)
	if err != nil {
		return err
	}
	idnSummary, err := upsertS4Followup(
		ctx, teamID, "S4 demo — IDN link hosts summary",
		"ada@bücher.example",
		map[string]any{
			"dmarc": map[string]any{"error": "dmarc: no policy found for domain"},
			"spf":   map[string]any{"result": "pass", "sender": "bounce@bücher.example"},
		},
		[]models.SeedLinkHost{
			{Host: "xn--bcher-kva.example", Count: 2, SameOrgAsFrom: true},
			{Host: "vendor.example", Count: 1},
		},
	)
	if err != nil {
		return err
	}

	scanChecks := []int64{
		listed.ID, clean.ID, incomplete.ID, scanError.ID, noLinks.ID,
		dmarcInvalid.ID, dmarcLookupFailed.ID, idnSummary.ID,
	}
	for _, id := range scanChecks {
		test, err := model.Find[models.SeedTest](ctx, id)
		if err != nil {
			return err
		}
		if err := actions.CheckSeedLinkBlocklists(ctx, &test); err != nil {
			return err
		}
	}
	broaderTest, err := model.Find[models.SeedTest](ctx, listedBroader.ID)
	if err != nil {
		return err
	}
	if err := seedDemoLinkScan(ctx, &broaderTest, []demoLinkListingRow{
		// Broader-only host: UCE L2 listing only (no major-list clean rows).
		{host: "203.0.113.77", list: &uce2, status: dnsbl.Listed, returnCode: "127.0.0.2", note: "network listing"},
		// Major + broader ordering: Spamhaus ZEN first, then UCE L3 in present layer sort.
		{host: "203.0.113.78", list: &zen, status: dnsbl.Listed, returnCode: "127.0.0.2", note: "SBL"},
		{host: "203.0.113.78", list: &uce3, status: dnsbl.Listed, returnCode: "127.0.0.4", note: "ASN listing"},
	}); err != nil {
		return err
	}
	ipTest, err := model.Find[models.SeedTest](ctx, ipHost.ID)
	if err != nil {
		return err
	}
	if err := seedDemoLinkScan(ctx, &ipTest, []demoLinkListingRow{
		{host: "203.0.113.10", list: &zen, status: dnsbl.Listed, returnCode: "127.0.0.9", note: "SBL"},
		{host: "203.0.113.10", list: &uce2, status: dnsbl.Clean},
	}); err != nil {
		return err
	}
	if err := setOnlyDomainListsEnabled(ctx); err != nil {
		return err
	}
	nc, err := model.Find[models.SeedTest](ctx, notChecked.ID)
	if err != nil {
		return err
	}
	if err := actions.CheckSeedLinkBlocklists(ctx, &nc); err != nil {
		return err
	}
	if err := enableDemoLists(ctx, uribl, dbl, zen, uce2, uce3); err != nil {
		return err
	}

	c.Line("S4 link-blocklist demo seed tests (user team):")
	c.Line(fmt.Sprintf("  listed=%d", listed.ID))
	c.Line(fmt.Sprintf("  listed_broader=%d", listedBroader.ID))
	c.Line(fmt.Sprintf("  ip_host=%d", ipHost.ID))
	c.Line(fmt.Sprintf("  not_checked=%d", notChecked.ID))
	c.Line(fmt.Sprintf("  clean=%d", clean.ID))
	c.Line(fmt.Sprintf("  incomplete=%d", incomplete.ID))
	c.Line(fmt.Sprintf("  error=%d", scanError.ID))
	c.Line(fmt.Sprintf("  no_links=%d", noLinks.ID))
	c.Line(fmt.Sprintf("  pending=%d", pending.ID))
	c.Line(fmt.Sprintf("  pending_stale=%d", pendingStale.ID))
	c.Line(fmt.Sprintf("  before=%d", before.ID))
	c.Line(fmt.Sprintf("  dmarc_invalid=%d", dmarcInvalid.ID))
	c.Line(fmt.Sprintf("  dmarc_lookup_failed=%d", dmarcLookupFailed.ID))
	c.Line(fmt.Sprintf("  idn_summary=%d", idnSummary.ID))
	return nil
}

func enableDemoLists(ctx context.Context, lists ...models.Blocklist) error {
	for i := range lists {
		if err := model.Update(ctx, &lists[i], db.Values{"enabled": true}); err != nil {
			return err
		}
	}
	return nil
}

func setOnlyDomainListsEnabled(ctx context.Context) error {
	all, err := model.Query[models.Blocklist]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range all {
		enabled := all[i].Kind == "domain"
		if err := model.Update(ctx, &all[i], db.Values{"enabled": enabled}); err != nil {
			return err
		}
	}
	return nil
}

func upsertS4Followup(
	ctx context.Context,
	teamID int64,
	subject, fromAddress string,
	auth map[string]any,
	hosts []models.SeedLinkHost,
) (models.SeedTest, error) {
	diag := db.NewJSON(models.SeedTestDiagnostics{Version: 1, LinkHosts: &models.SeedLinkHosts{Hosts: hosts}})
	existing, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).WhereEq("subject", subject).First(ctx)
	if err == nil {
		existing.FromAddress = fromAddress
		existing.AuthenticationResults = db.NewJSON(auth)
		existing.Diagnostics = &diag
		existing.LinkBlocklistScannedAt = nil
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		_, _ = model.Query[models.SeedLinkListing]().WhereEq("seed_test_id", existing.ID).Delete(ctx)
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}
	address := models.SeedAddress{TeamID: teamID, Address: "s4-fu-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s4-fu-" + slugAddress(subject) + ">",
		FromAddress: fromAddress, Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(auth),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}

type demoLinkBlocklistDNS struct {
	uribl, dbl, zen, uce2 string
}

func (d demoLinkBlocklistDNS) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	_ = ctx
	listedURIBL, _ := dnsbl.Host("domain", d.uribl, "listed-bad.example")
	listedDBL, _ := dnsbl.Host("domain", d.dbl, "listed-bad.example")
	mixURIBL, _ := dnsbl.Host("domain", d.uribl, "mixed-links.example")
	errURIBL, _ := dnsbl.Host("domain", d.uribl, "dns-down.example")
	mixDBL, _ := dnsbl.Host("domain", d.dbl, "mixed-links.example")
	errDBL, _ := dnsbl.Host("domain", d.dbl, "dns-down.example")
	switch host {
	case listedDBL:
		return []netip.Addr{netip.MustParseAddr("127.0.1.2")}, nil
	case listedURIBL:
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	case mixURIBL:
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	case errURIBL, errDBL:
		return nil, &net.DNSError{Err: "i/o timeout", IsTimeout: true}
	case mixDBL:
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	default:
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
}

type demoLinkListingRow struct {
	host, lookupTarget string
	list               *models.Blocklist
	status             string
	returnCode         string
	note               string
	errorCategory      string
}

// seedDemoLinkScan writes listing rows directly (no live DNS). Used when catalog decoders are absent.
func seedDemoLinkScan(ctx context.Context, test *models.SeedTest, rows []demoLinkListingRow) error {
	if _, err := model.Query[models.SeedLinkListing]().WhereEq("seed_test_id", test.ID).Delete(ctx); err != nil {
		return err
	}
	now := date.Now(ctx)
	for _, item := range rows {
		target := item.lookupTarget
		if target == "" {
			target = item.host
		}
		row := models.SeedLinkListing{
			SeedTestID:   test.ID,
			Host:         item.host,
			LookupTarget: target,
			BlocklistID:  item.list.ID,
			Status:       item.status,
			CheckedAt:    now,
		}
		if item.returnCode != "" {
			code := item.returnCode
			row.ReturnCode = &code
		}
		if item.note != "" {
			note := item.note
			row.Note = &note
		}
		if item.errorCategory != "" {
			cat := item.errorCategory
			row.ErrorCategory = &cat
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	return model.Update(ctx, test, db.Values{"link_blocklist_scanned_at": now})
}

func disableLists(ctx context.Context) {
	lists, _ := model.Query[models.Blocklist]().Get(ctx)
	for i := range lists {
		_ = model.Update(ctx, &lists[i], db.Values{"enabled": false})
	}
}

func upsertS4Demo(ctx context.Context, teamID int64, subject string, hosts []models.SeedLinkHost) (models.SeedTest, error) {
	var lh *models.SeedLinkHosts
	if hosts == nil {
		lh = &models.SeedLinkHosts{}
	} else {
		lh = &models.SeedLinkHosts{Hosts: hosts}
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{Version: 1, LinkHosts: lh})
	existing, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).WhereEq("subject", subject).First(ctx)
	if err == nil {
		existing.Diagnostics = &diag
		existing.LinkBlocklistScannedAt = nil
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		_, _ = model.Query[models.SeedLinkListing]().WhereEq("seed_test_id", existing.ID).Delete(ctx)
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}
	address := models.SeedAddress{TeamID: teamID, Address: "s4-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s4-" + slugAddress(subject) + ">",
		FromAddress: "ada@news.example.co.uk", Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}

func upsertS4PendingStale(ctx context.Context, teamID int64, subject string, hosts []models.SeedLinkHost) (models.SeedTest, error) {
	when := date.Now(ctx).Add(-15 * time.Minute)
	test, err := upsertS4PendingWithReceived(ctx, teamID, subject, hosts, when)
	return test, err
}

func upsertS4PendingWithReceived(ctx context.Context, teamID int64, subject string, hosts []models.SeedLinkHost, received time.Time) (models.SeedTest, error) {
	diag := db.NewJSON(models.SeedTestDiagnostics{Version: 1, LinkHosts: &models.SeedLinkHosts{Hosts: hosts}})
	existing, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).WhereEq("subject", subject).First(ctx)
	if err == nil {
		existing.Diagnostics = &diag
		existing.LinkBlocklistScannedAt = nil
		existing.ReceivedAt = received
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		_, _ = model.Query[models.SeedLinkListing]().WhereEq("seed_test_id", existing.ID).Delete(ctx)
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}
	address := models.SeedAddress{TeamID: teamID, Address: "s4-pending-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s4-pending-" + slugAddress(subject) + ">",
		FromAddress: "ada@news.example.co.uk", Subject: subject, ReceivedAt: received,
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}

func upsertS4Pending(ctx context.Context, teamID int64, subject string, hosts []models.SeedLinkHost) (models.SeedTest, error) {
	return upsertS4PendingWithReceived(ctx, teamID, subject, hosts, date.Now(ctx))
}

func upsertS4Legacy(ctx context.Context, teamID int64, subject string) (models.SeedTest, error) {
	existing, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).WhereEq("subject", subject).First(ctx)
	if err == nil {
		existing.Diagnostics = nil
		existing.LinkBlocklistScannedAt = nil
		if err := model.Save(ctx, &existing); err != nil {
			return models.SeedTest{}, err
		}
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}
	address := models.SeedAddress{TeamID: teamID, Address: "s4-before-" + slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s4-before-" + slugAddress(subject) + ">",
		FromAddress: "ada@news.example.co.uk", Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Status: "complete",
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}
