package actions_test

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/dnsbl"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

var (
	errTestListingSync      = errors.New("listing event sync failed (test)")
	errTestListingAlertSend = errors.New("listing alert send failed (test)")
	errTestRecipientSend    = errors.New("listing alert recipient send failed (test)")
)

const listingAlertTestScheduleGap = 30 * time.Minute

type listingAlertTestDNS struct {
	hosts map[string][]netip.Addr
}

func (s *listingAlertTestDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	if addrs, ok := s.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func listingAlertTestMember(client *laraveltest.Client, admin bool) (models.User, models.Team) {
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertEmails = true
	})
	user := client.Create(factories.User, func(user *models.User) {
		user.CurrentTeamID = &team.ID
		user.IsAdmin = admin
	})
	return user, team
}

func listingAlertTestWithEmail(t *testing.T, client *laraveltest.Client, user models.User, email string) models.User {
	t.Helper()
	if err := model.Update(client.Context(), &user, db.Values{"email": email}); err != nil {
		t.Fatal(err)
	}
	user.Email = email
	return user
}

func listingAlertTestListed(t *testing.T, client *laraveltest.Client, team models.Team, address string) (models.MonitoredIP, models.Blocklist) {
	t.Helper()
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: address, LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	return ip, zen
}

func withFailingListingSyncNTimes(t *testing.T, ctx context.Context, n int) (context.Context, func()) {
	t.Helper()
	calls := 0
	wrapped := actions.ContextWithSyncListingEventsForTest(ctx, func(ctx context.Context, targetType string, targetID int64, newChecks map[int64]int64) error {
		calls++
		if calls <= n {
			for blocklistID, newCheckID := range newChecks {
				if err := actions.NoteListingSyncFailedForTest(ctx, targetType, targetID, blocklistID, newCheckID); err != nil {
					return err
				}
			}
			return errTestListingSync
		}
		return actions.InvokeSyncListingEventsForTest(ctx, targetType, targetID, newChecks)
	})
	return wrapped, func() {
		if calls < n {
			t.Fatalf("listing sync fail hook ran %d times, want %d", calls, n)
		}
	}
}

func withFailingListingAlertSend(t *testing.T) func() {
	t.Helper()
	return actions.SetSendListingAlertDigestForTest(func(context.Context, models.User, mails.ListingAlertDigest) error {
		return errTestListingAlertSend
	})
}

func withFailingListingAlertSendTo(t *testing.T, email string) func() {
	t.Helper()
	return actions.SetSendListingAlertDigestForTest(func(ctx context.Context, user models.User, digest mails.ListingAlertDigest) error {
		if strings.EqualFold(user.Email, email) {
			return errTestRecipientSend
		}
		return actions.InvokeSendListingAlertDigestForTest(ctx, user, digest)
	})
}

func TestListingAlertSendFailureReleasesClaim(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	_, team := listingAlertTestMember(client, false)
	_, _ = listingAlertTestListed(t, client, team, "203.0.113.92")
	defer withFailingListingAlertSend(t)()
	_ = actions.NotifyListingEvents(client.Context())
	pending, err := model.Query[models.ListingEvent]().
		WhereNull("notified_at").
		WhereNull("digest_sent_at").
		Count(client.Context())
	if err != nil || pending == 0 {
		t.Fatalf("claim released after send failure: count=%d err=%v", pending, err)
	}
}

func TestListingSyncWatermarkPendingAfterCrashedListingSync(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := listingAlertTestMember(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.93", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}

	failCtx, endSync := withFailingListingSyncNTimes(t, client.Context(), 1)
	if err := actions.CheckIP(failCtx, &ip); err != nil {
		t.Fatal(err)
	}
	endSync()
	wm, err := model.Query[models.ListingSyncWatermark]().WhereEq("target_id", ip.ID).First(client.Context())
	if err != nil || wm.LastSyncedCheckID != 0 {
		t.Fatalf("failed listing sync should record incomplete watermark: %+v err=%v", wm, err)
	}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventListed).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Source != models.ListingEventSourceRecovered {
		t.Fatalf("listed source = %q, want recovered", event.Source)
	}
}

