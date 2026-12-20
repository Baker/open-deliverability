package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorImports(ctx context.Context) error {
	if err := schema.Create(ctx, "monitor_imports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("filename")
		table.String("status").Default("draft")
		table.String("label").Default("")
		table.JSON("group_ids").Default("[]")
		table.Integer("ready").Default(0)
		table.Integer("processed").Default(0)
		table.Integer("imported").Default(0)
		table.Integer("skipped").Default(0)
		table.Text("failure").Nullable()
		table.Timestamps()

		table.Index("team_id", "kind", "id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "monitor_import_rows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitor_import_id").Constrained().CascadeOnDelete()
		table.Integer("source_line")
		table.Text("raw_value")
		table.String("canonical").Default("")
		table.String("label").Default("")
		table.String("status")
		table.String("error_category").Nullable()
		table.Text("error_message").Nullable()
		table.Timestamps()

		table.Index("monitor_import_id", "status", "source_line")
	})
}
