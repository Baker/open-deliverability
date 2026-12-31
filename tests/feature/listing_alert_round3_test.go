package feature_test

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/dnsbl"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestListingAlertInitialListingOmitsAtLeastUnderAMinute(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "initial-minute@example.com")
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.81", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		if !email.HasTo(user.Email) {
			return false
		}
		body := email.HTML + email.Text
		return strings.Contains(body, "under a minute") && !strings.Contains(body, "at least under a minute")
	})
}

func TestListingAlertDeployHistoryStaysSilent(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := member(client, false)
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.84", LastStatus: "listed"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	rc := "127.0.0.2"
	if err := model.CreateRelated(client.Context(), &ip, &models.BlocklistCheck{
		BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: now.Add(-48 * time.Hour), ReturnCode: &rc,
	}, "checks"); err != nil {
		t.Fatal(err)
	}
	event := models.ListingEvent{
		TargetType: ip.MorphName(), TargetID: ip.ID, BlocklistID: zen.ID,
		Kind: models.ListingEventListed, Source: models.ListingEventSourceBackfill,
		OccurredAt: now.Add(-48 * time.Hour), DetectedAt: now.Add(-48 * time.Hour),
	}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	if _, err := db.From(client.Context()).ExecContext(client.Context(), `UPDATE listing_events SET notified_at = CURRENT_TIMESTAMP, digest_sent_at = CURRENT_TIMESTAMP WHERE notified_at IS NULL`); err != nil {
		t.Fatal(err)
	}

	client.Travel(16 * time.Minute)
	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
}

func TestListingAlertDigestFromJobOutput(t *testing.T) {
	html := writeListingAlertEmailFixture(t)
	body := strings.ToLower(html)
	for _, snippet := range []string{
		"open deliverability",
		"listing changes",
		"1 hour",
		"manage notifications",
		"team-wide listing alerts",
	} {
		if !strings.Contains(body, snippet) {
			t.Fatalf("job-rendered digest missing %q", snippet)
		}
	}
}
