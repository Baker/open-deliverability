package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/jobs"
	"app/mails"
	"app/services"
	"app/tests"
)

func writeListingAlertEmailFixture(t *testing.T) string {
	t.Helper()
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "fixture-job@example.com")
	ip, _ := listingListed(t, client, team, "203.0.113.86")

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	client.Travel(61 * time.Minute)
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	client.Travel(6 * time.Hour)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()

	var html string
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		if !email.HasTo(user.Email) {
			return false
		}
		combined := strings.ToLower(email.HTML + email.Text)
		if !strings.Contains(combined, "listing changes") || !strings.Contains(combined, "1 hour") {
			return false
		}
		html = email.HTML
		return true
	})
	return html
}

func TestListingAlertDigestRenderWritesFixture(t *testing.T) {
	if os.Getenv("WRITE_LISTING_ALERT_FIXTURE") == "" {
		t.Skip("set WRITE_LISTING_ALERT_FIXTURE=1 to write email HTML")
	}
	html := writeListingAlertEmailFixture(t)
	dir := filepath.Join("..", "..", ".github", "pr-assets", "m2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "listing-alert-email.html")
	if err := os.WriteFile(out, []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
}
