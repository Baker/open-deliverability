package migrations

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func createTeamMembershipsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "team_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role").Default(models.RoleMember)
		table.Timestamps()
		table.Unique("team_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "team_invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("email")
		table.String("role").Default(models.RoleMember)
		table.String("token").Unique()
		table.ForeignID("invited_by").References("users").CascadeOnDelete()
		table.Timestamp("expires_at")
		table.Timestamps()
		table.Unique("team_id", "email")
	}); err != nil {
		return err
	}

	return BackfillTeamMemberships(ctx)
}

func BackfillTeamMemberships(ctx context.Context) error {
	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}
	for _, user := range users {
		if user.CurrentTeamID == nil {
			continue
		}
		exists, err := model.Query[models.TeamMembership]().
			WhereEq("team_id", *user.CurrentTeamID).
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		membership := models.TeamMembership{
			TeamID: *user.CurrentTeamID,
			UserID: user.ID,
			Role:   models.RoleOwner,
		}
		if err := model.Create(ctx, &membership); err != nil {
			return err
		}
	}
	return nil
}
