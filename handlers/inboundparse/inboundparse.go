package inboundparse

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
)

type mailAddress struct {
	Name    string `json:"Name"`
	Address string `json:"Address"`
}

type Payload struct {
	Timestamp             time.Time           `json:"timestamp"`
	From                  []mailAddress       `json:"from"`
	To                    []mailAddress       `json:"to"`
	Subject               string              `json:"subject"`
	MessageID             string              `json:"message_id"`
	Headers               map[string][]string `json:"headers"`
	TextBody              string              `json:"text_body"`
	HTMLBody              string              `json:"html_body"`
	EnrichedTextBody      string              `json:"enriched_text_body"`
	Attachments           json.RawMessage     `json:"attachments"`
	InlineFiles           json.RawMessage     `json:"inline_files"`
	AuthenticationResults map[string]any      `json:"authentication_results"`
}

func (f *Payload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MessageID, rule.Required, rule.Max(998)),
		rule.Field(&f.To, rule.Required, rule.Max(50)),
		rule.Field(&f.From, rule.Max(20)),
		rule.Field(&f.Subject, rule.Max(998)),
		rule.Field(&f.TextBody, rule.Max(20000)),
		rule.Field(&f.HTMLBody, rule.Max(2000000)),
		rule.Field(&f.Headers, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Payload]()
	if err != nil {
		return web.Fail(err)
	}

	recipients := make([]string, 0, len(form.To))
	for _, address := range form.To {
		recipients = append(recipients, address.Address)
	}
	from := ""
	if len(form.From) > 0 {
		from = form.From[0].Address
	}

	test, placements, _, err := actions.OpenSeedTest(r, actions.InboundMessage{
		From:                  from,
		To:                    recipients,
		Subject:               form.Subject,
		MessageID:             strings.TrimSpace(form.MessageID),
		ReceivedAt:            form.Timestamp,
		Headers:               form.Headers,
		AuthenticationResults: form.AuthenticationResults,
		TextBody:              form.TextBody,
		HTMLBody:              form.HTMLBody,
	})
	if errors.Is(err, actions.ErrSeedTestLimit) {
		return web.Abort(http.StatusTooManyRequests)
	}
	if err != nil {
		return web.Fail(err)
	}
	if actions.ShouldEnqueueSeedLinkBlocklist(&test) {
		if _, err := queue.Dispatch(r, jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}); err != nil {
			return web.Fail(err)
		}
	}
	if actions.ShouldEnqueueSeedSendingFCrDNS(&test) {
		if _, err := queue.Dispatch(r, jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}); err != nil {
			return web.Fail(err)
		}
	}
	for _, placement := range placements {
		if placement.Status != "pending" {
			continue
		}
		if _, err := queue.Dispatch(r, jobs.PollSeedPlacement{Placement: placement}); err != nil {
			return web.Fail(err)
		}
	}
	return web.NoContent()
}
