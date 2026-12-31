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
	"app/database/factories"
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

func TestListingAlertPartialRecipientRetry(t *testing.T) {
	client := tests.New(t)
	team := client.Create(factories.Team)
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "recipient-a@example.com"
	})
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "recipient-b@example.com"
	})
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "recipient-c@example.com"
	})
	emails := mailtest.New(client)
	listingListed(t, client, team, "203.0.113.82")

	t.Setenv("OD_LISTING_ALERT_FAIL_RECIPIENT", "recipient-b@example.com")
	_ = actions.NotifyListingEvents(client.Context())
	t.Setenv("OD_LISTING_ALERT_FAIL_RECIPIENT", "")

	rows, err := model.Query[models.ListingAlertRecipientDelivery]().Get(client.Context())
	if err != nil || len(rows) != 2 {
		t.Fatalf("successful recipients should be recorded before retry: %+v err=%v", rows, err)
	}
	got := map[string]bool{}
	for _, row := range rows {
		u, err := model.Find[models.User](client.Context(), row.UserID)
		if err != nil {
			t.Fatal(err)
		}
		got[u.Email] = true
	}
	if got["recipient-b@example.com"] || !got["recipient-a@example.com"] || !got["recipient-c@example.com"] {
		t.Fatalf("recipient-b should stay pending while a and c succeed: %+v", got)
	}
	emails.AssertSentTimes[mails.ListingAlertDigest](2)

	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	emails.AssertSentTimes[mails.ListingAlertDigest](3)
	last := emails.Sent[mails.ListingAlertDigest]()[2]
	if !last.HasTo("recipient-b@example.com") {
		t.Fatalf("final pass should deliver to recipient-b, got %+v", last.To)
	}

}

func TestListingAlertFirstCheckCrashThenEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	user = withEmail(t, client, user, "first-check-crash@example.com")
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.83", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns

	t.Setenv("OD_LISTING_SYNC_FAIL", "1")
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OD_LISTING_SYNC_FAIL", "")
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			(strings.Contains(body, "First seen listed") || strings.Contains(body, "Already listed when monitoring started"))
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
	if _, err := db.From(client.Context()).ExecContext(client.Context(), `UPDATE listing_events SET notified_at = CURRENT_TIMESTAMP, digest_sent_at = CURRENT_TIMESTAMP WHERE id = ?`, event.ID); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertNothingSent()
}

func TestCheckBlocklistsNotifyFailureDoesNotFailJob(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	ip, _ := listingListed(t, client, team, "203.0.113.85")
	t.Setenv("OD_LISTING_ALERT_SEND_FAIL", "1")

	attempt := client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID})
	attempt.AssertSucceeded()

	t.Setenv("OD_LISTING_ALERT_SEND_FAIL", "")
	event, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).WhereNull("notified_at").First(client.Context())
	if err != nil || event.ID == 0 {
		t.Fatalf("notify failure should leave events retryable: %+v err=%v", event, err)
	}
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
