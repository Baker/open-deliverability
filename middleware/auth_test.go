package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"
)

func TestSameRejectsAnEmptyOrDifferentSecret(t *testing.T) {
	if same("secret", "") || same("secret", "Secret") || same("short", "longer") {
		t.Fatal("same accepted a missing or different secret")
	}
	if !same("secret", "secret") {
		t.Fatal("same rejected a matching secret")
	}
}

func TestRawBodyLeavesTheBytesReadable(t *testing.T) {
	req := &web.Request{Request: httptest.NewRequest(http.MethodPost, "/api/webhooks/inbound-parse", bytes.NewReader([]byte(`{"ok":true}`)))}
	got, err := rawBody(req)
	if err != nil {
		t.Fatal(err)
	}
	again, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"ok":true}` || string(again) != `{"ok":true}` {
		t.Fatalf("body = %q then %q", got, again)
	}
}

func TestRawBodyTreatsAMissingBodyAsEmpty(t *testing.T) {
	got, err := rawBody(&web.Request{Request: httptest.NewRequest(http.MethodPost, "/", nil)})
	if err != nil || len(got) != 0 {
		t.Fatalf("body = %q err = %v", got, err)
	}
}
