package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevAuthAlignmentS2DemoSeedsScreenshotFixtures(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.Command("dev:users").AssertSuccessful()
	client.Command("dev:auth-alignment-s2-demo").
		AssertSuccessful().
		AssertOutputContains("aligned=").
		AssertOutputContains("not_aligned=")

	client.Command("dev:auth-alignment-s2-demo").AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/seed-tests").AssertOK().AssertSee("S2 demo — aligned")
}

func TestDevAuthAlignmentS2DemoRefusesOutsideLocal(t *testing.T) {
	client := tests.New(t)

	client.Command("dev:auth-alignment-s2-demo").
		AssertFailed().
		AssertErrorOutputContains("only runs when APP_ENV is local")
}
