package migrations

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

type monitorRow struct {
	ID     int64  `db:"id"`
	TeamID int64  `db:"team_id"`
	Value  string `db:"value"`
}

type delistRow struct {
	ID        int64   `db:"id"`
	DelistURL *string `db:"delist_url"`
}

func HardenMonitorAndDelistURLs(ctx context.Context) error {
	if err := dedupeTeamMonitors(ctx, "monitored_ips", "address"); err != nil {
		return err
	}
	if err := dedupeTeamMonitors(ctx, "monitored_domains", "domain"); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "monitored_ips", func(table *schema.Blueprint) {
		table.Unique("team_id", "address").Name("monitored_ips_team_address_unique")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "monitored_domains", func(table *schema.Blueprint) {
		table.Unique("team_id", "domain").Name("monitored_domains_team_domain_unique")
	}); err != nil {
		return err
	}

	var rows []delistRow
	if err := db.Table("blocklists").WhereNotNull("delist_url").Select("id", "delist_url").GetInto(ctx, &rows); err != nil {
		return err
	}
	for _, row := range rows {
		if row.DelistURL == nil || !strings.HasPrefix(*row.DelistURL, "http://") {
			continue
		}
		if _, err := db.Table("blocklists").WhereEq("id", row.ID).Update(ctx, db.Values{
			"delist_url": "https://" + strings.TrimPrefix(*row.DelistURL, "http://"),
		}); err != nil {
			return err
		}
	}
	return nil
}

func dedupeTeamMonitors(ctx context.Context, table, column string) error {
	var rows []monitorRow
	if err := db.Table(table).Select("id", "team_id", column+" as value").OrderBy("id").GetInto(ctx, &rows); err != nil {
		return err
	}
	seen := map[string]struct{}{}
	for _, row := range rows {
		key := strings.TrimSpace(row.Value) + "\x00" + strconv.FormatInt(row.TeamID, 10)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			continue
		}
		if _, err := db.Table(table).WhereEq("id", row.ID).Delete(ctx); err != nil {
			return err
		}
	}
	return nil
}
