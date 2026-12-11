package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/database/seeders"
)

func splitBlocklistIPKinds(ctx context.Context) error {
	// 000009 replaced the 0spam homepage only while the catalog kind was still "ip".
	for _, list := range seeders.Catalog {
		if list.Zone != "bl.0spam.org" || list.DelistURL == nil {
			continue
		}
		if _, err := db.Table("blocklists").
			WhereEq("zone", list.Zone).
			WhereEq("delist_url", "https://0spam.org/").
			Update(ctx, db.Values{"delist_url": *list.DelistURL}); err != nil {
			return err
		}
	}
	if _, err := db.Table("blocklists").WhereEq("kind", "ip").Update(ctx, db.Values{"kind": "ipv4"}); err != nil {
		return err
	}
	return seeders.Blocklists(ctx)
}
