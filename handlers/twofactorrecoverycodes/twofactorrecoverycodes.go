package twofactorrecoverycodes

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}
	if err := actions.RevealRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recovery codes replaced.")
	return web.RedirectRoute("user.security")
}
