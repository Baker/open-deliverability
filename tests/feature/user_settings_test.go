package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanUpdateTheirEmailAndConfirmIt(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user)

	client.Get("/user/settings").AssertRedirect("/login")
	signedIn.Get("/user/settings").AssertOK().AssertInertia("User/Settings").AssertProp("email", user.Email).AssertProp("first_name", user.FirstName).AssertProp("last_name", user.LastName)

	signedIn.From("/user/settings").Post("/user/email", url.Values{
		"email":            {"not-an-email"},
		"current_password": {"password"},
	}).AssertInvalid("email")

	signedIn.From("/user/settings").Post("/user/email", url.Values{
		"email":            {"next@example.com"},
		"current_password": {"wrong-password"},
	}).AssertInvalid("current_password")

	signedIn.Post("/user/email", url.Values{
		"email":            {"next@example.com"},
		"current_password": {"password"},
	}).AssertRedirect("/user/settings")

	client.Refresh(&user)
	if user.Email != "next@example.com" {
		t.Fatalf("email = %q", user.Email)
	}
	if user.HasVerifiedEmail() {
		t.Fatal("expected the new email to be unverified")
	}

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	if !sent[0].HasTo("next@example.com") {
		t.Fatal("expected the confirmation to go to the new address")
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Get(link.RequestURI()).AssertRedirect("/user/settings")
	client.Refresh(&user)
	if !user.HasVerifiedEmail() {
		t.Fatal("expected the new email to be confirmed")
	}
	client.ActingAs(&user).Get("/dashboard").AssertOK()
}

func TestUsersCanUpdateTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user)

	signedIn.Get("/user/security").AssertRedirect("/confirm-password")
	signedIn = signedIn.PasswordConfirmed()
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security")

	signedIn.From("/user/security").Post("/user/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("current_password")

	signedIn.From("/user/security").Post("/user/password", url.Values{
		"current_password":      {"password"},
		"password":              {"short"},
		"password_confirmation": {"short"},
	}).AssertInvalid("password")

	signedIn.Post("/user/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/user/security")

	client.Refresh(&user)
	if !hash.Check("new-password", user.Password) {
		t.Fatal("expected the new password to be stored")
	}
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security")
}

func TestUsersCanUpdateTheirName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user)

	signedIn.From("/user/settings").Post("/user/profile", url.Values{
		"first_name": {"  "},
		"last_name":  {"Lovelace"},
	}).AssertInvalid("first_name")

	signedIn.From("/user/settings").Post("/user/profile", url.Values{
		"first_name": {"Ada"},
		"last_name":  {"  "},
	}).AssertInvalid("last_name")

	signedIn.Post("/user/profile", url.Values{
		"first_name": {"Ada"},
		"last_name":  {"Lovelace"},
	}).AssertRedirect("/user/settings")

	client.Refresh(&user)
	if user.FirstName == nil || *user.FirstName != "Ada" || user.LastName == nil || *user.LastName != "Lovelace" {
		t.Fatal("expected the saved name")
	}
	if user.Name != "Ada Lovelace" || user.DisplayName() != "Ada - Lovelace" {
		t.Fatal("expected the display name")
	}
}

func TestGuestsCannotChangeAccountSettings(t *testing.T) {
	client := tests.New(t)
	client.Post("/user/profile", nil).AssertRedirect("/login")
	client.Post("/user/email", nil).AssertRedirect("/login")
	client.Post("/user/password", nil).AssertRedirect("/login")
	client.Get("/user/security").AssertRedirect("/login")
	client.Get("/email/verify").AssertRedirect("/login")
	client.Post("/email/verification-notification", nil).AssertRedirect("/login")
}
