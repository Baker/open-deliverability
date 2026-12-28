package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

type User struct {
	ID                       int64                                       `json:"id"`
	Name                     string                                      `json:"name"`
	FirstName                *string                                     `json:"first_name"`
	LastName                 *string                                     `json:"last_name"`
	Email                    string                                      `json:"email"`
	EmailVerifiedAt          *time.Time                                  `json:"email_verified_at"`
	Password                 string                                      `json:"-"`
	RememberToken            *string                                     `json:"-"`
	TwoFactor                *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	RecoveryCodesGeneratedAt *time.Time                                  `json:"-"`
	CurrentTeamID            *int64                                      `json:"current_team_id"`
	IsAdmin                  bool                                        `json:"is_admin" db:",default"`
	DismissedIPImportID      *int64                                      `json:"-"`
	DismissedDomainImportID  *int64                                      `json:"-"`
	CreatedAt                time.Time                                   `json:"created_at"`
	UpdatedAt                time.Time                                   `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to,foreign_key=current_team_id"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (user User) AuthIdentifier() string {
	return strconv.FormatInt(user.ID, 10)
}

func (user User) AuthPassword() string {
	return user.Password
}

func (user User) AuthRememberToken() string {
	if user.RememberToken == nil {
		return ""
	}
	return *user.RememberToken
}

func (user User) TwoFactorAccount() string {
	return user.Email
}

func (user User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if user.TwoFactor == nil {
		return nil
	}
	return &user.TwoFactor.Value
}

func (user User) RecoveryCodesGeneratedTime() *time.Time {
	if user.RecoveryCodesGeneratedAt != nil {
		return user.RecoveryCodesGeneratedAt
	}
	credentials := user.TwoFactorCredentials()
	if credentials == nil {
		return nil
	}
	at := credentials.EnabledAt()
	return &at
}

func (user User) HasVerifiedEmail() bool {
	return user.EmailVerifiedAt != nil
}

func (user User) EmailForVerification() string {
	return user.Email
}

func (user User) MailAddress() mail.Address {
	return mail.Address{Name: user.Name, Email: user.Email}
}

func (user User) DisplayName() string {
	if user.FirstName == nil || user.LastName == nil {
		return user.Email
	}
	first := strings.TrimSpace(*user.FirstName)
	last := strings.TrimSpace(*user.LastName)
	if first == "" || last == "" {
		return user.Email
	}
	return first + " - " + last
}

func (user *User) TeamID() (int64, bool) {
	if user == nil || user.CurrentTeamID == nil {
		return 0, false
	}
	return *user.CurrentTeamID, true
}

func (user *User) ActiveTeamID(ctx context.Context) (int64, bool) {
	membership, ok, err := user.CurrentMembership(ctx)
	if err != nil || !ok {
		return 0, false
	}
	return membership.TeamID, true
}

func UseTeam() auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		_, ok, err := user.CurrentMembership(ctx)
		if err != nil {
			return err
		}
		return auth.Allow(ok)
	}
}

func RotateSeedAddresses() auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return auth.Allow(user.CanRotateSeedAddresses(ctx))
	}
}

func ManageSeedInboxes() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin)
	}
}

func ManageBlocklists() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin)
	}
}

func belongsToTeam(ctx context.Context, user *User, teamID int64) error {
	id, ok := user.ActiveTeamID(ctx)
	if !ok || id != teamID {
		return auth.DenyAsNotFound()
	}
	return nil
}
