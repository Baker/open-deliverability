package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func blocklists(ctx context.Context) error {
	catalog := []models.Blocklist{
		{Name: "Spamhaus ZEN", Zone: "zen.spamhaus.org", Kind: "ip", Enabled: true},
		{Name: "SpamCop", Zone: "bl.spamcop.net", Kind: "ip", Enabled: true},
		{Name: "Barracuda", Zone: "b.barracudacentral.org", Kind: "ip", Enabled: true},
		{Name: "PSBL", Zone: "psbl.surriel.com", Kind: "ip", Enabled: true},
		{Name: "Spamhaus DBL", Zone: "dbl.spamhaus.org", Kind: "domain", Enabled: true},
		{Name: "SURBL", Zone: "multi.surbl.org", Kind: "domain", Enabled: true},
		{Name: "URIBL", Zone: "multi.uribl.com", Kind: "domain", Enabled: true},
	}

	for _, list := range catalog {
		exists, err := model.Query[models.Blocklist]().WhereEq("zone", list.Zone).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := model.Create(ctx, &list); err != nil {
			return err
		}
	}
	return nil
}
