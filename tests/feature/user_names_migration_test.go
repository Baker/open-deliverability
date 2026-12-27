package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestBackfillUserNamesSplitsStoredNames(t *testing.T) {
	client := tests.New(t)
	paired := client.Create(factories.User, func(user *models.User) {
		user.Name = "Grace Hopper"
		user.FirstName = nil
		user.LastName = nil
	})
	single := client.Create(factories.User, func(user *models.User) {
		user.Name = "Admin"
		user.FirstName = nil
		user.LastName = nil
	})

	if err := migrations.BackfillUserNames(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("users", db.Values{"id": paired.ID, "first_name": "Grace", "last_name": "Hopper"})
	stored, err := model.Query[models.User]().WhereEq("id", single.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.FirstName != nil || stored.LastName != nil {
		t.Fatal("expected a single-word name to stay unset")
	}
}
