package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
)

const InvitationDays = 7

var ErrLastOwner = errors.New("the last owner cannot leave")

func AddMembership(ctx context.Context, teamID, userID int64, role string) error {
	membership := models.TeamMembership{TeamID: teamID, UserID: userID, Role: role}
	return model.Create(ctx, &membership)
}

func CreateTeam(ctx context.Context, user *models.User, name string) (models.Team, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Team, error) {
		team := models.Team{Name: strings.TrimSpace(name)}
		if err := model.Create(ctx, &team); err != nil {
			return models.Team{}, err
		}
		if err := AddMembership(ctx, team.ID, user.ID, models.RoleOwner); err != nil {
			return models.Team{}, err
		}
		if err := model.Update(ctx, user, db.Values{"current_team_id": team.ID}); err != nil {
			return models.Team{}, err
		}
		if _, err := EnsureSeedAddresses(ctx, team.ID); err != nil {
			return models.Team{}, err
		}
		return team, nil
	})
}

func EnsureCurrentTeam(ctx context.Context, user *models.User) error {
	if user == nil {
		return nil
	}
	if teamID, ok := user.TeamID(); ok {
		_, member, err := models.FindMembership(ctx, teamID, user.ID)
		if err != nil || member {
			return err
		}
	}
	next, err := model.Query[models.TeamMembership]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		First(ctx)
	if db.IsNotFound(err) {
		if user.CurrentTeamID == nil {
			return nil
		}
		return model.Update(ctx, user, db.Values{"current_team_id": nil})
	}
	if err != nil {
		return err
	}
	return model.Update(ctx, user, db.Values{"current_team_id": next.TeamID})
}

func SwitchTeam(ctx context.Context, user *models.User, teamID int64) error {
	_, ok, err := models.FindMembership(ctx, teamID, user.ID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("not a member of that team")
	}
	return model.Update(ctx, user, db.Values{"current_team_id": teamID})
}

func InviteToTeam(ctx context.Context, team models.Team, inviter *models.User, email, role string) (models.TeamInvitation, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	rawToken, err := invitationToken()
	if err != nil {
		return models.TeamInvitation{}, err
	}
	token := HashToken(rawToken)
	expires := date.Now(ctx).AddDate(0, 0, InvitationDays)

	existing, err := model.Query[models.TeamInvitation]().
		WhereEq("team_id", team.ID).
		WhereEq("email", email).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return models.TeamInvitation{}, err
	}
	if err == nil {
		if err := model.Update(ctx, &existing, db.Values{
			"role":       role,
			"token":      token,
			"invited_by": inviter.ID,
			"expires_at": expires,
		}); err != nil {
			return models.TeamInvitation{}, err
		}
		existing.Token = token
		existing.Role = role
		existing.ExpiresAt = expires
		if err := sendInvitation(ctx, team, existing, rawToken); err != nil {
			return models.TeamInvitation{}, err
		}
		return existing, nil
	}

	invitation := models.TeamInvitation{
		TeamID:    team.ID,
		Email:     email,
		Role:      role,
		Token:     token,
		InvitedBy: inviter.ID,
		ExpiresAt: expires,
	}
	if err := model.Create(ctx, &invitation); err != nil {
		return models.TeamInvitation{}, err
	}
	if err := sendInvitation(ctx, team, invitation, rawToken); err != nil {
		return models.TeamInvitation{}, err
	}
	return invitation, nil
}

func FindTeamInvitationByToken(ctx context.Context, rawToken string) (models.TeamInvitation, error) {
	return model.Query[models.TeamInvitation]().WhereEq("token", HashToken(rawToken)).First(ctx)
}

func AcceptInvitation(ctx context.Context, user *models.User, invitation *models.TeamInvitation) error {
	_, err := db.TransactionValue(ctx, func(ctx context.Context) (struct{}, error) {
		_, member, err := models.FindMembership(ctx, invitation.TeamID, user.ID)
		if err != nil {
			return struct{}{}, err
		}
		if !member {
			if err := AddMembership(ctx, invitation.TeamID, user.ID, invitation.Role); err != nil {
				return struct{}{}, err
			}
		}
		if err := model.Update(ctx, user, db.Values{"current_team_id": invitation.TeamID}); err != nil {
			return struct{}{}, err
		}
		if err := model.Delete(ctx, invitation); err != nil {
			return struct{}{}, err
		}
		return struct{}{}, nil
	})
	return err
}

func OwnerCount(ctx context.Context, teamID int64) (int, error) {
	return model.Query[models.TeamMembership]().
		WhereEq("team_id", teamID).
		WhereEq("role", models.RoleOwner).
		Count(ctx)
}

func LeaveTeam(ctx context.Context, user *models.User, membership *models.TeamMembership) error {
	_, err := db.TransactionValue(ctx, func(ctx context.Context) (struct{}, error) {
		if membership.Role == models.RoleOwner {
			owners, err := OwnerCount(ctx, membership.TeamID)
			if err != nil {
				return struct{}{}, err
			}
			if owners < 2 {
				return struct{}{}, ErrLastOwner
			}
		}
		if err := model.Delete(ctx, membership); err != nil {
			return struct{}{}, err
		}
		if user.CurrentTeamID != nil && *user.CurrentTeamID == membership.TeamID {
			next, err := model.Query[models.TeamMembership]().
				WhereEq("user_id", user.ID).
				OrderBy("id").
				First(ctx)
			if err != nil && !db.IsNotFound(err) {
				return struct{}{}, err
			}
			var teamID any
			if err == nil {
				teamID = next.TeamID
			}
			if err := model.Update(ctx, user, db.Values{"current_team_id": teamID}); err != nil {
				return struct{}{}, err
			}
		}
		return struct{}{}, nil
	})
	return err
}

func sendInvitation(ctx context.Context, team models.Team, invitation models.TeamInvitation, rawToken string) error {
	link, err := urls.Route(ctx, "team-invitations.show", rawToken)
	if err != nil {
		return err
	}
	return mail.To(mail.Addr(invitation.Email)).Send(ctx, mails.TeamInvitation{
		TeamName: team.Name,
		Role:     invitation.Role,
		URL:      link,
	})
}

func invitationToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
