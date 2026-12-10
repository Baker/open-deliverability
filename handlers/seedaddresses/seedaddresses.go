package seedaddresses

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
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

	current, err := model.Query[models.SeedAddress]().
		WhereEq("team_id", teamID).
		WhereEq("active", true).
		FromRoute(r, "seed_address")
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if _, err := actions.RotateSeedAddress(r, &current); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Trigger address rotated.")
	return web.RedirectRoute("seed-list.show")
}
