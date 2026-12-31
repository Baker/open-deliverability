package actions

import (
	"context"
	"fmt"
	"net/netip"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/models"
)

type linkLookup struct {
	kind   string
	target string
}

// ShouldEnqueueSeedLinkBlocklist reports whether the link blocklist job still needs to run.
func ShouldEnqueueSeedLinkBlocklist(test *models.SeedTest) bool {
	if test.LinkBlocklistScannedAt != nil {
		return false
	}
	if test.Diagnostics == nil || test.Diagnostics.V.LinkHosts == nil {
		return false
	}
	return len(test.Diagnostics.V.LinkHosts.Hosts) > 0
}

// CheckSeedLinkBlocklists queries enabled DNSBLs for every link host on a seed test.
func CheckSeedLinkBlocklists(ctx context.Context, test *models.SeedTest) error {
	if test.Diagnostics == nil || test.Diagnostics.V.LinkHosts == nil {
		now := date.Now(ctx)
		return model.Update(ctx, test, db.Values{"link_blocklist_scanned_at": now})
	}
	hosts := test.Diagnostics.V.LinkHosts.Hosts
	now := date.Now(ctx)
	if len(hosts) == 0 {
		return model.Update(ctx, test, db.Values{"link_blocklist_scanned_at": now})
	}

	domainLists, err := model.Query[models.Blocklist]().WhereEq("kind", "domain").WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return err
	}
	ipv4Lists, err := model.Query[models.Blocklist]().WhereEq("kind", "ipv4").WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return err
	}
	ipv6Lists, err := model.Query[models.Blocklist]().WhereEq("kind", "ipv6").WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return err
	}

	plans := map[string][]linkLookup{}
	unique := map[string]linkLookup{}
	for _, row := range hosts {
		for _, lookup := range linkLookupsForHost(row) {
			key := lookupKey(lookup)
			plans[row.Host] = append(plans[row.Host], lookup)
			if _, ok := unique[key]; !ok {
				unique[key] = lookup
			}
		}
	}

	cache := map[string][]listResult{}
	for key, lookup := range unique {
		lists := listsForKind(domainLists, ipv4Lists, ipv6Lists, lookup.kind)
		if len(lists) == 0 {
			cache[key] = nil
			continue
		}
		raw := QueryLists(ctx, lookup.kind, lookup.target, lists)
		for i := range raw {
			raw[i].outcome = normalizeSeedLinkListOutcome(lists[i].Zone, raw[i].outcome)
		}
		cache[key] = raw
	}

	for host, lookups := range plans {
		for _, lookup := range lookups {
			key := lookupKey(lookup)
			results := cache[key]
			lists := listsForKind(domainLists, ipv4Lists, ipv6Lists, lookup.kind)
			if len(lists) == 0 {
				continue
			}
			if len(lists) != len(results) {
				return fmt.Errorf("seed link blocklist: result count mismatch for %s", host)
			}
			for i, result := range results {
				if err := upsertSeedLinkListing(ctx, test.ID, host, lookup.target, &lists[i], result); err != nil {
					return err
				}
			}
		}
	}
	return model.Update(ctx, test, db.Values{"link_blocklist_scanned_at": now})
}

func lookupKey(lookup linkLookup) string {
	return lookup.kind + "\x00" + lookup.target
}

// normalizeSeedLinkListOutcome reclassifies unknown 127.x listing codes as errors on the seed link path only.
func normalizeSeedLinkListOutcome(zone string, outcome dnsbl.Result) dnsbl.Result {
	if outcome.Status != dnsbl.Listed {
		return outcome
	}
	if strings.TrimSpace(dnsbl.ListedNote(zone, outcome.ReturnCode)) != "" {
		return outcome
	}
	if seedLinkUnknownListedCode(outcome.ReturnCode) {
		outcome.Status = dnsbl.Error
		outcome.Error = "lookup failed"
	}
	return outcome
}

func seedLinkUnknownListedCode(code string) bool {
	code = strings.TrimSpace(code)
	if code == "" {
		return false
	}
	addr, err := netip.ParseAddr(code)
	if err != nil || !addr.Is4() {
		return false
	}
	return addr.As4()[0] == 127
}

