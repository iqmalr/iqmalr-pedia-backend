package client

import (
	"context"
	"strings"
)

// CartItem represents a cart item for vendor voucher validation.
type CartItem struct {
	ProductID string  `json:"product_id"`
	VariantID *string `json:"variant_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

// VendorVoucherValidationResult is the outcome of validating a vendor voucher.
type VendorVoucherValidationResult struct {
	Valid              bool
	VoucherID          string
	Code               string
	Name               string
	Type               string
	Value              float64
	MaxDiscount        *float64
	ApplicableSubtotal float64
	DiscountAmount     float64
	Reason             string
	Message            string
}

// PromotionClient validates coupons and vendor vouchers with promotion service.
type PromotionClient interface {
	ValidateCoupon(ctx context.Context, code string, userID string, subtotal float64) (*CouponValidationResult, error)
	ValidateVendorVoucher(ctx context.Context, code string, vendorID string, userID string, items []CartItem) (*VendorVoucherValidationResult, error)
	ApplyVendorVoucher(ctx context.Context, voucherID, userID, orderID, vendorID string, discountAmount, orderValue float64) error
	RevertVendorVoucher(ctx context.Context, voucherID, orderID, userID string) error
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

func (promotionClientStub) ValidateVendorVoucher(ctx context.Context, code string, vendorID string, userID string, items []CartItem) (*VendorVoucherValidationResult, error) {
	_ = ctx
	c := strings.TrimSpace(code)
	if c == "" {
		return &VendorVoucherValidationResult{Valid: false, Reason: "VOUCHER_NOT_FOUND", Message: "empty code"}, nil
	}
	// Stub: 10% off capped at 50k
	var subtotal float64
	for _, it := range items {
		subtotal += it.Price * float64(it.Quantity)
	}
	discount := subtotal * 0.1
	if discount > 50000 {
		discount = 50000
	}
	return &VendorVoucherValidationResult{
		Valid:              true,
		VoucherID:          "stub-voucher-id",
		Code:               c,
		Name:               "Stub Vendor Voucher",
		Type:               "percentage",
		Value:              10,
		ApplicableSubtotal: subtotal,
		DiscountAmount:     discount,
	}, nil
}

func (promotionClientStub) ApplyVendorVoucher(ctx context.Context, voucherID, userID, orderID, vendorID string, discountAmount, orderValue float64) error {
	return nil
}

func (promotionClientStub) RevertVendorVoucher(ctx context.Context, voucherID, orderID, userID string) error {
	return nil
}
