package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addBlocklistLinks(ctx context.Context) error {
	if err := schema.Alter(ctx, "blocklists", func(table *schema.Blueprint) {
		table.Text("delist_url").Nullable()
		table.String("query_zone").Nullable()
	}); err != nil {
		return err
	}

	for zone, url := range knownDelistURLs {
		if _, err := db.Table("blocklists").WhereEq("zone", zone).WhereNull("delist_url").Update(ctx, db.Values{"delist_url": url}); err != nil {
			return err
		}
	}
	return nil
}

// knownDelistURLs are the removal pages that used to be hardcoded on the monitor.
// A URL may contain {target}, which the page replaces with the monitored address.
var knownDelistURLs = map[string]string{
	"zen.spamhaus.org":       "https://check.spamhaus.org/listed/?searchterm={target}",
	"dbl.spamhaus.org":       "https://check.spamhaus.org/listed/?searchterm={target}",
	"bl.spamcop.net":         "https://www.spamcop.net/w3m?action=checkblock&ip={target}",
	"b.barracudacentral.org": "https://www.barracudacentral.org/rbl/removal-request",
	"psbl.surriel.com":       "https://psbl.org/remove?ip={target}",
	"bl.0spam.org":           "https://0spam.org/",
	"multi.surbl.org":        "https://www.surbl.org/surbl-analysis",
	"black.uribl.com":        "https://admin.uribl.com/?section=lookup",
	"multi.uribl.com":        "https://admin.uribl.com/?section=lookup",
}
