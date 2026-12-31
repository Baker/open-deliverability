package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mail"

	"app/mails"
	"app/tests"
)

func TestListingAlertDigestRenderWritesFixture(t *testing.T) {
	if os.Getenv("WRITE_LISTING_ALERT_FIXTURE") == "" {
		t.Skip("set WRITE_LISTING_ALERT_FIXTURE=1 to write email HTML")
	}
	client := tests.New(t)
	clearAt := time.Date(2026, 3, 1, 14, 5, 0, 0, time.UTC)
	confirmAt := time.Date(2026, 3, 1, 15, 35, 0, 0, time.UTC)
	sample := mails.ListingAlertDigest{
		TeamName: "Acme",
		Listed: []mails.ListingAlertLine{
			{
				Headline:     "First seen listed",
				MonitorLabel: "primary-mx",
				Address:      "203.0.113.10",
				Blocklist:    "Spamhaus ZEN",
				ReturnCode:   "127.0.0.2",
				Duration:     "Listed for 42 minutes",
				DelistURL:    "https://check.spamhaus.org/listed/?searchterm=203.0.113.10",
			},
			{
				Headline:     "First seen listed",
				MonitorLabel: "backup-smtp",
				Address:      "203.0.113.11",
				Blocklist:    "SpamCop",
				ReturnCode:   "127.0.0.2",
				Note:         "spam wave",
				Duration:     "Listed for 2 hours",
			},
			{
				Headline:     "Already listed when monitoring started",
				MonitorLabel: "edge-gw",
				Address:      "203.0.113.12",
				Blocklist:    "Abusix Mail Intelligence Black",
				ReturnCode:   "127.0.0.2",
				Note:         "trap",
				Duration:     "Listed for at least 3 days",
			},
		},
		ListedCount: 3,
		Delisted: []mails.ListingAlertLine{
			{
				Headline:         "First seen clear",
				MonitorLabel:     "newsletter",
				Address:          "203.0.113.20",
				Blocklist:        "Spamhaus ZEN",
				ReturnCode:       "127.0.0.2",
				Duration:         "Listed for 1 day",
				FirstSeenClearAt: clearAt,
				ConfirmedAt:      confirmAt,
			},
		},
		DelistedCount: 1,
	}
	rendered, err := mail.Render(client.Context(), sample)
	if err != nil {
		t.Fatal(err)
	}
	for _, snippet := range []string{"Open Deliverability", "Request removal", "spam wave", "Listed for at least", "Confirmed", "First seen clear"} {
		if !strings.Contains(rendered.HTML, snippet) {
			t.Fatalf("fixture HTML missing %q", snippet)
		}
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
