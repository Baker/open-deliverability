package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevUsersCreatesAnAdminAndARegularUser(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.Command("dev:users").
		AssertSuccessful().
		AssertOutputContains("admin").
		AssertOutputContains("admin@example.com").
		AssertOutputContains("password").
		AssertOutputContains("user@example.com")

	client.AssertDatabaseHas("users", db.Values{"email": "admin@example.com", "is_admin": true})
	client.AssertDatabaseHas("users", db.Values{"email": "user@example.com", "is_admin": false})
	client.AssertDatabaseCount("team_memberships", 2)
	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseCount("teams", 2)
	client.AssertDatabaseCount("seed_addresses", 8)

	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	regular, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/seed-inboxes").AssertOK()
	client.ActingAs(&regular).Get("/admin/seed-inboxes").AssertForbidden()

	client.Command("dev:users").
		AssertSuccessful().
		AssertOutputContains("already exists")
	client.AssertDatabaseCount("users", 2)
}

func TestDevUsersRefusesToRunOutsideLocal(t *testing.T) {
	client := tests.New(t)

	client.Command("dev:users").
		AssertFailed().
		AssertErrorOutputContains("only runs when APP_ENV is local")
	client.AssertDatabaseEmpty("users")
}

func TestDatabaseSeederCreatesBothLocalUsers(t *testing.T) {
	client := tests.New(t)

	client.Command("db:seed database").AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"email": "admin@example.com", "is_admin": true})
	client.AssertDatabaseHas("users", db.Values{"email": "user@example.com", "is_admin": false})
	client.AssertDatabaseCount("seed_addresses", 8)
}
