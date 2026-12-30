package migrations

import (
	"context"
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

func hardenMonitorAndDelistURLs(ctx context.Context) error {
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
		key := strings.TrimSpace(row.Value) + "\x00" + itoa64(row.TeamID)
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

func itoa64(value int64) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	var buf [20]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
