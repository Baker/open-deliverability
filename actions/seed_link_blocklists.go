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
	"app/dnsbl/resolvers"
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
		var zenAddrs []netip.Addr
		var zenAddrsLoaded bool
		for i := range raw {
			if isZenBlocklistZone(lists[i].Zone) {
				if !zenAddrsLoaded {
					zenAddrs = seedZenLookupAddrs(ctx, lookup.kind, lists[i].Zone, lookup.target)
					zenAddrsLoaded = true
				}
				raw[i].outcome, raw[i].seedNote = seedPrepareZenFromAddrs(raw[i].outcome, zenAddrs)
				continue
			}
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
				if err := upsertSeedLinkListing(ctx, test.ID, host, lookup.kind, lookup.target, &lists[i], result); err != nil {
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

// normalizeSeedLinkListOutcome reclassifies listing codes that fall outside a decoder's documented set as errors.
// Lists with no catalog decoder keep any 127.x answer as listed (raw return code shown).
func normalizeSeedLinkListOutcome(zone string, outcome dnsbl.Result) dnsbl.Result {
	if outcome.Status != dnsbl.Listed {
		return outcome
	}
	if !resolvers.HasListingDecoder(zone) {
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

func upsertSeedLinkListing(ctx context.Context, testID int64, host string, _ string, lookupTarget string, list *models.Blocklist, result listResult) error {
	outcome := result.outcome
	zenNote := result.seedNote
	if !isZenBlocklistZone(list.Zone) {
		outcome = normalizeSeedLinkListOutcome(list.Zone, outcome)
	}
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
	if zenNote != nil {
		row.Note = zenNote
	} else if outcome.Status == dnsbl.Listed {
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

func hostLinkBlocklistStatus(rows []models.SeedLinkListing, scanned bool) string {
	if len(rows) == 0 {
		if scanned {
			return "not_checked"
		}
		return "pending"
	}
	listed, clean, errors, broaderOnly := false, false, false, true
	for _, row := range rows {
		switch row.Status {
		case dnsbl.Listed:
			if !seedLinkRowCountsAsSpamListing(row) {
				break
			}
			listed = true
			if row.Blocklist == nil || !isBroaderUCEPROTECTList(row.Blocklist.Name) {
				broaderOnly = false
			}
		case dnsbl.Clean:
			clean = true
		case dnsbl.Error:
			errors = true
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
			"hosts":       presentLinkBlocklistHosts(linkHosts.Hosts, listings, domainLists, ipv4Lists, ipv6Lists, false),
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
		"hosts":      presentLinkBlocklistHosts(linkHosts.Hosts, listings, domainLists, ipv4Lists, ipv6Lists, true),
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

func presentLinkBlocklistHosts(hosts []models.SeedLinkHost, listings []models.SeedLinkListing, domain, ipv4, ipv6 []models.Blocklist, scanned bool) []map[string]any {
	byHost := map[string][]models.SeedLinkListing{}
	for _, row := range listings {
		byHost[row.Host] = append(byHost[row.Host], row)
	}
	out := make([]map[string]any, 0, len(hosts))
	for _, host := range hosts {
		rows := byHost[host.Host]
		status := hostLinkBlocklistStatus(rows, scanned)
		item := map[string]any{
			"host":       host.Host,
			"status":     status,
			"next_steps": linkBlocklistHostNextSteps(status, rows),
		}
		if status != "clean" {
			if n := linkBlocklistDistinctCleanCount(rows); n > 0 {
				item["clean_count"] = n
			}
		}
		if len(rows) > 0 {
			item["listings"] = presentLinkBlocklistListings(rows)
			if notes := presentLinkBlocklistZenPolicyNotes(rows); len(notes) > 0 {
				item["policy_notes"] = notes
			}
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

func linkBlocklistDistinctCleanCount(rows []models.SeedLinkListing) int {
	seen := map[int64]struct{}{}
	for _, row := range rows {
		if row.Status != dnsbl.Clean {
			continue
		}
		if row.BlocklistID != 0 {
			seen[row.BlocklistID] = struct{}{}
			continue
		}
		if row.Blocklist != nil {
			seen[row.Blocklist.ID] = struct{}{}
		}
	}
	return len(seen)
}

func linkBlocklistCleanCountPhrase(n int) string {
	if n == 1 {
		return "Clean on 1 list."
	}
	return fmt.Sprintf("Clean on %d lists.", n)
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
		if n := linkBlocklistDistinctCleanCount(rows); n > 0 {
			steps = append(steps, linkBlocklistCleanCountPhrase(n))
		}
		return steps
	case "clean":
		if n := linkBlocklistDistinctCleanCount(rows); n > 0 {
			return []string{linkBlocklistCleanCountPhrase(n)}
		}
		return nil
	default:
		return nil
	}
}

func presentLinkBlocklistZenPolicyNotes(rows []models.SeedLinkListing) []map[string]any {
	var out []map[string]any
	seen := false
	for _, row := range rows {
		if !seedLinkRowZenHasPBL(row) {
			continue
		}
		name := ""
		if row.Blocklist != nil {
			name = row.Blocklist.Name
		}
		out = append(out, map[string]any{
			"list_name": name,
			"message":   seedZenPBLUserFacing,
		})
		seen = true
		break
	}
	if !seen {
		return nil
	}
	return out
}

func presentLinkBlocklistListings(rows []models.SeedLinkListing) []map[string]any {
	var listed []models.SeedLinkListing
	for _, row := range rows {
		if seedLinkRowCountsAsSpamListing(row) {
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
		if isZenBlocklistZone(zone) && code != "" {
			meaning = seedZenListingMeaning(code)
		}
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
	if isZenBlocklistZone(zone) {
		if code != "" {
			return seedZenListingMeaning(code)
		}
		return ""
	}
	if stored != nil && strings.TrimSpace(*stored) != "" {
		note := strings.TrimSpace(*stored)
		if i := strings.Index(note, seedZenNotePBLSuffix); i >= 0 {
			note = note[:i]
		}
		if note != "" && note != "zen:pbl" {
			return displayListingNote(zone, note)
		}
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

var surblTokenLabels = map[string]string{
	"DM":    "disposable mail domain",
	"PH":    "phishing site",
	"MW":    "malware site",
	"CT":    "click tracker domain",
	"ABUSE": "abused spamvertized site",
	"CR":    "cracked site",
}

func surblDisplayNote(note string) string {
	note = strings.TrimSpace(note)
	if note == "" {
		return ""
	}
	parts := strings.Split(note, ", ")
	labels := make([]string, 0, len(parts))
	for _, token := range parts {
		token = strings.TrimSpace(token)
		if label, ok := surblTokenLabels[token]; ok {
			labels = append(labels, label)
		} else if token != "" {
			labels = append(labels, token)
		}
	}
	return strings.Join(labels, ", ")
}

func displayListingNote(zone, note string) string {
	zone = strings.ToLower(strings.Trim(strings.TrimSpace(zone), "."))
	switch zone {
	case "multi.uribl.com", "black.uribl.com":
		return strings.NewReplacer("black", "blacklist", "grey", "greylist", "red", "redlist").Replace(note)
	case "multi.surbl.org":
		return surblDisplayNote(note)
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