func hostHadApplicableBlocklists(host models.SeedLinkHost, domain, ipv4, ipv6 []models.Blocklist) bool {
	for _, lookup := range linkLookupsForHost(host) {
		if len(listsForKind(domain, ipv4, ipv6, lookup.kind)) > 0 {
			return true
		}
	}
	return false
}

func linkLookupsForHost(row models.SeedLinkHost) []linkLookup {
	if row.IsIP {
		kind, err := dnsbl.IPKind(row.Host)
		if err != nil {
			return nil
		}
		return []linkLookup{{kind: kind, target: row.Host}}
	}
	out := []linkLookup{{kind: "domain", target: row.Host}}
	if org, err := OrganizationalDomain(row.Host); err == nil && org != "" && org != row.Host {
		out = append(out, linkLookup{kind: "domain", target: org})
	}
	return out
}

func listsForKind(domain, ipv4, ipv6 []models.Blocklist, kind string) []models.Blocklist {
	switch kind {
	case "domain":
		return domain
	case "ipv4":
		return ipv4
	case "ipv6":
		return ipv6
	default:
		return nil
	}
}

func upsertSeedLinkListing(ctx context.Context, testID int64, host, lookupTarget string, list *models.Blocklist, result listResult) error {
	outcome := result.outcome
	row := models.SeedLinkListing{
		SeedTestID:   testID,
		Host:         host,
		LookupTarget: lookupTarget,
		BlocklistID:  list.ID,
		Status:       outcome.Status,
		DurationMS:   outcome.Duration.Milliseconds(),
		CheckedAt:    date.Now(ctx),
	}
	if outcome.ReturnCode != "" {
		code := outcome.ReturnCode
		row.ReturnCode = &code
	}
	if outcome.Status == dnsbl.Listed {
		if note := dnsbl.ListedNote(list.Zone, outcome.ReturnCode); note != "" {
			row.Note = &note
		}
	}
	if outcome.Status == dnsbl.Error {
		cat := dnsbl.LookupErrorCategory(list.Zone, outcome)
		row.ErrorCategory = &cat
	}
	existing, err := model.Query[models.SeedLinkListing]().
		WhereEq("seed_test_id", testID).
		WhereEq("host", host).
		WhereEq("blocklist_id", list.ID).
		WhereEq("lookup_target", lookupTarget).
		First(ctx)
	if db.IsNotFound(err) {
		return model.Create(ctx, &row)
	}
	if err != nil {
		return err
	}
	return model.Update(ctx, &existing, db.Values{
		"status":         row.Status,
		"return_code":    row.ReturnCode,
		"error_category": row.ErrorCategory,
		"note":           row.Note,
		"duration_ms":    row.DurationMS,
		"checked_at":     row.CheckedAt,
	})
}

func hostLinkBlocklistStatus(rows []models.SeedLinkListing, applicableLists bool) string {
	if len(rows) == 0 {
		if !applicableLists {
			return "not_checked"
		}
		return "clean"
	}
	listed, clean, errors, broaderOnly := false, false, false, true
	for _, row := range rows {
		switch row.Status {
		case dnsbl.Listed:
			listed = true
			if row.Blocklist == nil || !isBroaderUCEPROTECTList(row.Blocklist.Name) {
				broaderOnly = false
			}
		case dnsbl.Clean:
			clean = true
			broaderOnly = false
		case dnsbl.Error:
			errors = true
			broaderOnly = false
		}
	}
	switch {
	case listed && broaderOnly:
		return "listed_broader"
	case listed:
		return "listed"
	case errors && clean:
		return "incomplete"
	case errors:
		return "error"
	default:
		return "clean"
	}
}

func isBroaderUCEPROTECTList(name string) bool {
	return strings.Contains(name, "UCEPROTECT Level 2") || strings.Contains(name, "UCEPROTECT Level 3")
}

func listScopeHint(name string) string {
	switch name {
	case "UCEPROTECT Level 2":
		return "Broader network listing; treat as lower confidence than a single-IP list."
	case "UCEPROTECT Level 3":
		return "Whole ASN listing; broader and lower confidence than a single-IP list."
	default:
		return ""
	}
}

