package actions_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestListingAlertPartialRecipientAbandonedThenDelistAllMonitors(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertEmails = true
		team.ListingAlertScope = models.ListingAlertScopeAll
	})
	userA := client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "all-scope-a@example.com"
	})
	userB := client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "all-scope-b@example.com"
	})
	reloadedTeam, err := model.Find[models.Team](client.Context(), team.ID)
	if err != nil || reloadedTeam.ListingAlertScope != models.ListingAlertScopeAll {
		t.Fatalf("scope=%q err=%v", reloadedTeam.ListingAlertScope, err)
	}

	ip, zen := listingAlertTestListed(t, client, team, "203.0.113.54")
	listed, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventListed).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	failB := withFailingListingAlertSendTo(t, "all-scope-b@example.com")
	maxAttempts := actions.ListingAlertMaxRecipientDeliveryAttemptsForTest()
	for i := 0; i < maxAttempts+2; i++ {
		if err := actions.NotifyListingEvents(client.Context()); err != nil {
			t.Fatal(err)
		}
		bRow, err := model.Query[models.ListingAlertRecipientDelivery]().
			WhereEq("listing_event_id", listed.ID).
			WhereEq("user_id", userB.ID).
			First(client.Context())
		if err == nil && bRow.Attempts >= maxAttempts {
			break
		}
		if i == maxAttempts+1 {
			t.Fatalf("recipient-b should abandon after %d attempts", maxAttempts)
		}
	}
	failB()

	bRow, err := model.Query[models.ListingAlertRecipientDelivery]().
		WhereEq("listing_event_id", listed.ID).
		WhereEq("user_id", userB.ID).
		First(client.Context())
	if err != nil || bRow.SentAt != nil || bRow.Attempts < maxAttempts {
		t.Fatalf("recipient-b abandoned: %+v err=%v", bRow, err)
	}
	aRow, err := model.Query[models.ListingAlertRecipientDelivery]().
		WhereEq("listing_event_id", listed.ID).
		WhereEq("user_id", userA.ID).
		First(client.Context())
	if err != nil || aRow.SentAt == nil {
		t.Fatalf("recipient-a listing delivery: %+v err=%v", aRow, err)
	}
	listingToA := 0
	for _, msg := range emails.Sent[mails.ListingAlertDigest]() {
		if msg.HasTo("all-scope-a@example.com") {
			listingToA++
		}
	}
	if listingToA < 1 {
		t.Fatal("recipient-a must receive the listing digest")
	}
	if listingToA > 0 {
		for _, msg := range emails.Sent[mails.ListingAlertDigest]() {
			if msg.HasTo("all-scope-b@example.com") {
				t.Fatal("recipient-b must not succeed while send is failing")
			}
		}
	}

	cleanDNS := &listingAlertTestDNS{hosts: nil}
	services.From(client.Context()).DNS = cleanDNS
	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	delist, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventDelisted).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(7 * time.Hour)
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}

	delistToA := false
	for _, msg := range emails.Sent[mails.ListingAlertDigest]() {
		if !msg.HasTo("all-scope-a@example.com") {
			continue
		}
		body := strings.ToLower(msg.Subject + msg.HTML + msg.Text)
		if strings.Contains(body, "now clear") || strings.Contains(body, "delist") || strings.Contains(body, "clear") {
			delistToA = true
		}
	}
	if !delistToA {
		t.Fatal("recipient-a must receive confirmed delist / Now clear after abandoned peer")
	}

	delistAfter, err := model.Find[models.ListingEvent](client.Context(), delist.ID)
	if err != nil || delistAfter.DigestSentAt == nil {
		t.Fatalf("delist event must complete: %+v err=%v", delistAfter, err)
	}
}

