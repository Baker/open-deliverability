package middleware

import (
	"strings"
	"testing"

	"go.laravel.com/web"
)

func TestDocsCopyPutsPlainTextCopyAheadOfScalar(t *testing.T) {
	page := `<script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.87.0/dist/browser/standalone.js"></script>`
	res := (DocsCopy{}).Handle(request("/api/docs"), func(*web.Request) *web.Response {
		return &web.Response{Body: []byte(page)}
	})
	body := string(res.Body)
	script := strings.Index(body, "stopImmediatePropagation")
	scalar := strings.Index(body, "cdn.jsdelivr.net/npm/@scalar/api-reference")
	if script < 0 || scalar < 0 || script > scalar {
		t.Fatalf("script = %d scalar = %d\n%s", script, scalar, body)
	}
}

func TestDocsCopyLeavesOtherPagesAlone(t *testing.T) {
	page := `<script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.87.0/dist/browser/standalone.js"></script>`
	res := (DocsCopy{}).Handle(request("/login"), func(*web.Request) *web.Response {
		return &web.Response{Body: []byte(page)}
	})
	if string(res.Body) != page {
		t.Fatalf("body = %s", res.Body)
	}

	other := (DocsCopy{}).Handle(request("/api/docs"), func(*web.Request) *web.Response {
		return &web.Response{Body: []byte("<p>docs</p>")}
	})
	if string(other.Body) != "<p>docs</p>" {
		t.Fatalf("body = %s", other.Body)
	}
}
