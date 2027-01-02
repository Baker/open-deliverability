package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/database/migrations"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTeamPageRequiresAMembership(t *testing.T) {
	client := tests.New(t)
	client.Get("/team").AssertRedirect("/login")

	user, team := member(client, false)
	client.ActingAs(&user).Get("/team").AssertOK().AssertInertia("Team/Show").AssertSee(team.Name)
	client.ActingAs(&user).Get("/team/members").AssertOK().AssertInertia("Team/Members").AssertSee(user.Email)
}

func TestOwnersCanRenameInviteAndShareMonitors(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner, team := member(client, false)
	guest, guestTeam := member(client, false)

	client.ActingAs(&owner).Post("/team", url.Values{"name": {"Northwind"}}).AssertRedirect("/team")
	client.AssertDatabaseHas("teams", db.Values{"id": team.ID, "name": "Northwind"})

	client.ActingAs(&owner).Post("/team/invitations", url.Values{
		"email": {guest.Email},
		"role":  {models.RoleMember},
	}).AssertRedirect("/team/members")
	var inviteURL string
	emails.AssertSent(func(m mails.TeamInvitation, email *mail.Email) bool {
		inviteURL = m.URL
		return m.TeamName == "Northwind" && email.HasTo(guest.Email)
	})
	inviteToken := invitationPathToken(inviteURL)

	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&guest).Get("/team-invitations/" + inviteToken).AssertOK().AssertInertia("Team/Accept")
	client.ActingAs(&guest).Post("/team-invitations/"+inviteToken, nil).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": guest.ID, "role": models.RoleMember})
	client.Refresh(&guest)
	if guest.CurrentTeamID == nil || *guest.CurrentTeamID != team.ID {
		t.Fatal("expected the invitee to switch onto the invited team")
	}
	client.ActingAs(&guest).Get("/monitored-ips").AssertOK().AssertSee(ip.Address)
	client.ActingAs(&guest).Post("/seed-address-rotations", nil).AssertForbidden()

	client.ActingAs(&guest).Post("/teams/"+itoa(guestTeam.ID)+"/switch", nil).AssertRedirect("/dashboard")
	client.Refresh(&guest)
	client.ActingAs(&guest).Get("/monitored-ips").AssertOK().AssertDontSee(ip.Address)
}

