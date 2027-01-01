package teaminvitationaccepts

import (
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
		"token":     invitation.Token,
		"team_name": team.Name,
		"role":      invitation.Role,
		"email":     invitation.Email,
		"matches":   strings.EqualFold(user.Email, invitation.Email),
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

func findOpen(r *web.Request) (models.TeamInvitation, models.Team, *web.Response) {
	token := r.PathValue("token")
	invitation, err := model.Query[models.TeamInvitation]().WhereEq("token", token).First(r)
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
