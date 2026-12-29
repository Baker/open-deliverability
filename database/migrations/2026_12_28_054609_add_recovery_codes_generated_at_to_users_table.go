package migrations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addRecoveryCodesGeneratedAtToUsersTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("recovery_codes_generated_at").Nullable()
	}); err != nil {
		return err
	}
	return BackfillRecoveryCodesGeneratedAt(ctx)
}

func BackfillRecoveryCodesGeneratedAt(ctx context.Context) error {
	var users []struct {
		ID        int64
		TwoFactor *crypt.Encrypted[auth.TwoFactorCredentials]
	}
	if err := db.Table("users").Select("id", "two_factor").GetInto(ctx, &users); err != nil {
		return err
	}
	for _, user := range users {
		if user.TwoFactor == nil {
			continue
		}
		at := user.TwoFactor.Value.EnabledAt()
		if _, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{
			"recovery_codes_generated_at": at,
		}); err != nil {
			return err
		}
	}
	return nil
}