func TestAMemberCannotInviteAndAStrangerCannotAccept(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	memberUser, _ := member(client, false)
	stranger, _ := member(client, false)
	if err := model.Create(client.Context(), &models.TeamMembership{
		TeamID: team.ID, UserID: memberUser.ID, Role: models.RoleMember,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&memberUser).Post("/teams/"+itoa(team.ID)+"/switch", nil).AssertRedirect("/dashboard")
	client.Refresh(&memberUser)
	client.ActingAs(&memberUser).Post("/team/invitations", url.Values{
		"email": {"pat@example.com"},
		"role":  {models.RoleMember},
	}).AssertForbidden()

	invitation := models.TeamInvitation{
		TeamID: team.ID, Email: "pat@example.com", Role: models.RoleMember,
		Token: actions.HashToken("invite-token"), InvitedBy: owner.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&stranger).Post("/team-invitations/invite-token", nil).AssertInvalid("email")
	client.Get("/team-invitations/invite-token").AssertRedirect("/login")
}

func TestTheLastOwnerCannotLeave(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	client.ActingAs(&owner).Delete("/team/membership").AssertInvalid("team")
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": owner.ID, "role": models.RoleOwner})
}

func TestUsersCanCreateAndSwitchTeams(t *testing.T) {
	client := tests.New(t)
	user, first := member(client, false)
	client.ActingAs(&user).Post("/teams", url.Values{"name": {"Second brand"}}).AssertRedirect("/dashboard")
	client.Refresh(&user)
	if user.CurrentTeamID == nil || *user.CurrentTeamID == first.ID {
		t.Fatal("expected the new team to become current")
	}
	client.AssertDatabaseHas("teams", db.Values{"name": "Second brand"})
	client.AssertDatabaseCount("seed_addresses", 4)

	client.ActingAs(&user).Post("/teams/"+itoa(first.ID)+"/switch", nil).AssertRedirect("/dashboard")
	client.Refresh(&user)
	if user.CurrentTeamID == nil || *user.CurrentTeamID != first.ID {
		t.Fatal("expected to switch back")
	}
}

func TestMembersShowWhetherTwoFactorIsOn(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	person := client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.TwoFactor = new(crypt.NewEncrypted(credentials))
	})
	if err := model.Create(client.Context(), &models.TeamMembership{
		TeamID: team.ID, UserID: person.ID, Role: models.RoleMember,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/team/members").AssertOK().AssertInertia("Team/Members").
		AssertPropCount("members", 2).
		AssertProp("members.0.email", owner.Email).
		AssertProp("members.0.two_factor", false).
		AssertProp("members.1.email", person.Email).
		AssertProp("members.1.two_factor", true)
}

func TestOwnersCanChangeRolesRemoveMembersAndCancelInvites(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner, team := member(client, false)
	person, _ := member(client, false)
	if err := model.Create(client.Context(), &models.TeamMembership{
		TeamID: team.ID, UserID: person.ID, Role: models.RoleMember,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Post("/team/members/"+itoa(person.ID), url.Values{"role": {models.RoleAdmin}}).AssertRedirect("/team/members")
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": person.ID, "role": models.RoleAdmin})
	client.ActingAs(&owner).Post("/team/members/"+itoa(owner.ID), url.Values{"role": {models.RoleMember}}).AssertInvalid("member_role")

	client.ActingAs(&owner).Post("/team/invitations", url.Values{
		"email": {owner.Email},
		"role":  {models.RoleMember},
	}).AssertInvalid("email")
	client.ActingAs(&owner).Post("/team/invitations", url.Values{
		"email": {person.Email},
		"role":  {models.RoleMember},
	}).AssertInvalid("email")
	client.ActingAs(&owner).Post("/team/invitations", url.Values{
		"email": {"pat@example.com"},
		"role":  {models.RoleMember},
	}).AssertRedirect("/team/members")
	client.ActingAs(&owner).Post("/team/invitations", url.Values{
		"email": {"pat@example.com"},
		"role":  {models.RoleAdmin},
	}).AssertRedirect("/team/members")
	emails.AssertSentTimes[mails.TeamInvitation](2)
	client.ActingAs(&owner).Get("/team/members").AssertOK().AssertInertia("Team/Members").
		AssertPropCount("invitations", 1).
		AssertProp("invitations.0.email", "pat@example.com").
		AssertProp("invitations.0.role", models.RoleAdmin).
		AssertProp("invitations.0.expires_label", "Expires in 7 days")

	invitation, err := model.Query[models.TeamInvitation]().WhereEq("email", "pat@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Delete("/team/invitations/" + itoa(invitation.ID)).AssertRedirect("/team/members")
	client.AssertDatabaseMissing("team_invitations", db.Values{"id": invitation.ID})

	client.ActingAs(&owner).Delete("/team/members/" + itoa(person.ID)).AssertRedirect("/team/members")
	client.AssertDatabaseMissing("team_memberships", db.Values{"team_id": team.ID, "user_id": person.ID})
	client.ActingAs(&owner).Delete("/team/members/" + itoa(owner.ID)).AssertInvalid("member")
}

func TestAMemberCanLeaveAndAStrangerCannotSwitch(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	person, home := member(client, false)
	if err := model.Create(client.Context(), &models.TeamMembership{
		TeamID: team.ID, UserID: person.ID, Role: models.RoleMember,
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&person).Post("/teams/"+itoa(team.ID)+"/switch", nil).AssertRedirect("/dashboard")
	client.Refresh(&person)
	client.ActingAs(&person).Delete("/team/membership").AssertRedirect("/dashboard")
	client.Refresh(&person)
	if person.CurrentTeamID == nil || *person.CurrentTeamID != home.ID {
		t.Fatal("expected leaving to restore the remaining team")
	}

	stranger, _ := member(client, false)
	client.ActingAs(&stranger).Post("/teams/"+itoa(team.ID)+"/switch", nil).AssertNotFound()
}

func TestAFormerOwnerCanCreateATeamAfterLeaving(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	successor, _ := member(client, false)
	if err := model.Create(client.Context(), &models.TeamMembership{
		TeamID: team.ID, UserID: successor.ID, Role: models.RoleOwner,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Delete("/team/membership").AssertRedirect("/team")
	client.Refresh(&owner)
	if owner.CurrentTeamID != nil {
		t.Fatal("expected leaving the last team to clear the current team")
	}
	client.ActingAs(&owner).Get("/dashboard").AssertRedirect("/team")
	client.ActingAs(&owner).Get("/team").AssertOK().AssertInertia("Team/Show")
	client.ActingAs(&owner).Post("/teams", url.Values{"name": {"Next brand"}}).AssertRedirect("/dashboard")
	client.Refresh(&owner)
	if owner.CurrentTeamID == nil {
		t.Fatal("expected the new team to become current")
	}
	client.ActingAs(&owner).Get("/dashboard").AssertOK()
}

func TestAccountTeamsListsMembershipsAndPendingInvites(t *testing.T) {
	client := tests.New(t)
	client.Get("/user/teams").AssertRedirect("/login")

	user, team := member(client, false)
	other, otherTeam := member(client, false)
	_, expiredTeam := member(client, false)
	invitation := models.TeamInvitation{
		TeamID: otherTeam.ID, Email: user.Email, Role: models.RoleMember,
		Token: actions.HashToken("pending-token"), InvitedBy: other.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}
	expired := models.TeamInvitation{
		TeamID: expiredTeam.ID, Email: user.Email, Role: models.RoleAdmin,
		Token: actions.HashToken("expired-token"), InvitedBy: other.ID, ExpiresAt: time.Now().Add(-time.Hour),
	}
	if err := model.Create(client.Context(), &expired); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/user/teams").
		AssertOK().
		AssertInertia("User/Teams").
		AssertSee(team.Name).
		AssertSee(otherTeam.Name).
		AssertDontSee(expiredTeam.Name)

	client.ActingAs(&user).Delete("/user/teams/" + itoa(team.ID)).AssertInvalid("team")
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": user.ID})

	if err := model.Create(client.Context(), &models.TeamMembership{
		TeamID: otherTeam.ID, UserID: user.ID, Role: models.RoleMember,
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Delete("/user/teams/" + itoa(otherTeam.ID)).AssertRedirect("/user/teams")
	client.AssertDatabaseMissing("team_memberships", db.Values{"team_id": otherTeam.ID, "user_id": user.ID})

	stranger, strangerTeam := member(client, false)
	client.ActingAs(&stranger).Delete("/user/teams/" + itoa(team.ID)).AssertNotFound()
	client.ActingAs(&stranger).Delete("/user/teams/" + itoa(strangerTeam.ID)).AssertInvalid("team")
}

func TestAStaleCurrentTeamFallsBackToARemainingMembership(t *testing.T) {
	client := tests.New(t)
	user, first := member(client, false)
	_, second := member(client, false)
	if err := model.Create(client.Context(), &models.TeamMembership{
		TeamID: second.ID, UserID: user.ID, Role: models.RoleMember,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.TeamMembership]().
		WhereEq("team_id", first.ID).
		WhereEq("user_id", user.ID).
		Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/monitored-ips").AssertOK()
	client.Refresh(&user)
	if user.CurrentTeamID == nil || *user.CurrentTeamID != second.ID {
		t.Fatal("expected the remaining membership to become current")
	}
}

func TestAnInvitationAcceptsAMixedCaseAccountEmail(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	guest, _ := member(client, false)
	mixed := strings.ToUpper(guest.Email)
	if err := model.Update(client.Context(), &guest, db.Values{"email": mixed}); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&guest)
	invitation := models.TeamInvitation{
		TeamID: team.ID, Email: strings.ToLower(mixed), Role: models.RoleMember,
		Token: actions.HashToken("mixed-token"), InvitedBy: owner.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&guest).Get("/team-invitations/mixed-token").AssertOK().AssertInertia("Team/Accept")
	client.ActingAs(&guest).Post("/team-invitations/mixed-token", nil).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": guest.ID, "role": models.RoleMember})
}

func TestAnInvitationCanBeOpenedAndAcceptedByID(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	guest, _ := member(client, false)
	stranger, _ := member(client, false)
	expiredGuest, _ := member(client, false)
	invitation := models.TeamInvitation{
		TeamID: team.ID, Email: guest.Email, Role: models.RoleMember,
		Token: actions.HashToken("id-token"), InvitedBy: owner.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}
	expired := models.TeamInvitation{
		TeamID: team.ID, Email: expiredGuest.Email, Role: models.RoleAdmin,
		Token: actions.HashToken("id-expired"), InvitedBy: owner.ID, ExpiresAt: time.Now().Add(-time.Hour),
	}
	if err := model.Create(client.Context(), &expired); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&guest).Get("/user/invitations/" + itoa(invitation.ID)).
		AssertOK().
		AssertInertia("Team/Accept").
		AssertSee(team.Name)
	client.ActingAs(&stranger).Get("/user/invitations/" + itoa(invitation.ID)).AssertNotFound()
	client.ActingAs(&stranger).Post("/user/invitations/"+itoa(invitation.ID), nil).AssertNotFound()
	client.ActingAs(&expiredGuest).Get("/user/invitations/" + itoa(expired.ID)).AssertNotFound()
	client.ActingAs(&guest).Get("/user/invitations/999999").AssertNotFound()
	client.ActingAs(&guest).Post("/user/invitations/"+itoa(invitation.ID), nil).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": guest.ID, "role": models.RoleMember})
	client.AssertDatabaseMissing("team_invitations", db.Values{"id": invitation.ID})
}

func TestInvitationTokenBackfillHashesPlaintextRows(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	plain := models.TeamInvitation{
		TeamID: team.ID, Email: "plain@example.com", Role: models.RoleMember,
		Token: "plaintext-invite-token", InvitedBy: owner.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	hashed := models.TeamInvitation{
		TeamID: team.ID, Email: "hashed@example.com", Role: models.RoleMember,
		Token: actions.HashToken("already-hashed"), InvitedBy: owner.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := model.Create(client.Context(), &plain); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &hashed); err != nil {
		t.Fatal(err)
	}
	if err := migrations.HashExistingInvitationTokens(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("team_invitations", db.Values{"id": plain.ID, "token": actions.HashToken("plaintext-invite-token")})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": hashed.ID, "token": actions.HashToken("already-hashed")})
}

func TestExpiredInvitationsAreGone(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	guest, _ := member(client, false)
	invitation := models.TeamInvitation{
		TeamID: team.ID, Email: guest.Email, Role: models.RoleMember,
		Token: actions.HashToken("expired-token"), InvitedBy: owner.ID, ExpiresAt: time.Now().Add(-time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&guest).Get("/team-invitations/expired-token").AssertNotFound()
	client.ActingAs(&owner).Get("/team/members").AssertOK().AssertDontSee("expired-token")
	client.ActingAs(&owner).Get("/team/members").AssertOK().AssertDontSee(guest.Email)
}

func TestTeamFactoriesCreateRows(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	invite := client.Create(factories.TeamInvitation, func(row *models.TeamInvitation) {
		row.TeamID = team.ID
		row.InvitedBy = owner.ID
	})
	if invite.ID == 0 {
		t.Fatal("expected an invitation")
	}
	extra, _ := member(client, false)
	membership := client.Create(factories.TeamMembership, func(row *models.TeamMembership) {
		row.TeamID = team.ID
		row.UserID = extra.ID
		row.Role = models.RoleMember
	})
	if membership.ID == 0 {
		t.Fatal("expected a membership")
	}
}

func TestBackfillTeamMembershipsCopiesTheCurrentTeam(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	if _, err := model.Query[models.TeamMembership]().WhereEq("user_id", user.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	lonely := client.Create(factories.User)
	if err := migrations.BackfillTeamMemberships(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": user.ID})
	client.AssertDatabaseMissing("team_memberships", db.Values{"user_id": lonely.ID})
	if err := migrations.BackfillTeamMemberships(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func invitationPathToken(link string) string {
	const marker = "/team-invitations/"
	if i := strings.Index(link, marker); i >= 0 {
		return strings.TrimSuffix(link[i+len(marker):], "/")
	}
	if i := strings.LastIndex(link, "/"); i >= 0 && i+1 < len(link) {
		return link[i+1:]
	}
	return link
}
