package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword")
	client.Post("/forgot-password", url.Values{"email": {"not-an-email"}}).AssertInvalid("email")

	client.From("/forgot-password").Post("/forgot-password", url.Values{
		"email": {user.Email},
	}).AssertRedirect("/forgot-password")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	if !sent[0].HasTo(user.Email) {
		t.Fatal("expected the reset email to go to the account")
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword").AssertProp("email", user.Email)

	client.From(link.RequestURI()).Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"short"},
		"password_confirmation": {"short"},
	}).AssertInvalid("password")

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")

	client.Refresh(&user)
	if !hash.Check("new-password", user.Password) {
		t.Fatal("expected the new password to be stored")
	}

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"new-password"},
	}).AssertRedirect("/dashboard")
}

func TestPasswordResetDoesNotRevealMissingAccounts(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.From("/forgot-password").Post("/forgot-password", url.Values{
		"email": {"missing@example.com"},
	}).AssertRedirect("/forgot-password")

	if queued := emails.Queued[auth.ResetPasswordEmail](); len(queued) != 0 {
		t.Fatalf("queued %d reset emails, want none", len(queued))
	}
}

func TestExpiredResetLinksReturnToForgotPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/reset-password/not-a-token?email=" + url.QueryEscape(user.Email)).AssertRedirect("/forgot-password")
}

func TestSignedInUsersCannotOpenPasswordReset(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/forgot-password").AssertRedirect("/dashboard")
	client.ActingAs(&user).Get("/reset-password/token?email=" + url.QueryEscape(user.Email)).AssertRedirect("/dashboard")
}
