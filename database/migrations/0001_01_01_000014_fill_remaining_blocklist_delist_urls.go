package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/database/seeders"
)

func fillRemainingBlocklistDelistURLs(ctx context.Context) error {
	for _, list := range seeders.Catalog {
		if list.DelistURL == nil {
			continue
		}
		// The catalog seeder skips a zone that already exists, so a removal
		// page added later never reaches that row.
		if _, err := db.Table("blocklists").
			WhereEq("zone", list.Zone).
			WhereEq("kind", list.Kind).
			WhereNull("delist_url").
			Update(ctx, db.Values{"delist_url": *list.DelistURL}); err != nil {
			return err
		}
	}
	return nil
}
