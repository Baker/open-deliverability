package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/actions"
)

var All = []laravel.Seeder{
	{Name: "blocklists", Run: blocklists},
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	if err := blocklists(ctx); err != nil {
		return err
	}

	return actions.EnsureLocalUsers(ctx)
}
