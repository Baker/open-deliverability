package migrations

import (
	"context"

	"go.laravel.com/db"
)

func KeepOneOperator(ctx context.Context) error {
	_, err := db.Exec(ctx, "create unique index users_one_operator on users (is_admin) where is_admin = 1")
	return err
}
