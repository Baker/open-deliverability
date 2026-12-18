package migrations

import (
	"context"

	"go.laravel.com/db"
)

// DropSeparateSpamRATSLists removes the unused Spam, Dyna, and NoPtr rows.
// All already returns those listings. A row someone enabled or gave a query
// zone stays.
func DropSeparateSpamRATSLists(ctx context.Context) error {
	for _, zone := range []string{
		"spam.spamrats.com",
		"dyna.spamrats.com",
		"noptr.spamrats.com",
	} {
		var ids []int64
		err := db.Table("blocklists").
			WhereEq("zone", zone).
			WhereEq("kind", "ipv4").
			WhereEq("enabled", false).
			WhereNull("query_zone").
			Select("id").
			GetInto(ctx, &ids)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			continue
		}
		if _, err := db.Table("blocklist_checks").WhereIn("blocklist_id", ids).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("blocklists").WhereIn("id", ids).Delete(ctx); err != nil {
			return err
		}
	}
	return nil
}
