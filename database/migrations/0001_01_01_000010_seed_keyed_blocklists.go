package migrations

import (
	"context"

	"app/database/seeders"
)

func seedKeyedBlocklists(ctx context.Context) error {
	return seeders.Blocklists(ctx)
}
