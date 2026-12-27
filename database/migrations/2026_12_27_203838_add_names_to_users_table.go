package migrations

import (
	"context"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func AddNamesToUsersTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("first_name").Nullable()
		table.String("last_name").Nullable()
	}); err != nil {
		return err
	}
	return BackfillUserNames(ctx)
}

func BackfillUserNames(ctx context.Context) error {
	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range users {
		first, last, ok := splitName(users[i].Name)
		if !ok {
			continue
		}
		users[i].FirstName = &first
		users[i].LastName = &last
		if err := model.Save(ctx, &users[i]); err != nil {
			return err
		}
	}
	return nil
}

func splitName(name string) (string, string, bool) {
	first, last, ok := strings.Cut(strings.TrimSpace(name), " ")
	last = strings.TrimSpace(last)
	if !ok || first == "" || last == "" {
		return "", "", false
	}
	return first, last, true
}
