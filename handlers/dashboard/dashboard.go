package dashboard

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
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

type recentTest struct {
	ID              int64          `json:"id"`
	Subject         string         `json:"subject"`
	FromAddress     string         `json:"from_address"`
	Status          string         `json:"status"`
	ReceivedAt      time.Time      `json:"received_at"`
	PlacementsCount int            `json:"placements_count"`
	Placements      map[string]int `json:"placements"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := actions.EnsureCurrentTeam(r, user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		if _, ok := user.ActiveTeamID(r); !ok {
			return web.RedirectRoute("team.show")
		}
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)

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
	recent, err := recentTests(r, tests)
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
		"tests":  recent,
	})
}

func recentTests(ctx context.Context, tests []models.SeedTest) ([]recentTest, error) {
	ids := make([]int64, len(tests))
	for i, test := range tests {
		ids[i] = test.ID
	}
	tallies, err := placementTallies(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]recentTest, 0, len(tests))
	for _, test := range tests {
		placements := tallies[test.ID]
		if placements == nil {
			placements = map[string]int{}
		}
		out = append(out, recentTest{
			ID:              test.ID,
			Subject:         test.Subject,
			FromAddress:     test.FromAddress,
			Status:          test.Status,
			ReceivedAt:      test.ReceivedAt,
			PlacementsCount: test.PlacementsCount,
			Placements:      placements,
		})
	}
	return out, nil
}

type placementTally struct {
	SeedTestID int64
	Status     string
	Total      int
}

func placementTallies(ctx context.Context, ids []int64) (map[int64]map[string]int, error) {
	tallies := map[int64]map[string]int{}
	if len(ids) == 0 {
		return tallies, nil
	}
	var rows []placementTally
	err := db.Table("seed_placements").
		Select("seed_test_id", "status").
		SelectRaw("count(*) as total").
		WhereIn("seed_test_id", ids).
		GroupBy("seed_test_id", "status").
		GetInto(ctx, &rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if tallies[row.SeedTestID] == nil {
			tallies[row.SeedTestID] = map[string]int{}
		}
		tallies[row.SeedTestID][row.Status] = row.Total
	}
	return tallies, nil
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

	type candidate struct {
		kind   string
		id     int64
		target string
		href   string
		when   time.Time
	}
	found := make([]candidate, 0, 16)
	collect := func(kind string, id int64, target, href string) error {
		check, err := model.Query[models.BlocklistCheck]().
			WhereEq("target_type", kind).
			WhereEq("target_id", id).
			Latest("checked_at").
			OrderByDesc("id").
			First(r)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		found = append(found, candidate{kind: kind, id: id, target: target, href: href, when: check.CheckedAt})
		return nil
	}
	for _, ip := range ips {
		if err := collect(ip.MorphName(), ip.ID, ip.Address, "/monitored-ips/"+strconv.FormatInt(ip.ID, 10)); err != nil {
			return nil, err
		}
	}
	for _, domain := range domains {
		if err := collect(domain.MorphName(), domain.ID, domain.Domain, "/monitored-domains/"+strconv.FormatInt(domain.ID, 10)); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(found, func(a, b candidate) int {
		if a.when.Equal(b.when) {
			return strings.Compare(a.target, b.target)
		}
		if a.when.After(b.when) {
			return -1
		}
		return 1
	})
	if len(found) > 8 {
		found = found[:8]
	}

	scans := make([]recentScan, 0, len(found))
	for _, item := range found {
		scan, ok, err := latestScan(r, item.kind, item.id, item.target, item.href)
		if err != nil {
			return nil, err
		}
		if ok {
			scans = append(scans, scan)
		}
	}
	return scans, nil
}

func latestScan(ctx context.Context, kind string, id int64, target, href string) (recentScan, bool, error) {
	statuses, when, ok, err := actions.EnabledScan(ctx, kind, id)
	if err != nil || !ok {
		return recentScan{}, false, err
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