// PresentSeedLinkBlocklists shapes link blocklist scan results for the seed test page.
func PresentSeedLinkBlocklists(ctx context.Context, test *models.SeedTest, listings []models.SeedLinkListing) map[string]any {
	if test.Diagnostics == nil || test.Diagnostics.V.LinkHosts == nil {
		return map[string]any{"recorded": false}
	}
	linkHosts := test.Diagnostics.V.LinkHosts
	domainLists, ipv4Lists, ipv6Lists, _ := enabledBlocklistsByKind(ctx)

	if test.LinkBlocklistScannedAt == nil {
		if len(linkHosts.Hosts) == 0 {
			return map[string]any{
				"recorded": true,
				"state":    "no_links",
				"hosts":    []any{},
			}
		}
		state := "pending"
		if seedLinkBlocklistPendingStale(test, date.Now(ctx)) {
			state = "pending_stale"
		}
		out := map[string]any{
			"recorded":    true,
			"state":       state,
			"reload_hint": true,
			"hosts":       presentLinkBlocklistHosts(linkHosts.Hosts, listings, domainLists, ipv4Lists, ipv6Lists),
		}
		if state == "pending_stale" {
			out["section_next_steps"] = []string{"Send a new test to check link blocklists again."}
		}
		return out
	}
	if len(linkHosts.Hosts) == 0 {
		return map[string]any{
			"recorded": true,
			"state":    "no_links",
			"hosts":    []any{},
		}
	}
	return map[string]any{
		"recorded":   true,
		"state":      "ready",
		"scanned_at": test.LinkBlocklistScannedAt,
		"hosts":      presentLinkBlocklistHosts(linkHosts.Hosts, listings, domainLists, ipv4Lists, ipv6Lists),
	}
}

func seedLinkBlocklistPendingStale(test *models.SeedTest, now time.Time) bool {
	return test.ReceivedAt.Add(10 * time.Minute).Before(now)
}

func enabledBlocklistsByKind(ctx context.Context) (domain, ipv4, ipv6 []models.Blocklist, err error) {
	domain, err = model.Query[models.Blocklist]().WhereEq("kind", "domain").WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	ipv4, err = model.Query[models.Blocklist]().WhereEq("kind", "ipv4").WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	ipv6, err = model.Query[models.Blocklist]().WhereEq("kind", "ipv6").WhereEq("enabled", true).Get(ctx)
	return domain, ipv4, ipv6, err
}

func presentLinkBlocklistHosts(hosts []models.SeedLinkHost, listings []models.SeedLinkListing, domain, ipv4, ipv6 []models.Blocklist) []map[string]any {
	byHost := map[string][]models.SeedLinkListing{}
	for _, row := range listings {
		byHost[row.Host] = append(byHost[row.Host], row)
	}
	out := make([]map[string]any, 0, len(hosts))
	for _, host := range hosts {
		rows := byHost[host.Host]
		applicable := hostHadApplicableBlocklists(host, domain, ipv4, ipv6)
		status := hostLinkBlocklistStatus(rows, applicable)
		item := map[string]any{
			"host":        host.Host,
			"status":      status,
			"next_steps":  linkBlocklistHostNextSteps(status, rows),
			"clean_count": linkBlocklistCleanCount(rows),
		}
		if len(rows) > 0 {
			item["listings"] = presentLinkBlocklistListings(rows)
			if issues := presentLinkBlocklistIssues(rows); len(issues) > 0 {
				item["issues"] = issues
			}
		}
		if status == "not_checked" {
			item["not_checked_message"] = "No blocklists that apply to this host are enabled. Ask an admin to enable some."
		}
		out = append(out, item)
	}
	return out
}

func linkBlocklistCleanCount(rows []models.SeedLinkListing) int {
	n := 0
	for _, row := range rows {
		if row.Status == dnsbl.Clean {
			n++
		}
	}
	return n
}

