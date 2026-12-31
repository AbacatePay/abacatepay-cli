package crypto

import "testing"

func TestSignWebhookPayload_MatchesKnownVector(t *testing.T) {
	body := []byte(`{"event":"billing.paid","data":{"id":"test"}}`)
	got := SignWebhookPayload(body)
	want := "+2VQ4f40+Ffmkpzlb4WFb0rcp3PDG2kSUWdEmWOVzDU="
	if got != want {
		t.Fatalf("signature mismatch: got %q, want %q", got, want)
	}
}

func TestStandardWebhookKey(t *testing.T) {
	for secret, want := range map[string]string{
		"whsec_a2V5":           "key",
		"whsec_a2V5MQ==":       "key1",
		"texto-puro-com-hifen": "texto-puro-com-hifen",
	} {
		got, err := StandardWebhookKey(secret)
		if err != nil || string(got) != want {
			t.Errorf("StandardWebhookKey(%q) = %q, %v; want %q", secret, got, err, want)
		}
	}

	for _, secret := range []string{"whsec_", "whsec_não é base64"} {
		if _, err := StandardWebhookKey(secret); err == nil {
			t.Errorf("StandardWebhookKey(%q): expected an error", secret)
		}
	}
}
