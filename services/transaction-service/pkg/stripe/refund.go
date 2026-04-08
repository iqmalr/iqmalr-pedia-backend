package stripegw

import (
	"fmt"
	"strings"

	stripego "github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/refund"
)

// RefundResult holds normalised output from creating a Stripe Refund.
type RefundResult struct {
	// RefundID is the Stripe refund object id (re_xxx).
	RefundID string
	// Status mirrors the Stripe refund status (succeeded, pending, failed).
	Status string
}

// CreateRefund issues a partial or full refund against a Stripe PaymentIntent.
//
//   - paymentIntentID: the pi_xxx obtained when the original payment was authorised.
//   - amountIDR:       amount to refund in smallest IDR unit (i.e. integer rupiah).
//   - reason:          human-readable reason; stored as metadata on the Stripe refund.
//   - orderID:         stored in metadata for traceability.
func (c *Client) CreateRefund(paymentIntentID, orderID string, amountIDR int64, reason string) (*RefundResult, error) {
	if strings.TrimSpace(c.secretKey) == "" {
		return nil, fmt.Errorf("stripe secret key not configured")
	}
	if strings.TrimSpace(paymentIntentID) == "" {
		return nil, fmt.Errorf("paymentIntentID is required for refund")
	}

	params := &stripego.RefundParams{
		PaymentIntent: stripego.String(paymentIntentID),
		Amount:        stripego.Int64(amountIDR),
		Metadata: map[string]string{
			"order_id": orderID,
			"reason":   reason,
		},
	}

	r, err := refund.New(params)
	if err != nil {
		return nil, fmt.Errorf("stripe refund: %w", err)
	}

	return &RefundResult{
		RefundID: r.ID,
		Status:   string(r.Status),
	}, nil
}
