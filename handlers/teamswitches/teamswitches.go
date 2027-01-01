package teamswitches

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	_, ok, err := models.FindMembership(r, team.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(404)
	}
	if err := actions.SwitchTeam(r, user, team.ID); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Switched teams.")
	return web.RedirectRoute("dashboard")
}
