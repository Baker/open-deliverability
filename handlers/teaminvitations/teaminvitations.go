package teaminvitations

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

type Invite struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *Invite) Rules() validation.Rules {
	f.Email = strings.ToLower(strings.TrimSpace(f.Email))
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleMember)),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageTeamMembers()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Invite]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if strings.EqualFold(form.Email, user.Email) {
		return web.Invalid("email", "You already belong to this team.")
	}
	teamID, _ := user.ActiveTeamID(r)
	existing, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err == nil {
		_, member, findErr := models.FindMembership(r, teamID, existing.ID)
		if findErr != nil {
			return web.Fail(findErr)
		}
		if member {
			return web.Invalid("email", "That person is already on this team.")
		}
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	team, err := model.Find[models.Team](r, teamID)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.InviteToTeam(r, team, user, form.Email, form.Role); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Invitation sent.")
	return web.RedirectRoute("team-members.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageTeamMembers()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("team_invitation")
	if err != nil {
		return web.Fail(err)
	}
	invitation, err := model.Find[models.TeamInvitation](r, id)
	if err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	if invitation.TeamID != teamID {
		return web.Abort(404)
	}
	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Invitation cancelled.")
	return web.RedirectRoute("team-members.index")
}