func TestListingSyncWatermarkPendingAfterCrashedDelistSync(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := listingAlertTestMember(client, false)
	ip, _ := listingAlertTestListed(t, client, team, "203.0.113.94")
	services.From(client.Context()).DNS = &listingAlertTestDNS{hosts: nil}
	failCtx, endSync := withFailingListingSyncNTimes(t, client.Context(), 1)
	defer endSync()
	if err := actions.CheckIP(failCtx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	delist, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventDelisted).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if delist.Source != models.ListingEventSourceRecovered {
		t.Fatalf("delist source = %q, want recovered", delist.Source)
	}
}

func TestListingAlertRecoveryKeepsOldHistoryAsBackfill(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := listingAlertTestMember(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.95", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	rc := "127.0.0.2"
	history := []models.BlocklistCheck{
		{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when, ReturnCode: &rc},
		{BlocklistID: zen.ID, Status: dnsbl.Clean, CheckedAt: when.Add(listingAlertTestScheduleGap)},
		{BlocklistID: zen.ID, Status: dnsbl.Clean, CheckedAt: when.Add(2 * listingAlertTestScheduleGap)},
	}
	for i := range history {
		if err := model.CreateRelated(client.Context(), &ip, &history[i], "checks"); err != nil {
			t.Fatal(err)
		}
	}
	client.Travel(3 * listingAlertTestScheduleGap)
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	failCtx, endSync := withFailingListingSyncNTimes(t, client.Context(), 1)
	defer endSync()
	if err := actions.CheckIP(failCtx, &ip); err != nil {
		t.Fatal(err)
	}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	events, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		Oldest("occurred_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) < 3 {
		t.Fatalf("events = %+v, want at least three", events)
	}
	if events[0].Source != models.ListingEventSourceBackfill || events[0].Kind != models.ListingEventListed {
		t.Fatalf("oldest listed = %+v, want backfill", events[0])
	}
	if events[1].Source != models.ListingEventSourceBackfill || events[1].Kind != models.ListingEventDelisted {
		t.Fatalf("historical delist = %+v, want backfill", events[1])
	}
	last := events[len(events)-1]
	if last.Source != models.ListingEventSourceRecovered || last.Kind != models.ListingEventListed {
		t.Fatalf("current span = %+v, want recovered listed", last)
	}
	if events[0].OccurredAt.Equal(last.OccurredAt) {
		t.Fatal("recovered must not replace historical backfill occurred_at")
	}
}

func TestListingAlertTwoFailedSyncsThenRecovered(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := listingAlertTestMember(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.61", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	failCtx, endSync := withFailingListingSyncNTimes(t, client.Context(), 2)
	defer endSync()
	for range 2 {
		services.From(client.Context()).DNS = dns
		if err := actions.CheckIP(failCtx, &ip); err != nil {
			t.Fatal(err)
		}
		client.Travel(time.Minute)
	}
	services.From(client.Context()).DNS = dns
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventListed).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Source != models.ListingEventSourceRecovered {
		t.Fatalf("source = %q, want recovered", event.Source)
	}
}

func TestListingAlertBatchedOldAndNewEventsPerRecipient(t *testing.T) {
	client := tests.New(t)
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertEmails = true
	})
	for _, spec := range []struct{ email string }{
		{"recipient-a@example.com"},
		{"recipient-b@example.com"},
		{"recipient-c@example.com"},
	} {
		client.Create(factories.User, func(u *models.User) {
			u.CurrentTeamID = &team.ID
			u.Email = spec.email
		})
	}
	emails := mailtest.New(client)
	_, _ = listingAlertTestListed(t, client, team, "203.0.113.70")
	restoreSend := withFailingListingAlertSendTo(t, "recipient-b@example.com")
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	restoreSend()
	countTo := func(addr string) int {
		n := 0
		for _, msg := range emails.Sent[mails.ListingAlertDigest]() {
			if msg.HasTo(addr) {
				n++
			}
		}
		return n
	}
	lastBodyTo := func(addr string) string {
		for i := len(emails.Sent[mails.ListingAlertDigest]()) - 1; i >= 0; i-- {
			msg := emails.Sent[mails.ListingAlertDigest]()[i]
			if msg.HasTo(addr) {
				return msg.HTML + msg.Text
			}
		}
		return ""
	}
	if countTo("recipient-a@example.com") != 1 || countTo("recipient-c@example.com") != 1 {
		t.Fatalf("first pass: a=%d c=%d", countTo("recipient-a@example.com"), countTo("recipient-c@example.com"))
	}
	if countTo("recipient-b@example.com") != 0 {
		t.Fatal("recipient-b should not get mail while failing")
	}
	_, _ = listingAlertTestListed(t, client, team, "203.0.113.71")
	beforeSecond := countTo("recipient-a@example.com")
	restoreSend = withFailingListingAlertSendTo(t, "recipient-b@example.com")
	for i := 0; i < 6; i++ {
		if err := actions.NotifyListingEvents(client.Context()); err != nil {
			t.Fatal(err)
		}
		pending, _ := model.Query[models.ListingEvent]().WhereNull("digest_sent_at").Count(client.Context())
		if pending == 0 {
			break
		}
		if i == 5 {
			t.Fatalf("events should complete once recipient-b hits the attempt cap")
		}
	}
	restoreSend()
	if countTo("recipient-a@example.com") != beforeSecond+1 || countTo("recipient-c@example.com") != beforeSecond+1 {
		t.Fatalf("want exactly one new email each on second monitor: a=%d c=%d", countTo("recipient-a@example.com"), countTo("recipient-c@example.com"))
	}
	for _, addr := range []string{"recipient-a@example.com", "recipient-c@example.com"} {
		body := strings.ToLower(lastBodyTo(addr))
		if strings.Contains(body, "2 new listings") {
			t.Fatalf("%s second email must not repeat the first event: %s", addr, body)
		}
	}
	if countTo("recipient-b@example.com") != 0 {
		t.Fatal("recipient-b should still have no successful mail")
	}
	pending, err := model.Query[models.ListingEvent]().WhereNull("digest_sent_at").Count(client.Context())
	if err != nil || pending > 0 {
		t.Fatalf("all events should complete: pending=%d err=%v", pending, err)
	}
	bUser, err := model.Query[models.User]().WhereEq("email", "recipient-b@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	bRows, err := model.Query[models.ListingAlertRecipientDelivery]().WhereEq("user_id", bUser.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range bRows {
		if row.SentAt != nil {
			t.Fatalf("recipient-b should never succeed: %+v", row)
		}
		if row.Attempts < 1 {
			t.Fatalf("recipient-b attempts should increase: %+v", row)
		}
	}
}

func TestListingSyncCrashNoWatermarkThenEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := listingAlertTestMember(client, false)
	user = listingAlertTestWithEmail(t, client, user, "crash-no-watermark@example.com")
	ip, _ := listingAlertTestListed(t, client, team, "203.0.113.88")
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	if _, err := db.From(client.Context()).ExecContext(client.Context(), `DELETE FROM listing_sync_watermarks WHERE target_id = ?`, ip.ID); err != nil {
		t.Fatal(err)
	}
	noopSyncCtx := actions.ContextWithSyncListingEventsForTest(client.Context(), func(context.Context, string, int64, map[int64]int64) error {
		return nil
	})
	if err := actions.CheckIP(noopSyncCtx, &ip); err != nil {
		t.Fatal(err)
	}
	count, err := model.Query[models.ListingSyncWatermark]().WhereEq("target_id", ip.ID).Count(client.Context())
	if err != nil || count > 0 {
		t.Fatalf("crash sync should not write a watermark: count=%d err=%v", count, err)
	}
	client.Travel(listingAlertTestScheduleGap)
	services.From(client.Context()).DNS = dns
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	unnotified, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereNull("notified_at").
		Count(client.Context())
	if err != nil || unnotified == 0 {
		t.Fatalf("recovery should leave emailable listing events: count=%d err=%v", unnotified, err)
	}
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		return email.HasTo(user.Email)
	})
}

