package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevPlacementS1DemoSeedsScreenshotFixtures(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.Command("dev:users").AssertSuccessful()
	client.Command("dev:placement-s1-demo").
		AssertSuccessful().
		AssertOutputContains("mixed=").
		AssertOutputContains("provisional=")

	client.Command("dev:placement-s1-demo").AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/seed-tests").AssertOK().AssertSee("S1 demo — mixed placement")
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertSee("S1 demo — mixed placement")
}

func TestDevPlacementS1DemoRefusesOutsideLocal(t *testing.T) {
	client := tests.New(t)

	client.Command("dev:placement-s1-demo").
		AssertFailed().
		AssertErrorOutputContains("only runs when APP_ENV is local")
}
