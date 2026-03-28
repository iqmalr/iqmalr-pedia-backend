package payout

import (
	"context"
	"errors"
	"fmt"
	"strings"

	stripe "github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/bankaccount"
	stripeToken "github.com/stripe/stripe-go/v81/token"
)

var (
	// ErrConnectedAccountRequired when payout_token is ba_* but stripe_connected_account_id is empty.
	ErrConnectedAccountRequired = errors.New("stripe_connected_account_id is required for ba_ payout tokens (Stripe Connect external account)")
	// ErrUnsupportedStripeToken when id is not a supported Stripe bank reference.
	ErrUnsupportedStripeToken = errors.New("payout_token must be a Stripe bank token (tok_*) or external account (ba_*)")
	// ErrStripeTokenNotBankAccount when tok_* is not type bank_account.
	ErrStripeTokenNotBankAccount = errors.New("Stripe token is not a bank_account token")
	// ErrStripeLast4Mismatch when last_4_digits does not match Stripe.
	ErrStripeLast4Mismatch = errors.New("last_4_digits does not match Stripe bank account")
	// ErrStripeInvalidToken when Stripe returns missing/invalid resource.
	ErrStripeInvalidToken = errors.New("invalid or unknown Stripe payout token")
)

// StripeService validates tokens via Stripe API using the global stripe.Key (set from STRIPE_SECRET_KEY before use).
type StripeService struct{}

func NewStripeService() *StripeService {
	return &StripeService{}
}

func (StripeService) ValidateToken(ctx context.Context, id string, p ValidateParams) error {
	id = strings.TrimSpace(id)
	switch {
	case strings.HasPrefix(id, "ba_"):
		acct := strings.TrimSpace(p.StripeConnectedAccountID)
		if acct == "" {
			return ErrConnectedAccountRequired
		}
		bap := &stripe.BankAccountParams{Account: stripe.String(acct)}
		bap.Context = ctx
		ba, err := bankaccount.Get(id, bap)
		if err != nil {
			return mapStripeErr(err)
		}
		return matchLast4(ba.Last4, p.ExpectedLast4)

	case strings.HasPrefix(id, "tok_"):
		tp := &stripe.TokenParams{}
		tp.Context = ctx
		if acct := strings.TrimSpace(p.StripeConnectedAccountID); acct != "" {
			tp.StripeAccount = stripe.String(acct)
		}
		t, err := stripeToken.Get(id, tp)
		if err != nil {
			return mapStripeErr(err)
		}
		if t.Type != stripe.TokenTypeBankAccount {
			return ErrStripeTokenNotBankAccount
		}
		if t.BankAccount == nil {
			return ErrStripeTokenNotBankAccount
		}
		return matchLast4(t.BankAccount.Last4, p.ExpectedLast4)

	default:
		return ErrUnsupportedStripeToken
	}
}

func matchLast4(stripeLast4, expected string) error {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		return nil
	}
	sl := strings.TrimSpace(stripeLast4)
	if sl == "" {
		return nil
	}
	if sl != expected {
		return fmt.Errorf("%w (expected %q, stripe reports %q)", ErrStripeLast4Mismatch, expected, sl)
	}
	return nil
}

func mapStripeErr(err error) error {
	var se *stripe.Error
	if errors.As(err, &se) {
		if se.HTTPStatusCode == 404 || se.Code == stripe.ErrorCodeResourceMissing {
			if strings.TrimSpace(se.Msg) != "" {
				return fmt.Errorf("%w: %s", ErrStripeInvalidToken, se.Msg)
			}
			return ErrStripeInvalidToken
		}
	}
	return err
}
