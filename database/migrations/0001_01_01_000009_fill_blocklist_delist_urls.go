package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/database/seeders"
)

func fillBlocklistDelistURLs(ctx context.Context) error {
	for _, list := range seeders.Catalog {
		if list.DelistURL == nil {
			continue
		}
		// The catalog seeder skips a zone that already exists, including rows
		// inserted before that zone had a removal page.
		if _, err := db.Table("blocklists").
			WhereEq("zone", list.Zone).
			WhereEq("kind", list.Kind).
			WhereNull("delist_url").
			Update(ctx, db.Values{"delist_url": *list.DelistURL}); err != nil {
			return err
		}
	}
	// The first link migration stored the 0spam homepage. The check page accepts the address.
	for _, list := range seeders.Catalog {
		if list.Zone != "bl.0spam.org" || list.Kind != "ip" || list.DelistURL == nil {
			continue
		}
		if _, err := db.Table("blocklists").
			WhereEq("zone", list.Zone).
			WhereEq("kind", list.Kind).
			WhereEq("delist_url", "https://0spam.org/").
			Update(ctx, db.Values{"delist_url": *list.DelistURL}); err != nil {
			return err
		}
	}
	return nil
}
