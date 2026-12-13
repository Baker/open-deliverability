package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGroupDescription(ctx context.Context) error {
	return schema.Alter(ctx, "groups", func(table *schema.Blueprint) {
		table.Text("description").Nullable()
	})
}
