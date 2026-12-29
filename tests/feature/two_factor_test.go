package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSecuritySettingsAskForThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/user/security").AssertRedirect("/login")
	client.Get("/confirm-password").AssertRedirect("/login")

	signedIn := client.ActingAs(&user)
	signedIn.Get("/user/security").AssertRedirect("/confirm-password")
	signedIn.Get("/confirm-password").AssertOK().AssertInertia("Auth/ConfirmPassword")
	signedIn.Post("/confirm-password", url.Values{"password": {"wrong-password"}}).AssertInvalid("password")
	signedIn.Post("/confirm-password", url.Values{"password": {"password"}}).AssertRedirect("/user/security")
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security").
		AssertProp("enabled", false).
		AssertProp("recoveryCodes", nil)
	signedIn.Get("/settings/two-factor").AssertRedirect("/user/security")
}

func TestUsersCanEnableAndDisableTwoFactor(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user).PasswordConfirmed()

	setup := signedIn.Post("/user/security/two-factor", nil)
	setup.AssertRedirect("/user/security")
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security")

	signedIn.WithoutRedirects().From("/user/security").
		Post("/user/security/two-factor/confirm", url.Values{"code": {setup.TwoFactorCode()}}).
		AssertRedirect("/user/security").
		AssertValid()

	client.Refresh(&user)
	if !auth.HasTwoFactor(&user) {
		t.Fatal("expected two-factor authentication to be enabled")
	}
	if user.TwoFactorCredentials() == nil || len(user.TwoFactorCredentials().RecoveryCodes()) != 8 {
		t.Fatal("expected eight recovery codes")
	}
	if user.RecoveryCodesGeneratedAt == nil {
		t.Fatal("expected recovery codes generated at to be stored")
	}
	website := strings.ToLower(strings.Join(strings.Fields(config.From(client.Context()).App.Name), "-"))
	filename := website + "-" + user.Email + "-" + date.Now(client.Context()).UTC().Format(time.DateOnly) + ".txt"
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security").
		AssertPropCount("recoveryCodes", 8).
		AssertProp("recoveryCodesRemaining", 8).
		AssertProp("recoveryCodesFilename", filename)
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security").
		AssertProp("recoveryCodes", nil).
		AssertProp("recoveryCodesRemaining", 8).
		AssertProp("recoveryCodesFilename", filename)

	signedIn.WithoutRedirects().
		Post("/user/security/two-factor/recovery-codes", nil).
		AssertRedirect("/user/security")
	client.Refresh(&user)
	if len(user.TwoFactorCredentials().RecoveryCodes()) != 8 {
		t.Fatal("expected a fresh set of recovery codes")
	}
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security").AssertPropCount("recoveryCodes", 8)
	signedIn.Get("/user/security").AssertOK().AssertInertia("User/Security").AssertProp("recoveryCodes", nil)

	signedIn.Delete("/user/security/two-factor").AssertRedirect("/user/security")
	client.Refresh(&user)
	if auth.HasTwoFactor(&user) {
		t.Fatal("expected two-factor authentication to be off")
	}
	if user.RecoveryCodesGeneratedAt != nil {
		t.Fatal("expected recovery codes generated at to be cleared")
	}
}

func TestALoginRequiresBothFactors(t *testing.T) {
	client := tests.New(t)
	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	team := client.Create(factories.Team)
	user := client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.TwoFactor = new(crypt.NewEncrypted(credentials))
	})
	attach(client, user, team)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/two-factor-challenge").AssertGuest()

	client.Get("/two-factor-challenge").AssertOK().AssertInertia("Auth/TwoFactorChallenge")
	client.Post("/two-factor-challenge", url.Values{"code": {"000000"}}).AssertInvalid("code")
	client.Post("/two-factor-challenge", url.Values{
		"code": {credentials.CurrentCode(client.Context())},
	}).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK()
}

func TestARecoveryCodeFinishesTheLogin(t *testing.T) {
	client := tests.New(t)
	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	codes := credentials.RecoveryCodes()
	if len(codes) == 0 {
		t.Fatal("expected recovery codes")
	}
	team := client.Create(factories.Team)
	user := client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.TwoFactor = new(crypt.NewEncrypted(credentials))
	})
	attach(client, user, team)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/two-factor-challenge").AssertGuest()
	client.Post("/two-factor-challenge", url.Values{"code": {codes[0]}}).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK()
}

func TestGuestsCannotChangeTwoFactorSettings(t *testing.T) {
	client := tests.New(t)
	client.Post("/user/security/two-factor", nil).AssertRedirect("/login")
	client.Post("/user/security/two-factor/confirm", url.Values{"code": {"123456"}}).AssertRedirect("/login")
	client.Post("/user/security/two-factor/recovery-codes", nil).AssertRedirect("/login")
	client.Delete("/user/security/two-factor").AssertRedirect("/login")
	client.Post("/confirm-password", url.Values{"password": {"password"}}).AssertRedirect("/login")
	client.Post("/two-factor-challenge", url.Values{"code": {"123456"}}).AssertRedirect("/login")
}
