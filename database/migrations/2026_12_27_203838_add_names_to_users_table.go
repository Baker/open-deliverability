package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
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
	var users []struct {
		ID   int64
		Name string
	}
	if err := db.Table("users").Select("id", "name").GetInto(ctx, &users); err != nil {
		return err
	}
	for _, user := range users {
		first, last, ok := splitName(user.Name)
		if !ok {
			continue
		}
		if _, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{
			"first_name": first,
			"last_name":  last,
		}); err != nil {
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
