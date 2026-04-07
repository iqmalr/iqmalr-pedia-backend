package client

import (
	"context"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
)

// ShippingClient calculates shipping quotes (real HTTP integration later).
type ShippingClient interface {
	CalculateShipping(ctx context.Context, address dto.SetShippingAddressRequest, cartWeightGrams float64) ([]dto.ShippingOption, error)
}

type shippingClientStub struct{}

// NewShippingClientStub returns a stub that serves mock shipping options.
func NewShippingClientStub() ShippingClient {
	return &shippingClientStub{}
}

func (shippingClientStub) CalculateShipping(ctx context.Context, address dto.SetShippingAddressRequest, cartWeightGrams float64) ([]dto.ShippingOption, error) {
	_ = ctx
	_ = address
	_ = cartWeightGrams
	return []dto.ShippingOption{
		{ID: "jne_reg", Name: "JNE Reguler", Carrier: "JNE", EstimatedDays: "3-5", Cost: 15000},
		{ID: "jne_yes", Name: "JNE YES", Carrier: "JNE", EstimatedDays: "1-2", Cost: 35000},
		{ID: "sicepat_best", Name: "SiCepat BEST", Carrier: "SiCepat", EstimatedDays: "2-4", Cost: 18000},
	}, nil
}