func linkBlocklistHostNextSteps(status string, rows []models.SeedLinkListing) []string {
	switch status {
	case "listed", "listed_broader":
		return []string{
			"If you control this link, remove or replace it. For a third-party or click-tracking domain, contact the site owner or your ESP.",
		}
	case "incomplete", "error":
		steps := []string{"This host may still be listed. Send a new test to check again."}
		for _, row := range rows {
			if row.Status == dnsbl.Error && row.ErrorCategory != nil && *row.ErrorCategory == "refused_or_blocked" {
				steps = append(steps, "The DNS resolver refused this list query. Public resolvers are often blocked.")
				break
			}
		}
		return steps
	case "clean":
		if n := linkBlocklistCleanCount(rows); n > 0 {
			return []string{fmt.Sprintf("Clean on %d lists.", n)}
		}
		return nil
	default:
		return nil
	}
}

func presentLinkBlocklistListings(rows []models.SeedLinkListing) []map[string]any {
	var listed []models.SeedLinkListing
	for _, row := range rows {
		if row.Status == dnsbl.Listed {
			listed = append(listed, row)
		}
	}
	sort.Slice(listed, func(i, j int) bool {
		return linkBlocklistListRank(listed[i]) < linkBlocklistListRank(listed[j])
	})

	hits := make([]map[string]any, 0, len(listed))
	for _, row := range listed {
		name := ""
		zone := ""
		delistURL := ""
		if row.Blocklist != nil {
			name = row.Blocklist.Name
			zone = row.Blocklist.Zone
			if row.Blocklist.DelistURL != nil {
				delistURL = *row.Blocklist.DelistURL
			}
		}
		code := ""
		if row.ReturnCode != nil {
			code = *row.ReturnCode
		}
		meaning := linkBlocklistListingMeaning(zone, code, row.Note)
		entry := map[string]any{
			"list_name":   name,
			"zone":        zone,
			"scope_hint":  listScopeHint(name),
			"return_code": code,
			"meaning":     meaning,
			"delist_url":  delistURL,
		}
		if row.LookupTarget != row.Host {
			entry["lookup_target"] = row.LookupTarget
		}
		hits = append(hits, entry)
	}
	return hits
}

func linkBlocklistListRank(row models.SeedLinkListing) int {
	name := ""
	if row.Blocklist != nil {
		name = row.Blocklist.Name
	}
	if isBroaderUCEPROTECTList(name) {
		return 100
	}
	return 0
}

func linkBlocklistListingMeaning(zone, code string, stored *string) string {
	if stored != nil && strings.TrimSpace(*stored) != "" {
		return displayListingNote(zone, *stored)
	}
	note := strings.TrimSpace(dnsbl.ListedNote(zone, code))
	if note != "" {
		return displayListingNote(zone, note)
	}
	if strings.TrimSpace(code) != "" {
		return code
	}
	return ""
}

func displayListingNote(zone, note string) string {
	zone = strings.ToLower(strings.Trim(strings.TrimSpace(zone), "."))
	switch zone {
	case "multi.uribl.com", "black.uribl.com":
		return strings.NewReplacer("black", "blacklist", "grey", "greylist", "red", "redlist").Replace(note)
	case "multi.surbl.org":
		return strings.NewReplacer(
			"DM", "domain",
			"PH", "phishing site",
			"MW", "malware site",
			"CT", "cracked-site",
			"ABUSE", "abused spamvertized site",
			"CR", "spam site (URIs in spam email)",
		).Replace(note)
	default:
		return note
	}
}

func presentLinkBlocklistIssues(rows []models.SeedLinkListing) []map[string]any {
	var out []map[string]any
	for _, row := range rows {
		if row.Status != dnsbl.Error {
			continue
		}
		name := ""
		if row.Blocklist != nil {
			name = row.Blocklist.Name
		}
		item := map[string]any{"list_name": name, "category": errorCategoryLabel(row.ErrorCategory)}
		if row.LookupTarget != row.Host {
			item["lookup_target"] = row.LookupTarget
		}
		out = append(out, item)
	}
	return out
}

func errorCategoryLabel(cat *string) string {
	if cat == nil {
		return "Lookup failed"
	}
	switch *cat {
	case "timeout":
		return "Timed out"
	case "refused_or_blocked":
		return "Query refused or blocked"
	case "lookup_failed":
		return "Lookup failed"
	default:
		return "Lookup failed"
	}
}
