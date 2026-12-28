package seedaddressrotations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.RotateSeedAddresses()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)

	if _, err := actions.RotateSeedAddresses(r, teamID); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Trigger addresses rotated.")
	return web.RedirectRoute("seed-list.show")
}
