package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSignupSendsAVerificationLinkAndGatesTheApp(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"first_name":            {"Ada"},
		"last_name":             {"Lovelace"},
		"company_name":          {"Analytical Engines"},
		"email":                 {"ada@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/email/verify")

	client.Get("/email/verify").AssertOK().AssertInertia("Auth/VerifyEmail").AssertProp("email", "ada@example.com")
	client.Get("/dashboard").AssertRedirect("/email/verify")
	client.Get("/user/settings").AssertOK()

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	if !sent[0].HasTo("ada@example.com") {
		t.Fatal("expected the confirmation to go to the new address")
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI()).AssertRedirect("/dashboard")

	user, err := model.Query[models.User]().WhereEq("email", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !user.HasVerifiedEmail() {
		t.Fatal("expected the new email to be confirmed")
	}
	client.Get("/dashboard").AssertOK()
}

func TestUnverifiedUsersCanResendAConfirmationLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	signedIn := client.ActingAs(&user)

	signedIn.Get("/dashboard").AssertRedirect("/email/verify")
	signedIn.Post("/email/verification-notification", nil).AssertRedirect("/email/verify")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
}
