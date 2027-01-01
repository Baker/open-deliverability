package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/jobs"
	"app/mails"
	"app/tests"
)

func TestListingAlertScopedDigestWritesM6HTML(t *testing.T) {
	if os.Getenv("WRITE_M6_PR_ASSETS") == "" {
		t.Skip("set WRITE_M6_PR_ASSETS=1 to write PR assets")
	}
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "scoped-digest@example.com")
	watched := monitorIP(t, client, team, "203.0.113.80", "ipv4", "scoped-pool")
	ignored := monitorIP(t, client, team, "203.0.113.81", "ipv4", "out-of-scope")
	setListingAlertScopeSelected(t, client.Context(), team.ID, nil, []int64{watched.ID}, nil)
	listingListedExistingIP(t, client, watched)
	listingListedExistingIP(t, client, ignored)

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(m mails.ListingAlertDigest, email *mail.Email) bool {
		if !email.HasTo("scoped-digest@example.com") {
			return false
		}
		if strings.Contains(email.HTML+email.Text, ignored.Address) {
			t.Fatal("scoped digest must not mention out-of-scope monitor")
		}
		return strings.Contains(email.HTML+email.Text, watched.Address)
	})

	sent := emails.Emails()[0]
	dir := filepath.Join("..", "..", ".github", "pr-assets", "m6")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "listing-alert-scoped-digest.html")
	if err := os.WriteFile(out, []byte(sent.HTML), 0o644); err != nil {
		t.Fatal(err)
	}
}
