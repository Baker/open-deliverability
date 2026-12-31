package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevLinkHostsS3DemoSeedsScreenshotFixtures(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Command("dev:users").AssertSuccessful()
	client.Command("dev:link-hosts-s3-demo").
		AssertSuccessful().
		AssertOutputContains("html_only=").
		AssertOutputContains("no_links=")
	client.Command("dev:link-hosts-s3-demo").AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests").AssertOK().AssertSee("S3 demo — HTML-only link")
}

func TestDevLinkHostsS3DemoRefusesOutsideLocal(t *testing.T) {
	client := tests.New(t)
	client.Command("dev:link-hosts-s3-demo").
		AssertFailed().
		AssertErrorOutputContains("only runs when APP_ENV is local")
}
