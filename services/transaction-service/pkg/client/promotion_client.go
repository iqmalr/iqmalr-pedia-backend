package client

import (
	"context"
	"strings"
)

// PromotionClient validates coupons with promotion service (stub for now).
type PromotionClient interface {
	ValidateCoupon(ctx context.Context, code string, userID string, subtotal float64) (*CouponValidationResult, error)
}

// CouponValidationResult is a normalized validation outcome.
type CouponValidationResult struct {
	IsValid        bool
	Code           string
	DiscountAmount float64
	Message        string
}

type promotionClientStub struct{}

// NewPromotionClientStub returns a stub that treats non-empty codes as valid with a fixed discount.
func NewPromotionClientStub() PromotionClient {
	return &promotionClientStub{}
}

func (promotionClientStub) ValidateCoupon(ctx context.Context, code string, userID string, subtotal float64) (*CouponValidationResult, error) {
	_ = ctx
	_ = userID
	c := strings.TrimSpace(code)
	if c == "" {
		return &CouponValidationResult{IsValid: false, Message: "empty code"}, nil
	}
	// Stub: 10% off capped at 100k for demo
	discount := subtotal * 0.1
	if discount > 100000 {
		discount = 100000
	}
	return &CouponValidationResult{
		IsValid:        true,
		Code:           c,
		DiscountAmount: discount,
		Message:        "Coupon applied (stub)",
	}, nil
}
