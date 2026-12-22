package services

import (
	"testing"
	"time"

	"go.laravel.com/config"
)

func TestNewUsesDefaultsWhenTheDeadlineIsMissing(t *testing.T) {
	got := New(config.NewEnv(map[string]string{"SEED_POLL_DEADLINE_MINUTES": "0"}), nil)
	if got.PollFor != 30*time.Minute {
		t.Fatalf("poll window = %s", got.PollFor)
	}
	if got.SeedTriggerDomain != "seed.example.com" {
		t.Fatalf("domain = %s", got.SeedTriggerDomain)
	}
	custom := New(config.NewEnv(map[string]string{
		"SEED_POLL_DEADLINE_MINUTES": "15",
		"SEED_TRIGGER_DOMAIN":        "seed.example.com",
		"WEBHOOK_USER":               "inbound",
		"WEBHOOK_PASS":               "secret",
		"WEBHOOK_SECRET":             "whsec_MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
		"API_KEY":                    "test-api-key",
	}), nil)
	if custom.PollFor != 15*time.Minute || custom.WebhookUser != "inbound" || custom.WebhookPassword != "secret" || custom.WebhookSecret != "whsec_MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=" || custom.APIKey != "test-api-key" {
		t.Fatalf("custom = %+v", custom)
	}
}
