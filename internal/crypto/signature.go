package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

// PublicWebhookKey is AbacatePay's public webhook-signing key, documented at
// https://docs.abacatepay.com/pages/webhooks/security#2-assinatura-hmac.
// It is fixed and intentionally not configurable: every webhook AbacatePay
// relays is signed with this exact key, so verification code written
// against the public docs works unmodified against events forwarded by
// this CLI.
const PublicWebhookKey = "t9dXRhHHo3yDEj5pVDYz0frf7q6bMKyMRmxxCPIPp3RCplBfXRxqlC6ZpiWmOqj4L63qEaeUOtrCI8P0VMUgo6iIga2ri9ogaHFs0WIIywSMg0q7RmBfybe1E5XJcfC4IW3alNqym0tXoAKkzvfEjZxV6bE0oG2zJrNNYmUCKZyV0KZ3JS8Votf9EAWWYdiDkMkpbMdPggfh1EqHlVkMiTady6jOR3hyzGEHrIz2Ret0xHKMbiqkr9HS1JhNHDX9"

// SignWebhookPayload computes the signature AbacatePay uses for webhook
// delivery: HMAC-SHA256 over the raw body, base64-encoded.
func SignWebhookPayload(body []byte) string {
	h := hmac.New(sha256.New, []byte(PublicWebhookKey))
	h.Write(body)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

const whsecPrefix = "whsec_"

// StandardWebhookKey returns the HMAC key of a Standard Webhooks secret: after
// whsec_ it is base64, otherwise the secret's own bytes are the key.
func StandardWebhookKey(secret string) ([]byte, error) {
	encoded, ok := strings.CutPrefix(secret, whsecPrefix)
	if !ok {
		return []byte(secret), nil
	}

	key, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(encoded, "="))
	if err != nil || len(key) == 0 {
		return nil, errors.New("invalid webhook secret: what follows whsec_ must be base64")
	}

	return key, nil
}

// SignStandardWebhook computes the webhook-signature header of a Standard
// Webhooks delivery (https://www.standardwebhooks.com).
func SignStandardWebhook(key []byte, id, timestamp string, body []byte) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(id + "." + timestamp + "."))
	h.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(h.Sum(nil))
}
