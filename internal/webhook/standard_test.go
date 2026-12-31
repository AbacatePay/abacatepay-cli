package webhook

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AbacatePay/abacatepay-cli/internal/config"
	"github.com/AbacatePay/abacatepay-cli/internal/crypto"

	"github.com/go-resty/resty/v2"
)

const relayed = `{"event":"transparent.completed","apiVersion":2,"devMode":true,"data":{"transparent":{"id":"char_1","amount":1000}}}`

func forwardOnce(t *testing.T, key []byte) (http.Header, []byte) {
	t.Helper()

	var headers http.Header
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		headers = r.Header.Clone()
		body, _ = io.ReadAll(r.Body)
	}))
	defer server.Close()

	listener := NewListener(&config.Config{}, resty.New(), server.URL, "", slog.New(slog.DiscardHandler))
	listener.StandardKey = key
	listener.Emit = func(Event) {}

	if err := listener.forward(context.Background(), []byte(relayed), "transparent.completed"); err != nil {
		t.Fatalf("forward: %v", err)
	}

	return headers, body
}

func TestForward_StandardWebhooks(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	headers, body := forwardOnce(t, key)

	want := crypto.SignStandardWebhook(key, headers.Get("webhook-id"), headers.Get("webhook-timestamp"), body)
	if got := headers.Get("webhook-signature"); got != want {
		t.Errorf("webhook-signature = %q, want %q", got, want)
	}
	if headers.Get("webhook-id") == "" {
		t.Error("missing webhook-id")
	}
	if got := headers.Get("X-Webhook-Signature"); got != "" {
		t.Errorf("legacy signature sent: %q", got)
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("body: %v", err)
	}
	if payload["type"] != "transparent.completed" {
		t.Errorf("type = %v", payload["type"])
	}
	if _, ok := payload["event"]; ok {
		t.Error("body still carries event")
	}
	if payload["timestamp"] == nil || payload["data"] == nil {
		t.Errorf("incomplete body: %s", body)
	}
}

func TestForward_LegacyByDefault(t *testing.T) {
	headers, body := forwardOnce(t, nil)

	if string(body) != relayed {
		t.Errorf("body changed: %s", body)
	}
	if got, want := headers.Get("X-Webhook-Signature"), crypto.SignWebhookPayload(body); got != want {
		t.Errorf("X-Webhook-Signature = %q, want %q", got, want)
	}
	if got := headers.Get("webhook-signature"); got != "" {
		t.Errorf("standard signature sent: %q", got)
	}
}

func TestStandardDelivery_MovesIDToHeader(t *testing.T) {
	body, headers, err := standardDelivery([]byte(`{"id":"log_1","event":"x"}`), []byte("k"), time.Unix(1_800_000_000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if headers["webhook-id"] != "log_1" || headers["webhook-timestamp"] != "1800000000" {
		t.Errorf("headers = %v", headers)
	}
	if got, want := string(body), `{"timestamp":"2027-01-15T08:00:00.000Z","type":"x"}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}
