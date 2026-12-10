package commands

import (
	"context"
	"fmt"
	"go/format"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
)

// ExportBlocklists writes the lists in the database into the seeder, in id order.
type ExportBlocklists struct{}

func (*ExportBlocklists) Name() string { return "blocklists:export" }
func (*ExportBlocklists) Description() string {
	return "Write the block lists from the database into the seeder"
}

func (*ExportBlocklists) Arguments() []laravel.Argument {
	return []laravel.Argument{{
		Name:        "path",
		Description: "File to write (defaults to database/seeders/blocklists.go)",
	}}
}

func (*ExportBlocklists) Run(ctx context.Context, c *console.Console) error {
	lists, err := model.Query[models.Blocklist]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	path := "database/seeders/blocklists.go"
	if len(c.Args) > 0 {
		path = c.Args[0]
	}
	body, err := formatCatalog(lists)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return err
	}
	c.Successf("Wrote %d block lists to %s.", len(lists), path)
	return nil
}

func formatCatalog(lists []models.Blocklist) ([]byte, error) {
	var b strings.Builder
	b.WriteString(catalogHeader)
	for _, list := range lists {
		fmt.Fprintf(&b, "\t{Name: %q, Zone: %q, Kind: %q, Enabled: %t", list.Name, list.Zone, list.Kind, list.Enabled)
		if list.DelistURL != nil {
			fmt.Fprintf(&b, ", DelistURL: str(%q)", *list.DelistURL)
		}
		if list.QueryZone != nil {
			fmt.Fprintf(&b, ", QueryZone: str(%q)", *list.QueryZone)
		}
		b.WriteString("},\n")
	}
	b.WriteString(catalogFooter)
	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("format seeder: %w", err)
	}
	return formatted, nil
}

const catalogHeader = `package seeders

import (
	"context"

	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

// Catalog is the public DNS fleet.
var Catalog = []models.Blocklist{
`

const catalogFooter = `}

func Blocklists(ctx context.Context) error {
	linked, err := schema.HasColumn(ctx, "blocklists", "delist_url")
	if err != nil {
		return err
	}
	for _, list := range Catalog {
		exists, err := model.Query[models.Blocklist]().
			WhereEq("zone", list.Zone).
			WhereEq("kind", list.Kind).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		// The catalog migration inserts rows before delist_url and query_zone exist.
		// That migration runs without the application clock, so the time is read here.
		if !linked {
			now := time.Now().UTC()
			if err := db.Table("blocklists").Insert(ctx, db.Values{
				"name":       list.Name,
				"zone":       list.Zone,
				"kind":       list.Kind,
				"enabled":    list.Enabled,
				"created_at": now,
				"updated_at": now,
			}); err != nil {
				return err
			}
			continue
		}
		row := list
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	return nil
}

func str(value string) *string {
	return &value
}
`
