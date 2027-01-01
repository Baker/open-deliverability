package teammemberships

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	membership, ok, err := user.CurrentMembership(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(404)
	}
	if err := actions.LeaveTeam(r, user, &membership); err != nil {
		if errors.Is(err, actions.ErrLastOwner) {
			return web.Invalid("team", "The last owner cannot leave.")
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "You left the team.")
	if err := actions.EnsureCurrentTeam(r, user); err != nil {
		return web.Fail(err)
	}
	if _, ok := user.ActiveTeamID(r); !ok {
		return web.RedirectRoute("team.show")
	}
	return web.RedirectRoute("dashboard")
}
