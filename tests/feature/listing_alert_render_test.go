package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/mail"

	"app/mails"
	"app/tests"
)

func TestListingAlertDigestRenderWritesFixture(t *testing.T) {
	if os.Getenv("WRITE_LISTING_ALERT_FIXTURE") == "" {
		t.Skip("set WRITE_LISTING_ALERT_FIXTURE=1 to write email HTML")
	}
	client := tests.New(t)
	sample := mails.ListingAlertDigest{
		TeamName: "Acme",
		Listed: []mails.ListingAlertLine{{
			Headline:     "First seen listed",
			MonitorLabel: "primary-mx",
			Address:      "203.0.113.10",
			Blocklist:    "Spamhaus ZEN",
			ReturnCode:   "127.0.0.2",
			Note:         "",
			DelistURL:    "https://check.spamhaus.org/listed/?searchterm=203.0.113.10",
			Duration:     "Listed for under a minute",
		}},
		ListedCount: 1,
	}
	rendered, err := mail.Render(client.Context(), sample)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "..", ".github", "pr-assets", "m2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "listing-alert-email.html")
	if err := os.WriteFile(out, []byte(rendered.HTML), 0o644); err != nil {
		t.Fatal(err)
	}
}
