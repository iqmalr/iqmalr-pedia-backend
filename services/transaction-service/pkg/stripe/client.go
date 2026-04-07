// Package stripegw wraps Stripe SDK (package name avoids clash with github.com/stripe/stripe-go/v78/stripe).
package stripegw

import stripego "github.com/stripe/stripe-go/v78"

// Client holds Stripe configuration and verifies webhooks.
type Client struct {
	secretKey     string
	webhookSecret string
}

// NewClient sets the global Stripe API key and returns a client.
func NewClient(secretKey, webhookSecret string) *Client {
	stripego.Key = secretKey
	return &Client{secretKey: secretKey, webhookSecret: webhookSecret}
}

// WebhookSecret returns the configured signing secret for Stripe webhooks.
func (c *Client) WebhookSecret() string {
	return c.webhookSecret
}
