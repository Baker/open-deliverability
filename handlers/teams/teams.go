package teams

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type TeamName struct {
	Name string `json:"name"`
}

func (f *TeamName) Rules() validation.Rules {
	f.Name = strings.TrimSpace(f.Name)
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := actions.EnsureCurrentTeam(r, user); err != nil {
		return web.Fail(err)
	}
	membership, ok, err := user.CurrentMembership(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return inertia.Render("Team/Show", inertia.Props{
			"team":       nil,
			"can_manage": false,
		})
	}
	teamID, _ := user.ActiveTeamID(r)
	team, err := model.Find[models.Team](r, teamID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Team/Show", inertia.Props{
		"team": map[string]any{
			"id":   team.ID,
			"name": team.Name,
			"role": membership.Role,
		},
		"can_manage": models.CanManageMembersRole(membership.Role),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TeamName]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateTeam(r, models.CurrentUser(r), form.Name); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Team created.")
	return web.RedirectRoute("dashboard")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageTeam()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TeamName]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	teamID, _ := user.ActiveTeamID(r)
	team, err := model.Find[models.Team](r, teamID)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &team, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Team name saved.")
	return web.RedirectRoute("team.show")
}
