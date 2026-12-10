package seedaddressrotations

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	teamID, ok := user.TeamID()
	if !ok || !user.CanRotateSeedAddresses() {
		return web.Abort(http.StatusForbidden)
	}

	if _, err := actions.RotateSeedAddresses(r, teamID); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Trigger addresses rotated.")
	return web.RedirectRoute("seed-list.show")
}
