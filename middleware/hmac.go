package middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/services"
)

const webhookTolerance = 5 * time.Minute

type HMAC struct{}

func (HMAC) Handle(r *web.Request, next web.Next) *web.Response {
	body, err := rawBody(r)
	if err != nil {
		return web.Fail(err)
	}
	if !signed(services.From(r).WebhookSecret, r, body) {
		return unauthorizedWebhook()
	}
	return next(r)
}

func rawBody(r *web.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	return raw, nil
}

func signed(secret string, r *web.Request, body []byte) bool {
	id := r.Header.Get("webhook-id")
	stamp := r.Header.Get("webhook-timestamp")
	header := r.Header.Get("webhook-signature")
	if id == "" || stamp == "" || header == "" {
		return false
	}
	unix, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return false
	}
	sent := time.Unix(unix, 0)
	now := date.Now(r)
	if now.Sub(sent) > webhookTolerance || sent.After(now.Add(webhookTolerance)) {
		return false
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil || len(key) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id))
	mac.Write([]byte("."))
	mac.Write([]byte(stamp))
	mac.Write([]byte("."))
	mac.Write(body)
	want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	for _, got := range strings.Split(header, " ") {
		if hmac.Equal([]byte(got), []byte(want)) {
			return true
		}
	}
	return false
}
