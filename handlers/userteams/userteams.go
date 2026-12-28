package userteams

import (
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	memberships, err := model.Query[models.TeamMembership]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(memberships))
	roles := map[int64]string{}
	for _, membership := range memberships {
		ids = append(ids, membership.TeamID)
		roles[membership.TeamID] = membership.Role
	}

	teams := make([]map[string]any, 0, len(ids))
	if len(ids) > 0 {
		rows, err := model.Query[models.Team]().WhereIn("id", ids).OrderBy("name").OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		currentID, _ := user.ActiveTeamID(r)
		for _, row := range rows {
			teams = append(teams, map[string]any{
				"id":      row.ID,
				"name":    row.Name,
				"role":    roles[row.ID],
				"current": row.ID == currentID,
			})
		}
	}

	invites, err := model.Query[models.TeamInvitation]().
		WhereEq("email", strings.ToLower(user.Email)).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	pending := make([]map[string]any, 0, len(invites))
	for _, invite := range invites {
		if date.IsPast(r, invite.ExpiresAt) {
			continue
		}
		team, err := model.Find[models.Team](r, invite.TeamID)
		if err != nil {
			return web.Fail(err)
		}
		pending = append(pending, map[string]any{
			"token":     invite.Token,
			"team_name": team.Name,
			"role":      invite.Role,
		})
	}

	return inertia.Render("User/Teams", inertia.Props{
		"teams":       teams,
		"invitations": pending,
	})
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	teamID, err := r.PathInt("team")
	if err != nil {
		return web.Fail(err)
	}
	membership, ok, err := models.FindMembership(r, teamID, user.ID)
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
	return web.RedirectRoute("user.teams")
}
