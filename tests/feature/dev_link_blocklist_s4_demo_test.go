package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevLinkBlocklistS4DemoSeedsFixtures(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Command("dev:users").AssertSuccessful()
	client.Command("dev:link-blocklist-s4-demo").
		AssertSuccessful().
		AssertOutputContains("listed=").
		AssertOutputContains("pending=")
	client.Command("dev:link-blocklist-s4-demo").AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests").AssertOK().AssertSee("S4 demo — link listed")
}
