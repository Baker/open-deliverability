package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func dropRoleFromUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("role")
	})
}
