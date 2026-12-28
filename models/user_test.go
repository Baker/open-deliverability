package models

import (
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
)

func TestRememberTokenAndSeedRotation(t *testing.T) {
	token := "remember-me"
	if (User{RememberToken: &token}).AuthRememberToken() != token {
		t.Fatal("token")
	}
	if (User{}).AuthRememberToken() != "" {
		t.Fatal("missing token")
	}
	if CanRotateRole(RoleMember) {
		t.Fatal("member")
	}
	if !CanRotateRole(RoleAdmin) || !CanRotateRole(RoleOwner) {
		t.Fatal("admin or owner")
	}
	if CanManageMembersRole(RoleMember) {
		t.Fatal("member cannot manage")
	}
	if !CanManageMembersRole(RoleAdmin) || !CanManageMembersRole(RoleOwner) {
		t.Fatal("admin or owner can manage")
	}
	if (User{Email: "ada@example.com"}).TwoFactorAccount() != "ada@example.com" {
		t.Fatal("account")
	}
	if (User{}).TwoFactorCredentials() != nil {
		t.Fatal("missing credentials")
	}
	credentials := auth.TwoFactorCredentials{}
	user := User{TwoFactor: new(crypt.NewEncrypted(credentials))}
	if user.TwoFactorCredentials() == nil {
		t.Fatal("credentials")
	}
	if _, ok := (*User)(nil).TeamID(); ok {
		t.Fatal("nil team")
	}
	verified := time.Now()
	user = User{Name: "Ada", Email: "ada@example.com", EmailVerifiedAt: &verified}
	if !user.HasVerifiedEmail() || user.EmailForVerification() != "ada@example.com" {
		t.Fatal("verified")
	}
	if user.MailAddress().Name != "Ada" || user.MailAddress().Email != "ada@example.com" {
		t.Fatal("mail address")
	}
	if user.DisplayName() != "ada@example.com" {
		t.Fatal("display name falls back to email")
	}
	first, last := "Ada", "Lovelace"
	user.FirstName = &first
	user.LastName = &last
	if user.DisplayName() != "Ada - Lovelace" {
		t.Fatal("display name")
	}
	blank := "  "
	user.FirstName = &blank
	if user.DisplayName() != "ada@example.com" {
		t.Fatal("blank first name falls back to email")
	}
	if (User{}).HasVerifiedEmail() {
		t.Fatal("unverified")
	}
}
