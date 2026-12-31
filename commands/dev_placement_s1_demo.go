package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/mailboxes"
	"app/models"
)

// DevPlacementS1Demo seeds placement-rate screenshot fixtures for the regular local user.
type DevPlacementS1Demo struct{}

func (*DevPlacementS1Demo) Name() string { return "dev:placement-s1-demo" }
func (*DevPlacementS1Demo) Description() string {
	return "Seed S1 placement-rate demo tests for screenshots (local only)"
}

func (*DevPlacementS1Demo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("dev:placement-s1-demo only runs when APP_ENV is local")
	}

	user, err := model.Query[models.User]().WhereEq("email", "user@example.com").First(ctx)
	if err != nil {
		return fmt.Errorf("user@example.com not found (run dev:users first): %w", err)
	}
	if user.CurrentTeamID == nil {
		return fmt.Errorf("user@example.com has no current team")
	}
	teamID := *user.CurrentTeamID

	mixed, err := upsertDemoTest(ctx, teamID, demoMixedSubject)
	if err != nil {
		return err
	}
	if err := replacePlacements(ctx, mixed.ID, demoMixedPlacements()); err != nil {
		return err
	}

	provisional, err := upsertDemoTest(ctx, teamID, demoProvisionalSubject)
	if err != nil {
		return err
	}
	if err := replacePlacements(ctx, provisional.ID, demoProvisionalPlacements()); err != nil {
		return err
	}

	empty, err := upsertDemoTest(ctx, teamID, demoEmptySubject)
	if err != nil {
		return err
	}
	if err := replacePlacements(ctx, empty.ID, nil); err != nil {
		return err
	}

	issues, err := upsertDemoTest(ctx, teamID, demoIssuesSubject)
	if err != nil {
		return err
	}
	if err := replacePlacements(ctx, issues.ID, demoIssuesPlacements()); err != nil {
		return err
	}
	if err := orderDemoTestsForDashboard(ctx, mixed, provisional, empty, issues); err != nil {
		return err
	}

	c.Line("S1 demo seed tests (user team):")
	c.Line(fmt.Sprintf("  mixed=%d", mixed.ID))
	c.Line(fmt.Sprintf("  provisional=%d", provisional.ID))
	c.Line(fmt.Sprintf("  empty=%d", empty.ID))
	c.Line(fmt.Sprintf("  issues=%d", issues.ID))

	return nil
}

const (
	demoMixedSubject       = "S1 demo — mixed placement"
	demoProvisionalSubject = "S1 demo — provisional"
	demoEmptySubject       = "S1 demo — empty"
	demoIssuesSubject      = "S1 demo — IMAP error and missing"
)

type demoPlacement struct {
	provider string
	address  string
	status   string
	folder   *string
}

func demoMixedPlacements() []demoPlacement {
	return []demoPlacement{
		{"gmail", "g1@gmail.com", "inbox", strPtr("INBOX")},
		{"gmail", "g2@gmail.com", "inbox", strPtr("INBOX")},
		{"gmail", "g3@gmail.com", "inbox", strPtr("INBOX")},
		{"gmail", "g4@gmail.com", "inbox", strPtr("INBOX")},
		{"gmail", "g5@gmail.com", "promotions", strPtr("[Gmail]/Promotions")},
		{"gmail", "g6@gmail.com", "promotions", strPtr("[Gmail]/Promotions")},
		{"outlook", "o1@outlook.com", "spam", strPtr("Junk Email")},
		{"outlook", "o2@outlook.com", "spam", strPtr("Junk Email")},
		{"imap", "i1@corp.test", "missing", nil},
		{"imap", "i2@corp.test", "error", nil},
	}
}

func demoProvisionalPlacements() []demoPlacement {
	return []demoPlacement{
		{"gmail", "wait@gmail.com", "inbox", strPtr("INBOX")},
		{"outlook", "wait@outlook.com", "pending", nil},
	}
}

func demoIssuesPlacements() []demoPlacement {
	return []demoPlacement{
		{"gmail", "ok@gmail.com", "inbox", strPtr("INBOX")},
		{"imap", "lost@corp.test", "missing", nil},
		{"imap", "broken@corp.test", "error", nil},
		{"imap", "odd@corp.test", "weird-folder", strPtr("Odd")},
	}
}

func upsertDemoTest(ctx context.Context, teamID int64, subject string) (models.SeedTest, error) {
	existing, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WhereEq("subject", subject).
		First(ctx)
	if err == nil {
		return existing, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return models.SeedTest{}, err
	}

	address := models.SeedAddress{TeamID: teamID, Address: slugAddress(subject), Active: true}
	if err := model.Create(ctx, &address); err != nil {
		return models.SeedTest{}, err
	}
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<s1-" + slugAddress(subject) + ">",
		FromAddress: "news@example.com", Subject: subject, ReceivedAt: date.Now(ctx),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Status: "complete",
	}
	if subject == demoProvisionalSubject {
		test.Status = "complete"
	}
	if err := model.Create(ctx, &test); err != nil {
		return models.SeedTest{}, err
	}
	return test, nil
}

func replacePlacements(ctx context.Context, testID int64, specs []demoPlacement) error {
	rows, err := model.Query[models.SeedPlacement]().WhereEq("seed_test_id", testID).Get(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := model.Delete(ctx, &row); err != nil {
			return err
		}
	}
	for _, spec := range specs {
		inbox, err := ensureDemoInbox(ctx, spec.provider, spec.address)
		if err != nil {
			return err
		}
		placement := models.SeedPlacement{
			SeedTestID:  testID,
			SeedInboxID: inbox.ID,
			Status:      spec.status,
			Folder:      spec.folder,
			Metadata:    db.NewJSON(models.PlacementMetadata{}),
			Headers:     db.NewJSON(map[string][]string{}),
		}
		if err := model.Create(ctx, &placement); err != nil {
			return err
		}
	}
	return nil
}

func ensureDemoInbox(ctx context.Context, provider, address string) (models.SeedInbox, error) {
	existing, err := model.Query[models.SeedInbox]().WhereEq("address", address).First(ctx)
	if err == nil {
		return existing, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return models.SeedInbox{}, err
	}
	inbox := models.SeedInbox{
		Provider:   provider,
		Address:    address,
		Host:       "imap.gmail.com",
		Port:       993,
		Encryption: "tls",
		Username:   address,
		Password:   crypt.NewEncrypted("secret"),
		Folders:    db.NewJSON(mailboxes.DefaultFolders(provider)),
		Active:     true,
	}
	if provider == "outlook" {
		inbox.Host = "outlook.office365.com"
	} else if provider == "imap" {
		inbox.Host = "imap.corp.test"
	}
	if err := model.Create(ctx, &inbox); err != nil {
		return models.SeedInbox{}, err
	}
	return inbox, nil
}

func slugAddress(subject string) string {
	s := strings.ToLower(subject)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "—", "")
	for _, ch := range []string{"'", "\"", "(", ")"} {
		s = strings.ReplaceAll(s, ch, "")
	}
	return "s1-" + s + "@seed.example.com"
}

func strPtr(s string) *string {
	return &s
}

func orderDemoTestsForDashboard(ctx context.Context, tests ...models.SeedTest) error {
	now := date.Now(ctx)
	for i, test := range tests {
		// Dashboard lists oldest created_at first; put the mixed demo at the top.
		stamp := now.Add(-time.Duration(len(tests)-1-i) * time.Hour)
		test.ReceivedAt = stamp
		test.CreatedAt = stamp
		test.UpdatedAt = stamp
		if err := model.Save(ctx, &test); err != nil {
			return err
		}
	}
	return nil
}
