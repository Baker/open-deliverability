package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func allowMultipleSeedAddresses(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Default("owner")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "seed_addresses", func(table *schema.Blueprint) {
		table.DropUnique("seed_addresses_team_id_unique")
		table.Index("team_id")
	})
}
