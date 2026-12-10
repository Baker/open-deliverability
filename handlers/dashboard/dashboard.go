package dashboard

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/dnsbl"
	"app/models"
)

type listedMonitor struct {
	Kind   string `json:"kind"`
	ID     int64  `json:"id"`
	Label  string `json:"label"`
	Target string `json:"target"`
}

type recentScan struct {
	Target    string    `json:"target"`
	Href      string    `json:"href"`
	Listed    int       `json:"listed"`
	Total     int       `json:"total"`
	Status    string    `json:"status"`
	CheckedAt time.Time `json:"checked_at"`
}

func Show(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	listedIPs, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).WhereEq("last_status", "listed").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	listedDomains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).WhereEq("last_status", "listed").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	tests, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WithCount("placements").
		Latest("created_at").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	listed, err := listedNow(r, teamID)
	if err != nil {
		return web.Fail(err)
	}
	scans, err := recentScans(r, teamID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"counts": map[string]int{
			"ips":            ips,
			"domains":        domains,
			"listed_ips":     listedIPs,
			"listed_domains": listedDomains,
		},
		"listed": listed,
		"checks": scans,
		"tests":  tests,
	})
}

func listedNow(r *web.Request, teamID int64) ([]listedMonitor, error) {
	ips, err := model.Query[models.MonitoredIP]().
		WhereEq("team_id", teamID).
		WhereEq("last_status", "listed").
		Latest("updated_at").
		Limit(8).
		Get(r)
	if err != nil {
		return nil, err
	}
	domains, err := model.Query[models.MonitoredDomain]().
		WhereEq("team_id", teamID).
		WhereEq("last_status", "listed").
		Latest("updated_at").
		Limit(8).
		Get(r)
	if err != nil {
		return nil, err
	}

	listed := make([]listedMonitor, 0, len(ips)+len(domains))
	for _, ip := range ips {
		listed = append(listed, listedMonitor{Kind: "ip", ID: ip.ID, Label: ip.Label, Target: ip.Address})
	}
	for _, domain := range domains {
		listed = append(listed, listedMonitor{Kind: "domain", ID: domain.ID, Label: domain.Label, Target: domain.Domain})
	}
	return listed, nil
}

func recentScans(r *web.Request, teamID int64) ([]recentScan, error) {
	ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).Get(r)
	if err != nil {
		return nil, err
	}
	domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).Get(r)
	if err != nil {
		return nil, err
	}

	scans := make([]recentScan, 0, len(ips)+len(domains))
	for _, ip := range ips {
		scan, ok, err := latestScan(r, ip.MorphName(), ip.ID, ip.Address, "/monitored-ips/"+strconv.FormatInt(ip.ID, 10))
		if err != nil {
			return nil, err
		}
		if ok {
			scans = append(scans, scan)
		}
	}
	for _, domain := range domains {
		scan, ok, err := latestScan(r, domain.MorphName(), domain.ID, domain.Domain, "/monitored-domains/"+strconv.FormatInt(domain.ID, 10))
		if err != nil {
			return nil, err
		}
		if ok {
			scans = append(scans, scan)
		}
	}
	slices.SortFunc(scans, func(a, b recentScan) int {
		if a.CheckedAt.Equal(b.CheckedAt) {
			return strings.Compare(a.Target, b.Target)
		}
		if a.CheckedAt.After(b.CheckedAt) {
			return -1
		}
		return 1
	})
	if len(scans) > 8 {
		scans = scans[:8]
	}
	return scans, nil
}

func latestScan(ctx context.Context, kind string, id int64, target, href string) (recentScan, bool, error) {
	rows, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", kind).
		WhereEq("target_id", id).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(64).
		Get(ctx)
	if err != nil {
		return recentScan{}, false, err
	}
	if len(rows) == 0 {
		return recentScan{}, false, nil
	}

	when := rows[0].CheckedAt
	seen := make(map[int64]struct{}, len(rows))
	statuses := make([]string, 0, len(rows))
	for _, row := range rows {
		if _, ok := seen[row.BlocklistID]; ok {
			break
		}
		seen[row.BlocklistID] = struct{}{}
		statuses = append(statuses, row.Status)
	}
	listed := 0
	for _, status := range statuses {
		if status == dnsbl.Listed {
			listed++
		}
	}
	return recentScan{
		Target:    target,
		Href:      href,
		Listed:    listed,
		Total:     len(statuses),
		Status:    dnsbl.Rollup(statuses),
		CheckedAt: when,
	}, true, nil
}
