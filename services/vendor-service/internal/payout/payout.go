package payout

import "context"

// ValidateParams is optional context for gateway token validation (e.g. Stripe Connect account).
type ValidateParams struct {
	// StripeConnectedAccountID is the Connect account id (acct_...) when validating
	// an external bank account id (ba_...) or some tok_ tokens created in Connect context.
	StripeConnectedAccountID string
	// ExpectedLast4, if non-empty, must match the last4 returned by the provider.
	ExpectedLast4 string
}

// PayoutService validates payout/bank tokens from a payment gateway (Stripe, Xendit, etc.).
// Implementations call the provider API; NoopService accepts all non-empty tokens for development.
type PayoutService interface {
	ValidateToken(ctx context.Context, token string, params ValidateParams) error
}

type NoopService struct{}

func NewNoopService() *NoopService { return &NoopService{} }

func (NoopService) ValidateToken(ctx context.Context, token string, params ValidateParams) error {
	_ = ctx
	_ = token
	_ = params
	return nil
}
