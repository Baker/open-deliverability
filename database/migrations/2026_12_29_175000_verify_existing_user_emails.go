package migrations

import (
	"context"

	"go.laravel.com/db"
)

func verifyExistingUserEmails(ctx context.Context) error {
	_, err := db.Table("users").WhereNull("email_verified_at").Update(ctx, db.Values{
		"email_verified_at": db.Raw("created_at"),
	})
	return err
}
