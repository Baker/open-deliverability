package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/tests"
)

func TestTheVersionRouteIsThrottled(t *testing.T) {
	client := tests.New(t).WithToken("test-api-key")
	client.Freeze()

	for range 60 {
		client.GetJSON("/api/version").AssertOK()
	}
	client.GetJSON("/api/version").
		AssertTooManyRequests().
		AssertHeader("Content-Type", "application/json").
		AssertHeader("Cache-Control", "no-store").
		AssertHeader("Retry-After", "1").
		AssertHeader("X-RateLimit-Limit", "60").
		AssertHeader("X-RateLimit-Remaining", "0").
		AssertJSONPath("message", "This client has reached its limit of 60 requests. Retry after 1 second.")

	client.WithIP("203.0.113.7").WithToken("test-api-key").GetJSON("/api/version").AssertOK()

	client.Travel(2 * time.Minute)
	client.GetJSON("/api/version").AssertOK()
}

func TestUnauthenticatedVersionRequestsCountTowardTheLimit(t *testing.T) {
	client := tests.New(t)
	client.Freeze()

	for range 60 {
		client.GetJSON("/api/version").AssertUnauthorized()
	}
	client.GetJSON("/api/version").
		AssertTooManyRequests().
		AssertHeader("Cache-Control", "no-store").
		AssertHeader("Retry-After", "1")
}

func TestTheWebhookHasItsOwnRateLimit(t *testing.T) {
	client := tests.New(t).WithToken("test-api-key")
	client.Freeze()

	for range 60 {
		client.GetJSON("/api/version").AssertOK()
	}
	client.GetJSON("/api/version").AssertTooManyRequests()

	webhook(client).PostJSON("/api/webhooks/inbound-parse", map[string]any{
		"to":         []map[string]string{{"Name": "", "Address": "nobody@seed.test"}},
		"message_id": "<rate@example.com>",
	}).AssertNoContent()

	for range 599 {
		client.PostJSON("/api/webhooks/inbound-parse", map[string]any{}).AssertUnauthorized()
	}
	client.PostJSON("/api/webhooks/inbound-parse", map[string]any{}).
		AssertTooManyRequests().
		AssertHeader("Content-Type", "application/json").
		AssertHeader("Cache-Control", "no-store").
		AssertHeader("Retry-After", "1").
		AssertHeader("X-RateLimit-Limit", "600").
		AssertHeader("X-RateLimit-Remaining", "0").
		AssertJSONPath("message", "This client has reached its limit of 600 requests. Retry after 1 second.")
}

func TestAGuestPageIsThrottledWithTheErrorPage(t *testing.T) {
	client := tests.New(t)
	client.Freeze()

	for range 60 {
		client.Get("/login").AssertOK()
	}
	client.Get("/login").
		AssertTooManyRequests().
		AssertHeader("Cache-Control", "no-store").
		AssertHeader("X-RateLimit-Limit", "60").
		AssertInertia("Error").
		AssertSee("429")

	client.Get("/register").AssertOK().AssertHeader("X-RateLimit-Remaining", "59")
}

func TestLoginPostsHaveTheirOwnRateLimit(t *testing.T) {
	client := tests.New(t)
	client.Freeze()

	for range 10 {
		client.Post("/login", url.Values{
			"email":    {"ada@example.com"},
			"password": {"wrong-password"},
		}).AssertInvalid("email")
	}
	client.Post("/login", url.Values{
		"email":    {"ada@example.com"},
		"password": {"wrong-password"},
	}).
		AssertTooManyRequests().
		AssertHeader("X-RateLimit-Limit", "10").
		AssertInertia("Error")
}

func TestRegisterPostsHaveTheirOwnRateLimit(t *testing.T) {
	client := tests.New(t)
	client.Freeze()

	for range 5 {
		client.Post("/register", url.Values{
			"name":                  {"Ada Lovelace"},
			"email":                 {"not-an-email"},
			"password":              {"short"},
			"password_confirmation": {"different"},
		}).AssertInvalid("email", "password")
	}
	client.Post("/register", url.Values{
		"name":                  {"Ada Lovelace"},
		"email":                 {"ada@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).
		AssertTooManyRequests().
		AssertHeader("X-RateLimit-Limit", "5").
		AssertHeader("Retry-After", "12").
		AssertInertia("Error")

	client.Travel(12 * time.Second)
	client.Post("/register", nil).AssertInvalid("email")
	client.Post("/register", nil).AssertTooManyRequests()
}

func TestCheckNowAndCSVExportHaveIndependentSmallLimits(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	user, team := member(client, false)
	services.From(client.Context()).DNS = mapDNS{}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	signedIn := client.ActingAs(&user)
	signedIn.Freeze()

	for range 10 {
		signedIn.Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).
			AssertRedirect("/monitored-ips/" + itoa(ip.ID))
	}
	signedIn.WithIP("203.0.113.7").Post("/monitored-ips/"+itoa(ip.ID+1)+"/checks", nil).
		AssertTooManyRequests().
		AssertHeader("X-RateLimit-Limit", "10").
		AssertInertia("Error")

	signedIn.Get("/seed-list.csv").AssertOK().
		AssertHeader("X-RateLimit-Limit", "10").
		AssertHeader("X-RateLimit-Remaining", "9")
	other, _ := member(client, false)
	client.NewBrowser().ActingAs(&other).Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).
		AssertNotFound().AssertHeader("X-RateLimit-Remaining", "9")
}

func TestTheAPIDocsAreThrottledWhenEnabled(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"OPENAPI_DOCS": "true"}))
	client.Freeze()

	for range 60 {
		client.Get("/api/docs").AssertOK()
	}
	client.Get("/api/docs").
		AssertTooManyRequests().
		AssertHeader("X-RateLimit-Limit", "60")

	client.GetJSON("/api/docs/openapi.json").AssertOK().AssertHeader("X-RateLimit-Remaining", "59")
	client.WithToken("test-api-key").GetJSON("/api/version").AssertOK().AssertHeader("X-RateLimit-Remaining", "59")
}
