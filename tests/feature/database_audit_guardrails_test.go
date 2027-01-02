package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestMonitorDeleteRemovesChecks(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.44", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	list, err := model.Query[models.Blocklist]().WhereEq("enabled", true).WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	check := models.BlocklistCheck{BlocklistID: list.ID, TargetType: ip.MorphName(), TargetID: ip.ID, Status: "clean", CheckedAt: date.Now(client.Context())}
	if err := model.Create(client.Context(), &check); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Delete("/monitored-ips/" + itoa(ip.ID)).AssertRedirect("/monitored-ips")
	client.AssertDatabaseMissing("blocklist_checks", db.Values{"id": check.ID})
}

func TestRecentScansDoesNotScaleWithEveryMonitor(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	seedRecentScanMonitors(t, client, team.ID, 30)
	scans, err := actions.RecentScans(client.Context(), team.ID, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(scans) > 8 {
		t.Fatalf("expected at most 8 scans, got %d", len(scans))
	}
}

func TestInvitationLookupUsesHash(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	raw := "abc123deadbeef"
	invitation := models.TeamInvitation{
		TeamID: team.ID, Email: "hash@example.com", Role: models.RoleMember,
		Token: actions.HashToken(raw), InvitedBy: owner.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := model.Create(client.Context(), &invitation); err != nil {
		t.Fatal(err)
	}
	found, err := actions.FindTeamInvitationByToken(client.Context(), raw)
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != invitation.ID {
		t.Fatalf("expected invitation %d, got %d", invitation.ID, found.ID)
	}
	if found.Token == raw {
		t.Fatal("invitation token must be stored as a hash, not plaintext")
	}
}

func TestLastOwnerCannotDemoteSelf(t *testing.T) {
	client := tests.New(t)
	owner, team := member(client, false)
	client.ActingAs(&owner).Post("/team/members/"+itoa(owner.ID), url.Values{
		"role": {models.RoleMember},
	}).AssertInvalid("member_role")
	client.AssertDatabaseHas("team_memberships", db.Values{"team_id": team.ID, "user_id": owner.ID, "role": models.RoleOwner})
}

func TestStuckImportCanBeReclaimed(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	stale := date.Now(client.Context()).Add(-time.Hour)
	imp := models.MonitorImport{
		TeamID: team.ID, UserID: user.ID, Kind: actions.ImportKindIP, Filename: "ips.csv",
		Status: actions.ImportRunning, ClaimedAt: &stale,
	}
	if err := model.Create(client.Context(), &imp); err != nil {
		t.Fatal(err)
	}
	if err := actions.RunMonitorImport(client.Context(), imp.ID); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&imp)
	if imp.Status != actions.ImportCompleted {
		t.Fatalf("expected reclaimed import to finish, status=%q", imp.Status)
	}
}

func TestNewMigrationsAreRegistered(t *testing.T) {
	found := false
	for _, migration := range migrations.All {
		if migration.Name == "2026_12_30_164500_database_audit_hardening" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("database audit migration must be registered in migrations.All")
	}
}

func TestMorphMigrationsHaveCleanupOrForeignKey(t *testing.T) {
	legacy := map[string]bool{
		"0001_01_01_000003_create_deliverability_tables.go": true,
	}
	root := filepath.Join("..", "..", "database", "migrations")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || entry.Name() == "migrations.go" {
			continue
		}
		if legacy[entry.Name()] {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		if !strings.Contains(text, "Morphs(") {
			continue
		}
		hasFK := strings.Contains(text, "Foreign(") || strings.Contains(text, "Constrained()")
		hasCleanup := strings.Contains(text, "DeleteMonitorChecks")
		if !hasFK && !hasCleanup {
			t.Fatalf("%s: polymorphic targets must declare a foreign key or document check cleanup on parent delete (see actions.DeleteMonitorChecks)", entry.Name())
		}
	}
}

func TestRememberTokensStayFrameworkOwned(t *testing.T) {
	t.Skip("Laravel auth compares remember cookies to the stored remember_token verbatim; hashing requires framework support.")
}

func seedRecentScanMonitors(t *testing.T, client *laraveltest.Client, teamID int64, n int) {
	t.Helper()
	list, err := model.Query[models.Blocklist]().WhereEq("enabled", true).WhereEq("kind", "domain").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	for i := range n {
		domain := models.MonitoredDomain{
			TeamID: teamID, Domain: fmt.Sprintf("scan-%d-%d.example.com", teamID, time.Now().UnixNano()+int64(i)), LastStatus: "unknown",
		}
		if err := model.Create(client.Context(), &domain); err != nil {
			t.Fatal(err)
		}
		check := models.BlocklistCheck{
			BlocklistID: list.ID, TargetType: domain.MorphName(), TargetID: domain.ID,
			Status: "clean", CheckedAt: now,
		}
		if err := model.Create(client.Context(), &check); err != nil {
			t.Fatal(err)
		}
	}
}
