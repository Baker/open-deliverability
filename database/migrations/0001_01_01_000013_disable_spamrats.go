package migrations

import (
	"context"

	"go.laravel.com/db"
)

func disableSpamRATS(ctx context.Context) error {
	// The public names do not answer without an API key, so a stock row times out.
	for _, zone := range []string{
		"all.spamrats.com",
		"spam.spamrats.com",
		"dyna.spamrats.com",
		"noptr.spamrats.com",
	} {
		if _, err := db.Table("blocklists").
			WhereEq("zone", zone).
			WhereEq("kind", "ipv4").
			WhereNull("query_zone").
			Update(ctx, db.Values{"enabled": false}); err != nil {
			return err
		}
	}
	return nil
}
