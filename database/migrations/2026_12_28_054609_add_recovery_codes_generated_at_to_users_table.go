package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func addRecoveryCodesGeneratedAtToUsersTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("recovery_codes_generated_at").Nullable()
	}); err != nil {
		return err
	}
	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range users {
		credentials := users[i].TwoFactorCredentials()
		if credentials == nil {
			continue
		}
		at := credentials.EnabledAt()
		if err := model.Update(ctx, &users[i], db.Values{"recovery_codes_generated_at": at}); err != nil {
			return err
		}
	}
	return nil
}
