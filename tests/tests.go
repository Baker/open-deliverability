package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":                    "testing",
			"APP_DEBUG":                  "true",
			"DATABASE_URL":               "sqlite::memory:",
			"BCRYPT_ROUNDS":              "4",
			"BROADCAST_CONNECTION":       "discard",
			"CACHE_STORE":                "memory",
			"FEATURE_STORE":              "memory",
			"INERTIA_SSR":                "false",
			"MAIL_MAILER":                "log",
			"OTEL_SDK_DISABLED":          "true",
			"QUEUE_CONNECTION":           "sync",
			"SEED_TRIGGER_DOMAIN":        "seed.test",
			"SEED_POLL_DEADLINE_MINUTES": "30",
			"WEBHOOK_USER":               "inbound",
			"WEBHOOK_PASS":               "secret",
			"WEBHOOK_SECRET":             "whsec_MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
			"API_KEY":                    "test-api-key",
			"SEARCH_ENGINE":              "database",
			"SESSION_DRIVER":             "memory",
			"SMS_SENDER":                 "log",
			"WORKFLOW_STORE":             "memory",
			"OPENAPI_DOCS":               "false",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
