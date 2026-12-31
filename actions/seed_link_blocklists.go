package actions

import (
	"context"
	"fmt"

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
			key := lookup.kind + "\x00" + lookup.target
			if _, ok := unique[key]; ok {
				continue
			}
			unique[key] = lookup
			plans[row.Host] = append(plans[row.Host], lookup)
		}
	}

	cache := map[string][]listResult{}
	for key, lookup := range unique {
		lists := listsForKind(domainLists, ipv4Lists, ipv6Lists, lookup.kind)
		cache[key] = QueryLists(ctx, lookup.kind, lookup.target, lists)
	}

	for host, lookups := range plans {
		for _, lookup := range lookups {
			key := lookup.kind + "\x00" + lookup.target
			results := cache[key]
			lists := listsForKind(domainLists, ipv4Lists, ipv6Lists, lookup.kind)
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

func hostLinkBlocklistStatus(rows []models.SeedLinkListing) string {
	if len(rows) == 0 {
		return "clean"
	}
	listed, clean, errors := false, false, false
	for _, row := range rows {
		switch row.Status {
		case dnsbl.Listed:
			listed = true
		case dnsbl.Clean:
			clean = true
		case dnsbl.Error:
			errors = true
		}
	}
	switch {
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
func PresentSeedLinkBlocklists(test *models.SeedTest, listings []models.SeedLinkListing) map[string]any {
	if test.Diagnostics == nil || test.Diagnostics.V.LinkHosts == nil {
		return map[string]any{"recorded": false}
	}
	linkHosts := test.Diagnostics.V.LinkHosts
	if test.LinkBlocklistScannedAt == nil {
		if len(linkHosts.Hosts) == 0 {
			return map[string]any{
				"recorded": true,
				"state":    "no_links",
				"hosts":    []any{},
			}
		}
		return map[string]any{
			"recorded": true,
			"state":    "pending",
			"hosts":    presentLinkBlocklistHosts(linkHosts.Hosts, listings),
		}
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
		"hosts":      presentLinkBlocklistHosts(linkHosts.Hosts, listings),
	}
}

func presentLinkBlocklistHosts(hosts []models.SeedLinkHost, listings []models.SeedLinkListing) []map[string]any {
	byHost := map[string][]models.SeedLinkListing{}
	for _, row := range listings {
		byHost[row.Host] = append(byHost[row.Host], row)
	}
	out := make([]map[string]any, 0, len(hosts))
	for _, host := range hosts {
		rows := byHost[host.Host]
		item := map[string]any{
			"host":   host.Host,
			"status": hostLinkBlocklistStatus(rows),
		}
		if len(rows) > 0 {
			item["listings"] = presentLinkBlocklistListings(rows)
			if issues := presentLinkBlocklistIssues(rows); len(issues) > 0 {
				item["issues"] = issues
			}
		}
		out = append(out, item)
	}
	return out
}

func presentLinkBlocklistListings(rows []models.SeedLinkListing) []map[string]any {
	var hits []map[string]any
	for _, row := range rows {
		if row.Status != dnsbl.Listed {
			continue
		}
		name := ""
		zone := ""
		if row.Blocklist != nil {
			name = row.Blocklist.Name
			zone = row.Blocklist.Zone
		}
		entry := map[string]any{
			"list_name":  name,
			"zone":       zone,
			"scope_hint": listScopeHint(name),
		}
		if row.ReturnCode != nil {
			entry["return_code"] = *row.ReturnCode
		}
		if row.Note != nil && *row.Note != "" {
			entry["meaning"] = *row.Note
		}
		if row.LookupTarget != row.Host {
			entry["lookup_target"] = row.LookupTarget
		}
		hits = append(hits, entry)
	}
	return hits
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
