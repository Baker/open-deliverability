package teammembers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := actions.EnsureCurrentTeam(r, user); err != nil {
		return web.Fail(err)
	}
	membership, ok, err := user.CurrentMembership(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.RedirectRoute("team.show")
	}
	teamID, _ := user.ActiveTeamID(r)
	team, err := model.Find[models.Team](r, teamID)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := model.Query[models.TeamMembership]().
		WhereEq("team_id", teamID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.UserID)
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	byID := map[int64]models.User{}
	for _, person := range users {
		byID[person.ID] = person
	}
	members := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		person := byID[row.UserID]
		members = append(members, map[string]any{
			"id":           person.ID,
			"display_name": person.DisplayName(),
			"email":        person.Email,
			"role":         row.Role,
			"two_factor":   auth.HasTwoFactor(&person),
		})
	}

	invites, err := model.Query[models.TeamInvitation]().
		WhereEq("team_id", teamID).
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
		pending = append(pending, map[string]any{
			"id":            invite.ID,
			"email":         invite.Email,
			"role":          invite.Role,
			"expires_label": expiresLabel(date.Now(r), invite.ExpiresAt),
		})
	}

	return inertia.Render("Team/Members", inertia.Props{
		"team": map[string]any{
			"id":   team.ID,
			"name": team.Name,
			"role": membership.Role,
		},
		"members":     members,
		"invitations": pending,
		"can_manage":  models.CanManageMembersRole(membership.Role),
	})
}

type RoleForm struct {
	Role string `json:"role"`
}

func (f *RoleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleOwner, models.RoleAdmin, models.RoleMember)),
	)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageTeamMembers()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r)
	actorMembership, _, err := actor.CurrentMembership(r)
	if err != nil {
		return web.Fail(err)
	}
	_, membership, failed := memberOnTeam(r)
	if failed != nil {
		return failed
	}
	if membership.Role == models.RoleOwner && actorMembership.Role != models.RoleOwner {
		return web.Abort(403)
	}
	if form.Role == models.RoleOwner && actorMembership.Role != models.RoleOwner {
		return web.Abort(403)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if membership.Role == models.RoleOwner && form.Role != models.RoleOwner {
			owners, err := actions.OwnerCount(ctx, membership.TeamID)
			if err != nil {
				return err
			}
			if owners < 2 {
				return actions.ErrLastOwner
			}
		}
		return model.Update(ctx, &membership, db.Values{"role": form.Role})
	})
	if errors.Is(err, actions.ErrLastOwner) {
		return web.Invalid("member_role", "The last owner has to stay an owner.")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Role saved.")
	return web.RedirectRoute("team-members.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageTeamMembers()); err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r)
	actorMembership, _, err := actor.CurrentMembership(r)
	if err != nil {
		return web.Fail(err)
	}
	target, membership, failed := memberOnTeam(r)
	if failed != nil {
		return failed
	}
	if membership.Role == models.RoleOwner && actorMembership.Role != models.RoleOwner {
		return web.Abort(403)
	}
	if err := actions.LeaveTeam(r, &target, &membership); err != nil {
		if errors.Is(err, actions.ErrLastOwner) {
			return web.Invalid("member", "The last owner cannot be removed.")
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Member removed.")
	return web.RedirectRoute("team-members.index")
}

func expiresLabel(now, at time.Time) string {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, at.Location())
	days := int(end.Sub(start) / (24 * time.Hour))
	if days < 1 {
		return "Expires today"
	}
	if days == 1 {
		return "Expires in 1 day"
	}
	return fmt.Sprintf("Expires in %d days", days)
}

func memberOnTeam(r *web.Request) (models.User, models.TeamMembership, *web.Response) {
	id, err := r.PathInt("user")
	if err != nil {
		return models.User{}, models.TeamMembership{}, web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	membership, ok, err := models.FindMembership(r, teamID, id)
	if err != nil {
		return models.User{}, models.TeamMembership{}, web.Fail(err)
	}
	if !ok {
		return models.User{}, models.TeamMembership{}, web.Abort(404)
	}
	user, err := model.Find[models.User](r, id)
	if err != nil {
		return models.User{}, models.TeamMembership{}, web.Fail(err)
	}
	return user, membership, nil
}
