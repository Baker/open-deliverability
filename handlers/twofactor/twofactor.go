package twofactor

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("user.security")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.ForgetRecoveryCodesGeneratedAt(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Two-factor authentication is off.")
	return web.RedirectRoute("user.security")
}
