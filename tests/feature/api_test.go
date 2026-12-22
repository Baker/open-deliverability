package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/services"
	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").
		AssertUnauthorized().
		AssertHeader("WWW-Authenticate", `Bearer realm="api"`)
	client.WithToken("test-api-key").GetJSON("/api/version").
		AssertOK().
		AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestTheAPIKeyMustBeABearerToken(t *testing.T) {
	client := tests.New(t)

	client.WithToken("wrong-api-key").GetJSON("/api/version").
		AssertUnauthorized().
		AssertHeader("WWW-Authenticate", `Bearer realm="api", error="invalid_token"`)
	client.WithHeader("Authorization", "Basic dGVzdC1hcGkta2V5").GetJSON("/api/version").
		AssertUnauthorized().
		AssertHeader("WWW-Authenticate", `Bearer realm="api", error="invalid_token"`)
	client.WithHeader("Authorization", "bearer test-api-key").GetJSON("/api/version").AssertOK()
	client.WithHeader("Authorization", "Bearer  test-api-key").GetJSON("/api/version").AssertOK()
	client.GetJSON("/api/version?access_token=test-api-key").
		AssertUnauthorized().
		AssertHeader("WWW-Authenticate", `Bearer realm="api"`)

	services.From(client.Context()).APIKey = ""
	client.WithToken("test-api-key").GetJSON("/api/version").AssertUnauthorized()
	client.GetJSON("/api/version").AssertUnauthorized()
}
