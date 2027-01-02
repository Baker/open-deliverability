package teaminvitationaccepts

import (
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	invitation, team, failed := findOpen(r)
	if failed != nil {
		return failed
	}
	user := models.CurrentUser(r)
	return inertia.Render("Team/Accept", inertia.Props{
		"accept_action": "/team-invitations/" + r.PathValue("token"),
		"team_name":     team.Name,
		"role":          invitation.Role,
		"email":         invitation.Email,
		"matches":       strings.EqualFold(user.Email, invitation.Email),
	})
}

func Store(r *web.Request) *web.Response {
	invitation, _, failed := findOpen(r)
	if failed != nil {
		return failed
	}
	user := models.CurrentUser(r)
	if !strings.EqualFold(user.Email, invitation.Email) {
		return web.Invalid("email", "Sign in with the invited email address.")
	}
	if err := actions.AcceptInvitation(r, user, &invitation); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "You joined the team.")
	return web.RedirectRoute("dashboard")
}

func ShowForUser(r *web.Request) *web.Response {
	invitation, team, failed := findOpenForUser(r)
	if failed != nil {
		return failed
	}
	user := models.CurrentUser(r)
	id, _ := r.PathInt("team_invitation")
	return inertia.Render("Team/Accept", inertia.Props{
		"accept_action": "/user/invitations/" + strconv.FormatInt(id, 10),
		"team_name":     team.Name,
		"role":          invitation.Role,
		"email":         invitation.Email,
		"matches":       strings.EqualFold(user.Email, invitation.Email),
	})
}

func StoreForUser(r *web.Request) *web.Response {
	invitation, _, failed := findOpenForUser(r)
	if failed != nil {
		return failed
	}
	user := models.CurrentUser(r)
	if !strings.EqualFold(user.Email, invitation.Email) {
		return web.Invalid("email", "Sign in with the invited email address.")
	}
	if err := actions.AcceptInvitation(r, user, &invitation); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "You joined the team.")
	return web.RedirectRoute("dashboard")
}

func findOpenForUser(r *web.Request) (models.TeamInvitation, models.Team, *web.Response) {
	id, err := r.PathInt("team_invitation")
	if err != nil {
		return models.TeamInvitation{}, models.Team{}, web.Fail(err)
	}
	invitation, err := model.Find[models.TeamInvitation](r, id)
	if err != nil {
		return models.TeamInvitation{}, models.Team{}, web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user == nil || !strings.EqualFold(user.Email, invitation.Email) {
		return models.TeamInvitation{}, models.Team{}, web.Abort(404)
	}
	if date.IsPast(r, invitation.ExpiresAt) {
		return models.TeamInvitation{}, models.Team{}, web.Abort(404)
	}
	team, err := model.Find[models.Team](r, invitation.TeamID)
	if err != nil {
		return models.TeamInvitation{}, models.Team{}, web.Fail(err)
	}
	return invitation, team, nil
}

func findOpen(r *web.Request) (models.TeamInvitation, models.Team, *web.Response) {
	token := r.PathValue("token")
	invitation, err := actions.FindTeamInvitationByToken(r, token)
	if err != nil {
		return models.TeamInvitation{}, models.Team{}, web.Fail(err)
	}
	if date.IsPast(r, invitation.ExpiresAt) {
		return models.TeamInvitation{}, models.Team{}, web.Abort(404)
	}
	team, err := model.Find[models.Team](r, invitation.TeamID)
	if err != nil {
		return models.TeamInvitation{}, models.Team{}, web.Fail(err)
	}
	return invitation, team, nil
}
