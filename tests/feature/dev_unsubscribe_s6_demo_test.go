package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevUnsubscribeS6DemoSeedsScreenshotFixtures(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.Command("dev:users").AssertSuccessful()
	client.Command("dev:unsubscribe-s6-demo").
		AssertSuccessful().
		AssertOutputContains("pass=").
		AssertOutputContains("not_recorded=")
	client.Command("dev:unsubscribe-s6-demo").AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests").AssertOK().AssertSee("S6 demo — one-click pass")
}

func TestDevUnsubscribeS6DemoRefusesOutsideLocal(t *testing.T) {
	client := tests.New(t)

	client.Command("dev:unsubscribe-s6-demo").
		AssertFailed().
		AssertErrorOutputContains("only runs when APP_ENV is local")
}
