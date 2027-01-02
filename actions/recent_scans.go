package actions

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/models"
)

type RecentScan struct {
	Target    string    `json:"target"`
	Href      string    `json:"href"`
	Listed    int       `json:"listed"`
	Total     int       `json:"total"`
	Status    string    `json:"status"`
	CheckedAt time.Time `json:"checked_at"`
}

type recentTarget struct {
	Kind      string
	ID        int64
	Target    string
	CheckedAt time.Time
}

type latestScanRow struct {
	ID        int64     `db:"id"`
	Target    string    `db:"target"`
	CheckedAt time.Time `db:"checked_at"`
}

func RecentScans(ctx context.Context, teamID int64, limit int) ([]RecentScan, error) {
	if limit < 1 {
		limit = 8
	}
	targets, err := recentScanTargets(ctx, teamID, limit)
	if err != nil {
		return nil, err
	}
	scans := make([]RecentScan, 0, len(targets))
	for _, item := range targets {
		scan, ok, err := recentScanForTarget(ctx, item)
		if err != nil {
			return nil, err
		}
		if ok {
			scans = append(scans, scan)
		}
	}
	return scans, nil
}

func recentScanTargets(ctx context.Context, teamID int64, limit int) ([]recentTarget, error) {
	var ipModel models.MonitoredIP
	var domainModel models.MonitoredDomain
	ips, err := latestIPScanTargets(ctx, teamID, ipModel.MorphName())
	if err != nil {
		return nil, err
	}
	domains, err := latestDomainScanTargets(ctx, teamID, domainModel.MorphName())
	if err != nil {
		return nil, err
	}
	all := append(ips, domains...)
	slices.SortFunc(all, func(a, b recentTarget) int {
		if a.CheckedAt.Equal(b.CheckedAt) {
			return stringsCompare(a.Target, b.Target)
		}
		if a.CheckedAt.After(b.CheckedAt) {
			return -1
		}
		return 1
	})
	if len(all) > limit {
		all = all[:limit]
	}
	return all, nil
}

func stringsCompare(a, b string) int {
	if a == b {
		return 0
	}
	if a < b {
		return -1
	}
	return 1
}

func latestIPScanTargets(ctx context.Context, teamID int64, kind string) ([]recentTarget, error) {
	monitors, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).Get(ctx)
	if err != nil {
		return nil, err
	}
	return latestScanTargetsForMonitors(ctx, kind, monitors, func(i int) (int64, string) {
		return monitors[i].ID, monitors[i].Address
	}, len(monitors))
}

func latestDomainScanTargets(ctx context.Context, teamID int64, kind string) ([]recentTarget, error) {
	monitors, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).Get(ctx)
	if err != nil {
		return nil, err
	}
	return latestScanTargetsForMonitors(ctx, kind, monitors, func(i int) (int64, string) {
		return monitors[i].ID, monitors[i].Domain
	}, len(monitors))
}

func latestScanTargetsForMonitors[T any](ctx context.Context, kind string, monitors []T, at func(int) (int64, string), n int) ([]recentTarget, error) {
	if n == 0 {
		return nil, nil
	}
	ids := make([]int64, n)
	labels := make(map[int64]string, n)
	for i := range n {
		id, label := at(i)
		ids[i] = id
		labels[id] = label
	}
	var rows []struct {
		TargetID  int64     `db:"target_id"`
		CheckedAt time.Time `db:"checked_at"`
	}
	err := db.Table("blocklist_checks").
		Select("target_id").
		SelectRaw("max(checked_at) as checked_at").
		WhereEq("target_type", kind).
		WhereIn("target_id", ids).
		GroupBy("target_id").
		GetInto(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make([]recentTarget, 0, len(rows))
	for _, row := range rows {
		out = append(out, recentTarget{
			Kind:      kind,
			ID:        row.TargetID,
			Target:    labels[row.TargetID],
			CheckedAt: row.CheckedAt,
		})
	}
	return out, nil
}

func recentScanForTarget(ctx context.Context, item recentTarget) (RecentScan, bool, error) {
	statuses, when, ok, err := EnabledScan(ctx, item.Kind, item.ID)
	if err != nil || !ok {
		return RecentScan{}, false, err
	}
	listed := 0
	for _, status := range statuses {
		if status == dnsbl.Listed {
			listed++
		}
	}
	return RecentScan{
		Target:    item.Target,
		Href:      monitorHref(item.Kind, item.ID),
		Listed:    listed,
		Total:     len(statuses),
		Status:    dnsbl.Rollup(statuses),
		CheckedAt: when,
	}, true, nil
}

func monitorHref(kind string, id int64) string {
	var ip models.MonitoredIP
	if kind == ip.MorphName() {
		return "/monitored-ips/" + strconv.FormatInt(id, 10)
	}
	return "/monitored-domains/" + strconv.FormatInt(id, 10)
}
