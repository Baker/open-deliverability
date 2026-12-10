package commands

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/actions"
)

// DevUsers creates the local admin and regular user.
type DevUsers struct{}

func (*DevUsers) Name() string { return "dev:users" }
func (*DevUsers) Description() string {
	return "Create the local admin and a regular user"
}

func (*DevUsers) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("dev:users only runs when APP_ENV is local")
	}

	rows := make([][]string, 0, len(actions.LocalAccounts()))
	for _, account := range actions.LocalAccounts() {
		created, err := actions.EnsureLocalUser(ctx, account)
		if err != nil {
			return err
		}
		role := "user"
		if account.Admin {
			role = "admin"
		}
		password := "already exists"
		if created {
			password = actions.LocalPassword
		}
		rows = append(rows, []string{role, account.Email, password})
	}

	c.Table([]string{"Role", "Email", "Password"}, rows)

	return nil
}
