package feature_test

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/emmajiugo/laravel-go-openapi/generate"

	"app/tests"
)

func TestTheAPIDocsAreOffByDefault(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/docs").AssertNotFound()
	client.Get("/api/docs/openapi.json").AssertNotFound()
}

func TestTheAPIDocsServeTheDocumentWhenEnabled(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"OPENAPI_DOCS": "true"}))

	client.Get("/api/docs").AssertOK().
		AssertSee("<title>Open Deliverability</title>").
		AssertSee("stopImmediatePropagation").
		AssertSee("Scalar.createApiReference")
	client.Get("/login").AssertOK().AssertDontSee("clipboard.writeText")
	client.GetJSON("/api/docs/openapi.json").AssertOK().
		AssertJSONPath("info.title", "Open Deliverability").
		AssertJSONPath("paths./api/version.get.operationId", "version").
		AssertJSONPath("paths./api/webhooks/inbound-parse.post.operationId", "webhooks.inbound-parse").
		AssertJSONMissingPath("paths./login").
		AssertJSONMissingPath("paths./dashboard")
}

func TestTheOpenAPIDocumentIsCurrent(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the application to list its routes")
	}

	t.Setenv("APP_ENV", "testing")
	t.Setenv("APP_DEBUG", "true")
	t.Setenv("DATABASE_URL", "sqlite::memory:")
	t.Setenv("CACHE_STORE", "memory")
	t.Setenv("SESSION_DRIVER", "memory")
	t.Setenv("QUEUE_CONNECTION", "sync")
	t.Setenv("OPENAPI_DOCS", "false")
	t.Setenv("SEED_TRIGGER_DOMAIN", "seed.test")
	t.Setenv("WEBHOOK_USER", "inbound")
	t.Setenv("WEBHOOK_PASS", "secret")
	t.Setenv("WEBHOOK_SECRET", "webhook-secret")
	t.Setenv("API_KEY", "test-api-key")

	routes, err := generate.LoadRoutes(t.Context(), "../..")
	if err != nil {
		t.Fatal(err)
	}
	routes = slices.DeleteFunc(routes, func(r generate.Route) bool {
		return r.URI != "/api" && !strings.HasPrefix(r.URI, "/api/")
	})
	doc, err := generate.Generate(generate.Config{
		Dir:     "../..",
		Title:   "Open Deliverability",
		Version: "1.0.0",
	}, routes)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	served, err := os.ReadFile("../../routes/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(append(generated, '\n'), served) {
		t.Error("routes/openapi.json is out of date: run go tool openapi -title \"Open Deliverability\" -out routes/openapi.json")
	}
}
