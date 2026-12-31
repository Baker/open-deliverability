package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevSendingIPS5DemoRejectsNonLocalEnv(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))
	client.Command("dev:sending-ip-s5-demo").
		AssertFailed().
		AssertErrorOutputContains("only runs when APP_ENV is local")
}

func TestDevSendingIPS5DemoRequiresDevUsers(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Command("dev:sending-ip-s5-demo").
		AssertFailed().
		AssertErrorOutputContains("user@example.com not found")
}

func TestDevSendingIPS5DemoRejectsMissingTeam(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Command("dev:users").AssertSuccessful()
	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user.CurrentTeamID = nil
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.Command("dev:sending-ip-s5-demo").
		AssertFailed().
		AssertErrorOutputContains("has no current team")
}

func TestDevSendingIPS5DemoSeedsFixtures(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Command("dev:users").AssertSuccessful()
	client.Command("dev:sending-ip-s5-demo").
		AssertSuccessful().
		AssertOutputContains("confirmed=").
		AssertOutputContains("truncated=")
	client.Command("dev:sending-ip-s5-demo").AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests").AssertOK().AssertSee("S5 demo — reverse DNS confirmed")
}
