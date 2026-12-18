package migrations

import (
	"context"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

// Query zones saved before the column was encrypted are plain DNS names.
// crypt.Encrypted cannot read those, so this seals each one with the app key.
func EncryptBlocklistQueryZones(ctx context.Context) error {
	var rows []plainQueryZone
	err := db.Table("blocklists").
		WhereNotNull("query_zone").
		Select("id", "query_zone").
		GetInto(ctx, &rows)
	if err != nil {
		return err
	}
	for _, row := range rows {
		zone := strings.TrimSpace(row.QueryZone)
		if zone == "" {
			if _, err := db.Table("blocklists").WhereEq("id", row.ID).Update(ctx, db.Values{"query_zone": nil}); err != nil {
				return err
			}
			continue
		}
		if _, err := crypt.DecryptString(ctx, zone); err == nil {
			continue
		}
		sealed, err := crypt.EncryptString(ctx, zone)
		if err != nil {
			return err
		}
		if _, err := db.Table("blocklists").WhereEq("id", row.ID).Update(ctx, db.Values{"query_zone": sealed}); err != nil {
			return err
		}
	}
	return nil
}

type plainQueryZone struct {
	ID        int64
	QueryZone string
}
