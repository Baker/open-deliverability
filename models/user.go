package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

type User struct {
	ID                      int64      `json:"id"`
	Name                    string     `json:"name"`
	Email                   string     `json:"email"`
	EmailVerifiedAt         *time.Time `json:"email_verified_at"`
	Password                string     `json:"-"`
	RememberToken           *string    `json:"-"`
	CurrentTeamID           *int64     `json:"current_team_id"`
	Role                    string     `json:"role" db:",default"`
	IsAdmin                 bool       `json:"is_admin" db:",default"`
	DismissedIPImportID     *int64     `json:"-"`
	DismissedDomainImportID *int64     `json:"-"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`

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

func (user *User) TeamID() (int64, bool) {
	if user == nil || user.CurrentTeamID == nil {
		return 0, false
	}
	return *user.CurrentTeamID, true
}

func (user User) MailAddress() mail.Address {
	return mail.Address{Name: user.Name, Email: user.Email}
}

// CanRotateSeedAddresses reports whether this user is an admin of their brand
// or a role above that. Members can read the seed list. They cannot replace an address.
func (user *User) CanRotateSeedAddresses() bool {
	if user == nil {
		return false
	}
	return user.Role == RoleOwner || user.Role == RoleAdmin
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
