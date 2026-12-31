package actions

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/models"
	"app/services"
)

const lookupParallelism = 8

func CheckIP(ctx context.Context, ip *models.MonitoredIP) error {
	if ip.Kind != "ipv4" && ip.Kind != "ipv6" {
		return fmt.Errorf("monitored ip %d has no address family", ip.ID)
	}
	return checkTarget(ctx, ip.Kind, ip.Address, ip)
}

func CheckDomain(ctx context.Context, domain *models.MonitoredDomain) error {
	return checkTarget(ctx, "domain", domain.Domain, domain)
}

func checkTarget(ctx context.Context, kind, target string, parent any) error {
	lists, err := model.Query[models.Blocklist]().WhereEq("kind", kind).WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return err
	}

	results := queryLists(ctx, kind, target, lists)
	now := date.Now(ctx)
	statuses := make([]string, 0, len(results))
	blocklistIDs := make([]int64, 0, len(results))
	for _, result := range results {
		statuses = append(statuses, result.outcome.Status)
		check := models.BlocklistCheck{
			BlocklistID: result.list.ID,
			Status:      result.outcome.Status,
			DurationMS:  result.outcome.Duration.Milliseconds(),
			CheckedAt:   now,
		}
		if result.outcome.ReturnCode != "" {
			check.ReturnCode = &result.outcome.ReturnCode
		}
		if result.outcome.Error != "" {
			reason := result.outcome.Error
			check.Error = &reason
		}
		if err := createCheck(ctx, parent, &check); err != nil {
			return err
		}
		blocklistIDs = append(blocklistIDs, result.list.ID)
	}

	targetType, targetID, ok := blocklistTarget(parent)
	if ok {
		if err := SyncListingEvents(ctx, targetType, targetID, blocklistIDs); err != nil {
			slog.ErrorContext(ctx, "Listing event sync failed.", "target_type", targetType, "target_id", targetID, "error", err)
		}
	}

	rollup := dnsbl.Rollup(statuses)
	switch record := parent.(type) {
	case *models.MonitoredIP:
		return model.Update(ctx, record, db.Values{"last_status": rollup})
	case *models.MonitoredDomain:
		return model.Update(ctx, record, db.Values{"last_status": rollup})
	default:
		return nil
	}
}

type listResult struct {
	list    models.Blocklist
	outcome dnsbl.Result
}

func queryLists(ctx context.Context, kind, target string, lists []models.Blocklist) []listResult {
	results := make([]listResult, len(lists))
	if len(lists) == 0 {
		return results
	}
	resolver := services.From(ctx).DNS
	slots := make(chan struct{}, lookupParallelism)
	var group sync.WaitGroup
	for i, list := range lists {
		group.Add(1)
		go func() {
			defer group.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			results[i] = listResult{list: list, outcome: dnsbl.Query(ctx, resolver, kind, list.Zone, queryZoneText(list.QueryZone), target)}
		}()
	}
	group.Wait()
	return results
}

// EnabledScan is the newest sweep of each list still turned on. A disabled list
// is skipped. Answers a few seconds apart are one sweep, and a listed answer in
// that sweep wins.
func EnabledScan(ctx context.Context, kind string, targetID int64) (statuses []string, when time.Time, ok bool, err error) {
	rows, err := model.Query[models.BlocklistCheck]().
		With("blocklist").
		WhereEq("target_type", kind).
		WhereEq("target_id", targetID).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(1024).
		Get(ctx)
	if err != nil || len(rows) == 0 {
		return nil, time.Time{}, false, err
	}
	status := map[int64]string{}
	newest := map[int64]time.Time{}
	order := make([]int64, 0)
	for _, row := range rows {
		if row.Blocklist != nil && !row.Blocklist.Enabled {
			continue
		}
		if at, seen := newest[row.BlocklistID]; seen {
			if at.Sub(row.CheckedAt) >= sweepGap {
				continue
			}
			status[row.BlocklistID] = sweepStatus(status[row.BlocklistID], row.Status)
			continue
		}
		if !ok {
			when = row.CheckedAt
			ok = true
		}
		newest[row.BlocklistID] = row.CheckedAt
		status[row.BlocklistID] = row.Status
		order = append(order, row.BlocklistID)
	}
	for _, id := range order {
		statuses = append(statuses, status[id])
	}
	return statuses, when, ok, nil
}

func sweepStatus(current, next string) string {
	if current == dnsbl.Listed || next == dnsbl.Listed {
		return dnsbl.Listed
	}
	if current == dnsbl.Clean || next == dnsbl.Clean {
		return dnsbl.Clean
	}
	return next
}

// RefreshLastStatus stores the rollup of each monitor's enabled lists.
func RefreshLastStatus(ctx context.Context) error {
	ips, err := model.Query[models.MonitoredIP]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range ips {
		if err := storeStatus(ctx, &ips[i], ips[i].MorphName(), ips[i].ID, ips[i].LastStatus); err != nil {
			return err
		}
	}
	domains, err := model.Query[models.MonitoredDomain]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range domains {
		if err := storeStatus(ctx, &domains[i], domains[i].MorphName(), domains[i].ID, domains[i].LastStatus); err != nil {
			return err
		}
	}
	return nil
}

func storeStatus(ctx context.Context, record any, kind string, id int64, current string) error {
	statuses, _, ok, err := EnabledScan(ctx, kind, id)
	if err != nil {
		return err
	}
	status := "unknown"
	if ok {
		status = dnsbl.Rollup(statuses)
	}
	if status == current {
		return nil
	}
	switch row := record.(type) {
	case *models.MonitoredIP:
		return model.Update(ctx, row, db.Values{"last_status": status})
	case *models.MonitoredDomain:
		return model.Update(ctx, row, db.Values{"last_status": status})
	default:
		return nil
	}
}

func zoneText(zone *string) string {
	if zone == nil {
		return ""
	}
	return *zone
}

func queryZoneText(zone *crypt.Encrypted[string]) string {
	if zone == nil {
		return ""
	}
	return zone.Value
}

func blocklistTarget(parent any) (targetType string, targetID int64, ok bool) {
	switch record := parent.(type) {
	case *models.MonitoredIP:
		return record.MorphName(), record.ID, true
	case *models.MonitoredDomain:
		return record.MorphName(), record.ID, true
	default:
		return "", 0, false
	}
}

func createCheck(ctx context.Context, parent any, check *models.BlocklistCheck) error {
	switch record := parent.(type) {
	case *models.MonitoredIP:
		return model.CreateRelated(ctx, record, check, "checks")
	case *models.MonitoredDomain:
		return model.CreateRelated(ctx, record, check, "checks")
	default:
		return model.Create(ctx, check)
	}
}
