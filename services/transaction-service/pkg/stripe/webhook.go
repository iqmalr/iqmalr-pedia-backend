package stripegw

import (
	"encoding/json"
	"fmt"
	"strings"

	stripego "github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/webhook"
)

// VerifyWebhook validates the Stripe-Signature header and returns the event.
func (c *Client) VerifyWebhook(payload []byte, signature string) (stripego.Event, error) {
	if strings.TrimSpace(c.webhookSecret) == "" {
		return stripego.Event{}, fmt.Errorf("webhook secret not configured")
	}
	return webhook.ConstructEvent(payload, signature, c.webhookSecret)
}

// ParseWebhookEvent extracts order id, normalized payment status, and PaymentIntent id when present.
func ParseWebhookEvent(event stripego.Event) (orderID string, status string, providerPaymentID string, err error) {
	switch event.Type {
	case "payment_intent.succeeded":
		status = "paid"
	case "payment_intent.payment_failed":
		status = "failed"
	case "payment_intent.canceled":
		status = "failed"
	default:
		return "", "", "", fmt.Errorf("unsupported event type: %s", event.Type)
	}

	var pi stripego.PaymentIntent
	if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
		return "", "", "", err
	}
	providerPaymentID = pi.ID
	if pi.Metadata != nil {
		orderID = strings.TrimSpace(pi.Metadata["order_id"])
	}
	if orderID == "" {
		return "", "", providerPaymentID, fmt.Errorf("missing order_id in payment intent metadata")
	}
	return orderID, status, providerPaymentID, nil
}
