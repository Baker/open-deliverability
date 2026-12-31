package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestListingAlertReclaimsStaleClaimAfterCrash(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "stale-claim@example.com")
	ip, _ := listingListed(t, client, team, "203.0.113.91")

	event, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).WhereNull("notified_at").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stale := date.Now(client.Context()).Add(-20 * time.Minute)
	if _, err := db.Table("listing_events").WhereEq("id", event.ID).Update(client.Context(), db.Values{
		"notified_at": stale, "digest_sent_at": nil,
	}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
	reloaded, err := model.Find[models.ListingEvent](client.Context(), event.ID)
	if err != nil || reloaded.DigestSentAt == nil {
		t.Fatalf("stale claim should complete digest: %+v err=%v", reloaded, err)
	}
}
