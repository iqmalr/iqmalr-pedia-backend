package stripegw

import (
	"encoding/json"
	"fmt"
	"strings"

	stripego "github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/paymentintent"
)

// PaymentIntentResult is normalized output from creating a PaymentIntent.
type PaymentIntentResult struct {
	ProviderPaymentID string
	ClientSecret      string
	VANumber          *string
	VABank            *string
	QRString          *string
	WebURL            *string
	RawJSON           []byte
}

func paymentIntentToResult(pi *stripego.PaymentIntent) (*PaymentIntentResult, error) {
	if pi == nil {
		return nil, fmt.Errorf("nil payment intent")
	}
	raw, _ := json.Marshal(pi)
	return &PaymentIntentResult{
		ProviderPaymentID: pi.ID,
		ClientSecret:      pi.ClientSecret,
		RawJSON:           raw,
	}, nil
}

func basePIParams(orderID string, amountIDR int64, currency string, metadata map[string]string) *stripego.PaymentIntentParams {
	md := map[string]string{
		"order_id": orderID,
	}
	for k, v := range metadata {
		md[k] = v
	}
	return &stripego.PaymentIntentParams{
		Amount:   stripego.Int64(amountIDR),
		Currency: stripego.String(currency),
		Metadata: md,
	}
}

// CreateBankTransferVA creates a PaymentIntent aimed at bank transfer / VA-style flows (metadata + automatic PMs where enabled).
func (c *Client) CreateBankTransferVA(orderID string, amountIDR int64, bankCode string) (*PaymentIntentResult, error) {
	if strings.TrimSpace(c.secretKey) == "" {
		return nil, fmt.Errorf("stripe secret key not configured")
	}
	params := basePIParams(orderID, amountIDR, string(stripego.CurrencyIDR), map[string]string{
		"flow":      "bank_transfer_va",
		"bank_code": strings.TrimSpace(bankCode),
	})
	params.AutomaticPaymentMethods = &stripego.PaymentIntentAutomaticPaymentMethodsParams{
		Enabled: stripego.Bool(true),
	}
	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, err
	}
	return paymentIntentToResult(pi)
}

// CreateEWalletPayment creates a PaymentIntent for e-wallet style methods (Stripe automatic PMs + metadata).
func (c *Client) CreateEWalletPayment(orderID string, amountIDR int64, walletType string) (*PaymentIntentResult, error) {
	if strings.TrimSpace(c.secretKey) == "" {
		return nil, fmt.Errorf("stripe secret key not configured")
	}
	params := basePIParams(orderID, amountIDR, string(stripego.CurrencyIDR), map[string]string{
		"flow":        "e_wallet",
		"wallet_type": strings.TrimSpace(walletType),
	})
	params.AutomaticPaymentMethods = &stripego.PaymentIntentAutomaticPaymentMethodsParams{
		Enabled: stripego.Bool(true),
	}
	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, err
	}
	return paymentIntentToResult(pi)
}

// CreateQRISPayment creates a PaymentIntent for QRIS-style flows (metadata + automatic PMs).
func (c *Client) CreateQRISPayment(orderID string, amountIDR int64) (*PaymentIntentResult, error) {
	if strings.TrimSpace(c.secretKey) == "" {
		return nil, fmt.Errorf("stripe secret key not configured")
	}
	params := basePIParams(orderID, amountIDR, string(stripego.CurrencyIDR), map[string]string{
		"flow": "qris",
	})
	params.AutomaticPaymentMethods = &stripego.PaymentIntentAutomaticPaymentMethodsParams{
		Enabled: stripego.Bool(true),
	}
	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, err
	}
	return paymentIntentToResult(pi)
}

// CreateCardPayment creates a PaymentIntent restricted to card payments.
func (c *Client) CreateCardPayment(orderID string, amountIDR int64) (*PaymentIntentResult, error) {
	if strings.TrimSpace(c.secretKey) == "" {
		return nil, fmt.Errorf("stripe secret key not configured")
	}
	params := basePIParams(orderID, amountIDR, string(stripego.CurrencyIDR), map[string]string{
		"flow": "card",
	})
	params.PaymentMethodTypes = stripego.StringSlice([]string{string(stripego.PaymentMethodTypeCard)})
	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, err
	}
	return paymentIntentToResult(pi)
}
