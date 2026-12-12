package models

import "testing"

func TestRememberTokenAndSeedRotation(t *testing.T) {
	token := "remember-me"
	if (User{RememberToken: &token}).AuthRememberToken() != token {
		t.Fatal("token")
	}
	if (User{}).AuthRememberToken() != "" {
		t.Fatal("missing token")
	}
	if (*User)(nil).CanRotateSeedAddresses() {
		t.Fatal("nil user")
	}
	member := User{Role: RoleMember}
	if member.CanRotateSeedAddresses() {
		t.Fatal("member")
	}
	admin := User{Role: RoleAdmin}
	owner := User{Role: RoleOwner}
	if !admin.CanRotateSeedAddresses() || !owner.CanRotateSeedAddresses() {
		t.Fatal("admin or owner")
	}
}