func TestListingAlertPartialRecipientRetry(t *testing.T) {
	client := tests.New(t)
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertEmails = true
	})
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
	_, _ = listingAlertTestListed(t, client, team, "203.0.113.82")
	restoreSend := withFailingListingAlertSendTo(t, "recipient-b@example.com")
	_ = actions.NotifyListingEvents(client.Context())
	restoreSend()
	rows, err := model.Query[models.ListingAlertRecipientDelivery]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, row := range rows {
		if row.SentAt == nil {
			continue
		}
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
	event, err := model.Query[models.ListingEvent]().WhereNotNull("digest_sent_at").First(client.Context())
	if err != nil || event.ID == 0 {
		t.Fatalf("event should complete after one failure then success: %+v err=%v", event, err)
	}
}

func TestListingAlertFirstCheckCrashThenEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := listingAlertTestMember(client, false)
	user = listingAlertTestWithEmail(t, client, user, "first-check-crash@example.com")
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.83", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	noopSyncCtx := actions.ContextWithSyncListingEventsForTest(client.Context(), func(context.Context, string, int64, map[int64]int64) error {
		return nil
	})
	if err := actions.CheckIP(noopSyncCtx, &ip); err != nil {
		t.Fatal(err)
	}
	wmCount, err := model.Query[models.ListingSyncWatermark]().WhereEq("target_id", ip.ID).Count(client.Context())
	if err != nil || wmCount > 0 {
		t.Fatalf("crashed first sync should leave no watermark: count=%d err=%v", wmCount, err)
	}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventListed).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Source == models.ListingEventSourceBackfill {
		t.Fatalf("first-check recovery should not stay backfill: %+v", event)
	}
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			(strings.Contains(body, "First seen listed") || strings.Contains(body, "Already listed when monitoring started"))
	})
}

func TestListingAlertPreDeployChecksStaySilent(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, team := listingAlertTestMember(client, false)
	client.Seed("blocklists")
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.86", LastStatus: "listed"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	rc := "127.0.0.2"
	check := models.BlocklistCheck{
		BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when.Add(-48 * time.Hour), ReturnCode: &rc,
	}
	if err := model.CreateRelated(client.Context(), &ip, &check, "checks"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.From(client.Context()).ExecContext(client.Context(), `
		INSERT INTO listing_sync_watermarks (target_type, target_id, blocklist_id, last_synced_check_id, last_synced_at, created_at, updated_at)
		SELECT target_type, target_id, blocklist_id, MAX(id), MAX(checked_at), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM blocklist_checks
		WHERE target_id = ? AND blocklist_id = ?
		GROUP BY target_type, target_id, blocklist_id`, ip.ID, zen.ID); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	emails.AssertNothingSent()
}

func TestCheckBlocklistsNotifyFailureDoesNotFailJob(t *testing.T) {
	client := tests.New(t)
	_, team := listingAlertTestMember(client, false)
	ip, _ := listingAlertTestListed(t, client, team, "203.0.113.85")
	defer withFailingListingAlertSend(t)()
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	_ = actions.NotifyListingEvents(client.Context())
	event, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).WhereNull("notified_at").First(client.Context())
	if err != nil || event.ID == 0 {
		t.Fatalf("notify failure should leave events retryable: %+v err=%v", event, err)
	}
}

func TestListingAlertEmailsMissedSyncBackfill(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := listingAlertTestMember(client, false)
	user = listingAlertTestWithEmail(t, client, user, "missed-sync@example.com")
	client.Seed("blocklists")
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.48", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &listingAlertTestDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	failCtx, endSync := withFailingListingSyncNTimes(t, client.Context(), 1)
	if err := actions.CheckIP(failCtx, &ip); err != nil {
		t.Fatal(err)
	}
	endSync()
	wm, err := model.Query[models.ListingSyncWatermark]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil || wm.LastSyncedCheckID != 0 {
		t.Fatalf("failed sync should record incomplete watermark: %+v err=%v", wm, err)
	}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventListed).
		WhereNull("notified_at").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Source != models.ListingEventSourceRecovered {
		t.Fatalf("source = %q, want recovered after clearing pending", event.Source)
	}
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	emails.AssertSent(func(_ mails.ListingAlertDigest, email *mail.Email) bool {
		body := email.HTML + email.Text
		return email.HasTo(user.Email) &&
			(strings.Contains(body, "First seen listed") || strings.Contains(body, "Already listed when monitoring started"))
	})
}
