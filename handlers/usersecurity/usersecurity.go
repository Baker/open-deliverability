package usersecurity

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/models"
)

type UpdatePassword struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if middleware.HistoryEncryptionAvailable(r) {
		inertia.EncryptHistory(r)
	}

	pending, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	var setup any
	if pending != nil {
		svg, err := pending.QRCodeSVG()
		if err != nil {
			return web.Fail(err)
		}
		setup = map[string]string{
			"qrCode": svg,
			"key":    pending.Secret(),
		}
	}

	var recoveryCodes any
	var generatedAt any
	var filename any
	var remaining any
	if credentials := user.TwoFactorCredentials(); credentials != nil {
		codes := credentials.RecoveryCodes()
		remaining = len(codes)
		if at := user.RecoveryCodesGeneratedTime(); at != nil {
			generatedAt = at.UTC().Format("2006-01-02T15:04:05Z07:00")
			filename = actions.RecoveryCodesFilename(r, user, *at)
		}
		if reveal, _ := r.Session().Value[bool]("reveal_recovery_codes"); reveal {
			recoveryCodes = codes
		}
	}

	return inertia.Render("User/Security", inertia.Props{
		"enabled":                  auth.HasTwoFactor(user),
		"setup":                    setup,
		"recoveryCodes":            recoveryCodes,
		"recoveryCodesGeneratedAt": generatedAt,
		"recoveryCodesFilename":    filename,
		"recoveryCodesRemaining":   remaining,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Password updated.")
	return web.RedirectRoute("user.security")
}
