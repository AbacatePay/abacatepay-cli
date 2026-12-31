package webhook

import (
	"crypto/rand"
	"encoding/json"
	"strconv"
	"time"

	"github.com/AbacatePay/abacatepay-cli/internal/crypto"
)

// standardDelivery turns a relayed event into the Standard Webhooks delivery
// AbacatePay sends to webhooks created from 2027-03-01: the event name goes in
// "type", the body carries no "id" (it is the webhook-id header) and the
// signature is keyed with the webhook's own secret.
func standardDelivery(message, key []byte, now time.Time) (body []byte, headers map[string]string, err error) {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(message, &payload); err != nil {
		return nil, nil, err
	}

	id := stringValue(payload["id"])
	if id == "" {
		id = "log_" + rand.Text()
	}

	if event, ok := payload["event"]; ok {
		payload["type"] = event
	}
	delete(payload, "event")
	delete(payload, "id")

	payload["timestamp"], err = json.Marshal(now.UTC().Format("2006-01-02T15:04:05.000Z"))
	if err != nil {
		return nil, nil, err
	}

	body, err = json.Marshal(payload)
	if err != nil {
		return nil, nil, err
	}

	timestamp := strconv.FormatInt(now.Unix(), 10)

	return body, map[string]string{
		"webhook-id":        id,
		"webhook-timestamp": timestamp,
		"webhook-signature": crypto.SignStandardWebhook(key, id, timestamp, body),
	}, nil
}
