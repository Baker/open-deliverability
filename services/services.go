package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/dnsbl"
	"app/mailboxes"
)

type Services struct {
	DNS               dnsbl.Resolver
	DNSRecords        dnsbl.RecordLookup
	Mailboxes         mailboxes.Reader
	WebhookUser       string
	WebhookPassword   string
	SeedTriggerDomain string
	PollFor           time.Duration
}

func New(env *config.Env, app *laravel.App) Services {
	minutes := env.Int("SEED_POLL_DEADLINE_MINUTES", 30)
	if minutes <= 0 {
		minutes = 30
	}

	return Services{
		DNS:               dnsbl.Net{},
		DNSRecords:        dnsbl.RecordNet{},
		Mailboxes:         mailboxes.IMAP{},
		WebhookUser:       env.String("WEBHOOK_USER", ""),
		WebhookPassword:   env.String("WEBHOOK_PASS", ""),
		SeedTriggerDomain: env.String("SEED_TRIGGER_DOMAIN", "seed.example.com"),
		PollFor:           time.Duration(minutes) * time.Minute,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
