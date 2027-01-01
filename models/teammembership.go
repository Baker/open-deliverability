package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type TeamMembership struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func CanRotateRole(role string) bool {
	return role == RoleOwner || role == RoleAdmin
}

func CanManageMembersRole(role string) bool {
	return role == RoleOwner || role == RoleAdmin
}

func FindMembership(ctx context.Context, teamID, userID int64) (TeamMembership, bool, error) {
	membership, err := model.Query[TeamMembership]().
		WhereEq("team_id", teamID).
		WhereEq("user_id", userID).
		First(ctx)
	if db.IsNotFound(err) {
		return TeamMembership{}, false, nil
	}
	if err != nil {
		return TeamMembership{}, false, err
	}
	return membership, true, nil
}

func (user *User) CurrentMembership(ctx context.Context) (TeamMembership, bool, error) {
	if user == nil {
		return TeamMembership{}, false, nil
	}
	if teamID, ok := user.TeamID(); ok {
		membership, found, err := FindMembership(ctx, teamID, user.ID)
		if err != nil || found {
			return membership, found, err
		}
	}
	membership, err := model.Query[TeamMembership]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		First(ctx)
	if db.IsNotFound(err) {
		return TeamMembership{}, false, nil
	}
	if err != nil {
		return TeamMembership{}, false, err
	}
	return membership, true, nil
}

func (user *User) CanRotateSeedAddresses(ctx context.Context) bool {
	membership, ok, err := user.CurrentMembership(ctx)
	if err != nil || !ok {
		return false
	}
	return CanRotateRole(membership.Role)
}

func ManageTeamMembers() auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		membership, ok, err := user.CurrentMembership(ctx)
		if err != nil {
			return err
		}
		return auth.Allow(ok && CanManageMembersRole(membership.Role))
	}
}

func ManageTeam() auth.Ability[User] {
	return ManageTeamMembers()
}