func TestListingAlertPartialRecipientThenConfirmedDelistEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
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

	ip, zen := listingAlertTestListed(t, client, team, "203.0.113.50")
	cleanDNS := &listingAlertTestDNS{hosts: nil}

	failB := withFailingListingAlertSendTo(t, "recipient-b@example.com")
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	failB()

	services.From(client.Context()).DNS = cleanDNS
	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}

	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if delivery.LastState == models.ListingAlertStateClear {
		t.Fatalf("one clean check must not record clear: %+v", delivery)
	}

	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	delist, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventDelisted).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(7 * time.Hour)
	services.From(client.Context()).DNS = cleanDNS
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}

	gotDelist := map[string]bool{"recipient-a@example.com": false, "recipient-b@example.com": false}
	for _, msg := range emails.Sent[mails.ListingAlertDigest]() {
		for addr := range gotDelist {
			if !msg.HasTo(addr) {
				continue
			}
			body := strings.ToLower(msg.HTML + msg.Text)
			if strings.Contains(body, "delist") {
				gotDelist[addr] = true
			}
		}
	}
	for addr, ok := range gotDelist {
		if !ok {
			t.Fatalf("%s must receive a delist digest", addr)
		}
	}

	delistAfter, err := model.Find[models.ListingEvent](client.Context(), delist.ID)
	if err != nil {
		t.Fatal(err)
	}
	if delistAfter.DigestSentAt == nil {
		t.Fatal("delist must not be marked sent without delivering mail")
	}

}

func TestListingAlertRecipientSentWithoutAggregateStillDelists(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertEmails = true
	})
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "crash-a@example.com"
	})

	ip, zen := listingAlertTestListed(t, client, team, "203.0.113.53")
	listed, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventListed).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	user, err := model.Query[models.User]().WhereEq("email", "crash-a@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.ListingAlertRecipientDelivery{
		ListingEventID: listed.ID,
		UserID:         user.ID,
		SentAt:         &now,
	}); err != nil {
		t.Fatal(err)
	}

	cleanDNS := &listingAlertTestDNS{hosts: nil}
	services.From(client.Context()).DNS = cleanDNS
	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	client.Travel(7 * time.Hour)
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, msg := range emails.Sent[mails.ListingAlertDigest]() {
		if msg.HasTo("crash-a@example.com") && strings.Contains(strings.ToLower(msg.HTML+msg.Text), "delist") {
			found = true
		}
	}
	if !found {
		t.Fatal("confirmed delist must email when listing was announced via recipient row only")
	}
}

func TestListingAlertAllRecipientsFirstSendFailThenConfirmedDelist(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertEmails = true
	})
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "fail1@example.com"
	})
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "fail2@example.com"
	})

	ip, zen := listingAlertTestListed(t, client, team, "203.0.113.52")
	cleanDNS := &listingAlertTestDNS{hosts: nil}

	stopFail := withFailingListingAlertSend(t)
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}
	stopFail()

	services.From(client.Context()).DNS = cleanDNS
	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}

	delivery, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if delivery.LastState == models.ListingAlertStateClear {
		t.Fatalf("one clean check must not record clear: %+v", delivery)
	}

	client.Travel(listingAlertTestScheduleGap)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	delist, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		WhereEq("kind", models.ListingEventDelisted).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Travel(7 * time.Hour)
	if err := actions.NotifyListingEvents(client.Context()); err != nil {
		t.Fatal(err)
	}

	for _, addr := range []string{"fail1@example.com", "fail2@example.com"} {
		found := false
		for _, msg := range emails.Sent[mails.ListingAlertDigest]() {
			if msg.HasTo(addr) && strings.Contains(strings.ToLower(msg.HTML+msg.Text), "delist") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s must receive delist digest", addr)
		}
	}

	delistAfter, err := model.Find[models.ListingEvent](client.Context(), delist.ID)
	if err != nil {
		t.Fatal(err)
	}
	if delistAfter.DigestSentAt == nil {
		t.Fatal("delist must not be marked sent without delivering mail")
	}
}

func TestListingAlertAllRecipientsFailLeavesDeliveryState(t *testing.T) {
	client := tests.New(t)
	team := client.Create(factories.Team, func(team *models.Team) {
		team.ListingAlertEmails = true
	})
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "fail-a@example.com"
	})
	client.Create(factories.User, func(u *models.User) {
		u.CurrentTeamID = &team.ID
		u.Email = "fail-b@example.com"
	})

	ip, zen := listingAlertTestListed(t, client, team, "203.0.113.51")
	prior, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stopFail := withFailingListingAlertSend(t)
	for i := 0; i < actions.ListingAlertMaxRecipientDeliveryAttemptsForTest()+2; i++ {
		_ = actions.NotifyListingEvents(client.Context())
	}
	stopFail()

	after, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if after != prior {
		t.Fatalf("all-send-fail must not upsert delivery state: before=%d after=%d", prior, after)
	}

	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventListed).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.DigestSentAt == nil {
		t.Fatal("event should complete after recipients exhaust attempts")
	}
}
