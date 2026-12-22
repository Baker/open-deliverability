package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/tests"
)

var webhookSecret = "whsec_" + base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

func TestTheWebhookAcceptsASignedBody(t *testing.T) {
	client, address := webhookClient(t)
	client.Freeze()

	body := signedPayload(t, address, "<signed@example.com>")
	id := "msg_signed"
	stamp := client.Now()
	signature := signWebhook(id, webhookSecret, stamp, body)
	signedWebhook(client, id, stamp, "v1,AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= "+signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertNoContent()
	client.AssertDatabaseHas("seed_tests", db.Values{"message_id": "<signed@example.com>"})
}

func TestTheWebhookRejectsABadSignature(t *testing.T) {
	client, address := webhookClient(t)
	client.Freeze()

	body := signedPayload(t, address, "<badsig@example.com>")
	id := "msg_badsig"
	stamp := client.Now()
	signature := signWebhook(id, webhookSecret, stamp, body)

	signedWebhook(client, id, stamp, signWebhook(id, "whsec_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", stamp, body)).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized().
		AssertHeader("WWW-Authenticate", `Basic realm="inbound-parse"`)
	signedWebhook(client, "msg_other", stamp, signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	signedWebhook(client, id, stamp, signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", append(body, ' ')).
		AssertUnauthorized()
	signedWebhook(client, id, stamp.Add(time.Second), signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	signedWebhook(client, id, stamp, strings.TrimPrefix(signature, "v1,")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	signedWebhook(client, id, stamp, "v2a,"+strings.TrimPrefix(signature, "v1,")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.AssertDatabaseMissing("seed_tests", db.Values{"message_id": "<badsig@example.com>"})
}

func TestTheWebhookRejectsATimestampOutsideFiveMinutes(t *testing.T) {
	client, address := webhookClient(t)
	client.FreezeSecond()

	body := signedPayload(t, address, "<skew@example.com>")
	id := "msg_skew"
	now := client.Now()

	signedWebhook(client, id, now.Add(-5*time.Minute), signWebhook(id, webhookSecret, now.Add(-5*time.Minute), body)).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertNoContent()

	body = signedPayload(t, address, "<stale@example.com>")
	signedWebhook(client, id, now.Add(-5*time.Minute-time.Second), signWebhook(id, webhookSecret, now.Add(-5*time.Minute-time.Second), body)).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	signedWebhook(client, id, now.Add(5*time.Minute), signWebhook(id, webhookSecret, now.Add(5*time.Minute), body)).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertNoContent()
	body = signedPayload(t, address, "<future@example.com>")
	signedWebhook(client, id, now.Add(5*time.Minute+time.Second), signWebhook(id, webhookSecret, now.Add(5*time.Minute+time.Second), body)).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
}

func TestTheWebhookRequiresEveryStandardWebhooksHeader(t *testing.T) {
	client, address := webhookClient(t)
	client.Freeze()

	body := signedPayload(t, address, "<headers@example.com>")
	id := "msg_headers"
	stamp := client.Now()
	signature := signWebhook(id, webhookSecret, stamp, body)

	client.WithHeader("webhook-signature", signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.WithHeader("webhook-id", id).
		WithHeader("webhook-signature", signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.WithHeader("webhook-id", id).
		WithHeader("webhook-timestamp", strconv.FormatInt(stamp.Unix(), 10)).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.WithHeader("webhook-id", id).
		WithHeader("webhook-timestamp", "soon").
		WithHeader("webhook-signature", signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
}

func TestASignedWebhookStillValidatesThePayload(t *testing.T) {
	client, _ := webhookClient(t)
	client.Freeze()

	body := []byte(`{"to":[{"Name":"","Address":"trigger@seed.test"}]}`)
	id := "msg_invalid"
	stamp := client.Now()
	signedWebhook(client, id, stamp, signWebhook(id, webhookSecret, stamp, body)).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertInvalid("message_id")
}

func TestASignatureHeaderIgnoresValidBasicAuth(t *testing.T) {
	client, address := webhookClient(t)
	body := signedPayload(t, address, "<mixed@example.com>")

	webhook(client).
		WithHeader("webhook-signature", "v1,AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=").
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.WithToken("test-api-key").
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
}

func TestTheWebhookRejectsASecretThatIsNotStandardWebhooks(t *testing.T) {
	client, address := webhookClient(t)
	client.Freeze()

	body := signedPayload(t, address, "<secret@example.com>")
	id := "msg_secret"
	stamp := client.Now()
	signature := signWebhook(id, webhookSecret, stamp, body)

	services.From(client.Context()).WebhookSecret = "not-a-standard-secret"
	signedWebhook(client, id, stamp, signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	services.From(client.Context()).WebhookSecret = "whsec_"
	signedWebhook(client, id, stamp, signature).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
}

func TestTheWebhookAcceptsBasicAuth(t *testing.T) {
	client, address := webhookClient(t)
	body := signedPayload(t, address, "<basic@example.com>")

	client.PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized().
		AssertHeader("WWW-Authenticate", `Basic realm="inbound-parse"`)
	client.WithHeader("Authorization", "Basic "+basic("inbound:wrong")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.WithHeader("Authorization", "Basic "+basic("wrong:secret")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.WithHeader("Authorization", "Basic not-base64").
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
	client.WithHeader("Authorization", "basic "+basic("inbound:secret")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertNoContent()
}

func TestBasicAuthKeepsAColonInThePassword(t *testing.T) {
	client, address := webhookClient(t)
	cfg := services.From(client.Context())
	cfg.WebhookUser = "inbound"
	cfg.WebhookPassword = "sec:ret"
	body := signedPayload(t, address, "<colon@example.com>")

	client.WithHeader("Authorization", "Basic "+basic("inbound:sec:ret")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertNoContent()
	client.WithHeader("Authorization", "Basic "+basic("inbound:sec")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertUnauthorized()
}

func TestBasicAuthAcceptsUTF8Credentials(t *testing.T) {
	client, address := webhookClient(t)
	cfg := services.From(client.Context())
	cfg.WebhookUser = "entrée"
	cfg.WebhookPassword = "päss:word"
	body := signedPayload(t, address, "<utf8@example.com>")

	client.WithHeader("Authorization", "Basic "+basic("entrée:päss:word")).
		PostBody("/api/webhooks/inbound-parse", "application/json", body).
		AssertNoContent()
}

func webhookClient(t *testing.T) (*laraveltest.Client, string) {
	t.Helper()
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "trigger@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	return client, address.Address
}

func signedPayload(t *testing.T, address, messageID string) []byte {
	t.Helper()
	body, err := json.Marshal(seedPayload(address, messageID, "Signed"))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func signedWebhook(client *laraveltest.Client, id string, stamp time.Time, signature string) *laraveltest.Client {
	return client.
		WithHeader("webhook-id", id).
		WithHeader("webhook-timestamp", strconv.FormatInt(stamp.Unix(), 10)).
		WithHeader("webhook-signature", signature)
}

func signWebhook(id, secret string, stamp time.Time, body []byte) string {
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil {
		panic(err)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + strconv.FormatInt(stamp.Unix(), 10) + "."))
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
