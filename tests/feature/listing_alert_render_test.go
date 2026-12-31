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
	confirmAt := time.Date(2026, 3, 1, 15, 35, 0, 0, time.UTC)
	sample := mails.ListingAlertDigest{
		TeamName:     "Acme",
		DashboardURL: "https://example.test/dashboard",
		SettingsURL:  "https://example.test/settings",
		Listed: []mails.ListingAlertLine{
			{
				Headline:     "First seen listed",
				MonitorLabel: "primary-mx",
				Address:      "203.0.113.10",
				Blocklist:    "Spamhaus ZEN",
				ReturnCode:   "127.0.0.2",
				Duration:     "Listed for 42 minutes",
				DelistURL:    "https://check.spamhaus.org/listed/?searchterm=203.0.113.10",
				MonitorURL:   "https://example.test/monitors/1",
			},
			{
				Headline:     "First seen listed",
				MonitorLabel: "backup-smtp",
				Address:      "203.0.113.11",
				Blocklist:    "SpamCop",
				ReturnCode:   "127.0.0.2",
				Note:         "spam wave",
				Duration:     "Listed for 2 hours",
				MonitorURL:   "https://example.test/monitors/2",
			},
		},
		ListedCount: 2,
		Initial: []mails.ListingAlertLine{
			{
				Headline:     "Already listed when monitoring started",
				MonitorLabel: "edge-gw",
				Address:      "203.0.113.12",
				Blocklist:    "Abusix Mail Intelligence Black",
				ReturnCode:   "127.0.0.2",
				Note:         "trap",
				Duration:     "Listed for at least 3 days",
				MonitorURL:   "https://example.test/monitors/3",
			},
		},
		Delisted: []mails.ListingAlertLine{
			{
				Headline:       "Confirmed delist",
				MonitorLabel:   "newsletter",
				Address:        "203.0.113.20",
				Blocklist:      "Spamhaus ZEN",
				ReturnCode:     "127.0.0.2",
				Duration:       "Listed for 1 day",
				FirstSeenClear: "Sun, 01 Mar 2026 15:04:00 UTC",
				ConfirmedAt:    confirmAt,
				MonitorURL:     "https://example.test/monitors/4",
				DelistURL:      "https://check.spamhaus.org/listed/?searchterm=203.0.113.20",
			},
		},
		DelistedCount: 1,
		Changes: []mails.ListingAlertLine{
			{
				Headline:     "listed 2 times; currently listed on Spamhaus ZEN",
				MonitorLabel: "flap-mx",
				Address:      "203.0.113.30",
				Blocklist:    "Spamhaus ZEN",
				Grouped:      true,
				CurrentState: "listed",
			},
		},
	}
	rendered, err := mail.Render(client.Context(), sample)
	if err != nil {
		t.Fatal(err)
	}
	for _, snippet := range []string{
		"Open Deliverability",
		"Delist:",
		"spam wave",
		"Reason:",
		"Listed for at least",
		"Confirmed delist",
		"First seen clear:",
		"When something changes",
		"Listing changes",
		"Already listed when monitoring started",
		"Manage notifications",
		"team-wide listing alerts",
	} {
		if !strings.Contains(rendered.HTML, snippet) {
			t.Fatalf("fixture HTML missing %q", snippet)
		}
	}
	if rendered.Headers["List-Unsubscribe"] != "" {
		t.Fatalf("unexpected List-Unsubscribe header = %q", rendered.Headers["List-Unsubscribe"])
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
