package dto

import (
	"time"

	"github.com/google/uuid"
)

// --- Requests ---

type CreateVoucherBatchRequest struct {
	Prefix         string  `json:"prefix" binding:"required,max=20"`
	Quantity       int     `json:"quantity" binding:"required,gt=0,max=10000"`
	Type           string  `json:"type" binding:"required,oneof=PERCENTAGE FIXED_AMOUNT FREE_SHIPPING CASHBACK"`
	Value          float64 `json:"value" binding:"required,gt=0"`
	MinPurchase    float64 `json:"minPurchase"`
	ExpiryDays     int     `json:"expiryDays" binding:"required,gt=0"`
	MaxUsagePerCode int    `json:"maxUsagePerCode"`
	Notes          *string `json:"notes"`
}

type AssignVoucherRequest struct {
	VoucherCode string      `json:"voucherCode" binding:"required"`
	UserIDs     []uuid.UUID `json:"userIds" binding:"required,min=1"`
	ExpiresAt   *time.Time  `json:"expiresAt"`
}

// --- Responses ---

type VoucherBatchResponse struct {
	BatchID     string    `json:"batchId"`
	Prefix      string    `json:"prefix"`
	Quantity    int       `json:"quantity"`
	Type        string    `json:"type"`
	Value       float64   `json:"value"`
	MinPurchase float64   `json:"minPurchase"`
	ExpiresAt   time.Time `json:"expiresAt"`
	Codes       []string  `json:"codes"`
	CreatedAt   time.Time `json:"createdAt"`
}

type UserVouchersResponse struct {
	Available []AvailableVoucher `json:"available"`
	Used      []UsedVoucher      `json:"used"`
	Expired   []ExpiredVoucher   `json:"expired"`
}

type AvailableVoucher struct {
	VoucherID   string     `json:"voucherId"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Value       float64    `json:"value"`
	MinPurchase float64    `json:"minPurchase"`
	MaxDiscount *float64   `json:"maxDiscount"`
	ExpiresAt   time.Time  `json:"expiresAt"`
	Source      string     `json:"source"`
}

type UsedVoucher struct {
	VoucherID      string    `json:"voucherId"`
	Code           string    `json:"code"`
	UsedAt         time.Time `json:"usedAt"`
	OrderID        string    `json:"orderId"`
	DiscountAmount float64   `json:"discountAmount"`
}

type ExpiredVoucher struct {
	VoucherID string    `json:"voucherId"`
	Code      string    `json:"code"`
	ExpiredAt time.Time `json:"expiredAt"`
}

type AssignVoucherResponse struct {
	Assigned    int                    `json:"assigned"`
	Failed      int                    `json:"failed"`
	Assignments []AssignmentResult     `json:"assignments"`
}

type AssignmentResult struct {
	UserID      uuid.UUID `json:"userId"`
	VoucherCode string    `json:"voucherCode"`
	Status      string    `json:"status"`
}
