package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTwoFactorToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("two_factor").Nullable()
	})
}
