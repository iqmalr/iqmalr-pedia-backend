package dto

import (
	"time"

	"github.com/google/uuid"
)

// --- Requests ---

type CreateVendorVoucherRequest struct {
	Code          string     `json:"code"`
	Name          string     `json:"name" binding:"required,max=255"`
	Description   *string    `json:"description"`
	Type          string     `json:"type" binding:"required,oneof=PERCENTAGE FIXED_AMOUNT FREE_SHIPPING"`
	Value         float64    `json:"value" binding:"required,gt=0"`
	MaxDiscount   *float64   `json:"maxDiscount"`
	MinOrderValue *float64   `json:"minOrderValue"`
	ApplicableTo  string     `json:"applicableTo" binding:"required,oneof=ALL_PRODUCTS SPECIFIC_PRODUCTS"`
	ProductIDs    []uuid.UUID `json:"productIds"`
	UsageLimit    *int       `json:"usageLimit"`
	UsagePerUser  *int       `json:"usagePerUser"`
	StartDate     time.Time  `json:"startDate" binding:"required"`
	EndDate       time.Time  `json:"endDate" binding:"required"`
	IsPublic      *bool      `json:"isPublic"`
}

type UpdateVendorVoucherRequest struct {
	Name          *string     `json:"name"`
	Description   *string     `json:"description"`
	MaxDiscount   *float64    `json:"maxDiscount"`
	MinOrderValue *float64    `json:"minOrderValue"`
	UsageLimit    *int        `json:"usageLimit"`
	UsagePerUser  *int        `json:"usagePerUser"`
	EndDate       *time.Time  `json:"endDate"`
	IsPublic      *bool       `json:"isPublic"`
	ProductIDs    *[]uuid.UUID `json:"productIds"`
}

type ListVendorVouchersQuery struct {
	Page      int    `form:"page,default=1"`
	Limit     int    `form:"limit,default=20"`
	Status    string `form:"status"`
	Search    string `form:"search"`
	SortBy    string `form:"sortBy,default=created_at"`
	SortOrder string `form:"sortOrder,default=desc"`
}

type ValidateVendorVoucherRequest struct {
	Code      string               `json:"code" binding:"required"`
	VendorID  string               `json:"vendorId" binding:"required"`
	CartItems []VendorVoucherCartItem `json:"cartItems" binding:"required"`
}

type VendorVoucherCartItem struct {
	ProductID uuid.UUID  `json:"productId" binding:"required"`
	VariantID *uuid.UUID `json:"variantId"`
	Quantity  int        `json:"quantity" binding:"required,gt=0"`
	Price     float64    `json:"price" binding:"required"`
}

type ApplyVendorVoucherRequest struct {
	VoucherID       string                   `json:"voucherId" binding:"required"`
	UserID          string                   `json:"userId" binding:"required"`
	OrderID         string                   `json:"orderId" binding:"required"`
	VendorID        string                   `json:"vendorId" binding:"required"`
	DiscountAmount  float64                  `json:"discountAmount" binding:"required"`
	OrderValue      float64                  `json:"orderValue" binding:"required"`
	AppliedProducts []AppliedItem            `json:"appliedProducts"`
}

type RevertVendorVoucherRequest struct {
	VoucherID string `json:"voucherId" binding:"required"`
	OrderID   string `json:"orderId" binding:"required"`
	UserID    string `json:"userId" binding:"required"`
}

// --- Responses ---

type VendorVoucherResponse struct {
	ID            string     `json:"id"`
	VendorID      string     `json:"vendorId"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Description   *string    `json:"description,omitempty"`
	Type          string     `json:"type"`
	Value         float64    `json:"value"`
	MaxDiscount   *float64   `json:"maxDiscount,omitempty"`
	MinOrderValue float64    `json:"minOrderValue"`
	ApplicableTo  string     `json:"applicableTo"`
	ProductIDs    []string   `json:"productIds,omitempty"`
	UsageLimit    *int       `json:"usageLimit,omitempty"`
	UsageCount    int        `json:"usageCount"`
	UsagePerUser  int        `json:"usagePerUser"`
	StartDate     time.Time  `json:"startDate"`
	EndDate       time.Time  `json:"endDate"`
	Status        string     `json:"status"`
	IsPublic      bool       `json:"isPublic"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type VendorVoucherListResponse struct {
	Vouchers   []VendorVoucherResponse `json:"vouchers"`
	Pagination Pagination              `json:"pagination"`
}

type VendorVoucherPublicResponse struct {
	ID            string    `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Description   *string   `json:"description,omitempty"`
	Type          string    `json:"type"`
	Value         float64   `json:"value"`
	MaxDiscount   *float64  `json:"maxDiscount,omitempty"`
	MinOrderValue float64   `json:"minOrderValue"`
	ApplicableTo  string    `json:"applicableTo"`
	StartDate     time.Time `json:"startDate"`
	EndDate       time.Time `json:"endDate"`
}

type ValidateVendorVoucherResponse struct {
	Valid              bool                         `json:"valid"`
	Voucher            *VendorVoucherPublicResponse `json:"voucher,omitempty"`
	ApplicableSubtotal float64                      `json:"applicableSubtotal"`
	DiscountAmount     float64                      `json:"discountAmount"`
	Reason             string                       `json:"reason,omitempty"`
	Message            string                       `json:"message,omitempty"`
}

type ApplyVendorVoucherResponse struct {
	Applied        bool      `json:"applied"`
	UsageID        string    `json:"usageId"`
	VoucherID      string    `json:"voucherId"`
	OrderID        string    `json:"orderId"`
	DiscountAmount float64   `json:"discountAmount"`
	RemainingUsage *int      `json:"remainingUsage,omitempty"`
	AppliedAt      time.Time `json:"appliedAt"`
}

type RevertVendorVoucherResponse struct {
	Reverted  bool      `json:"reverted"`
	VoucherID string    `json:"voucherId"`
	OrderID   string    `json:"orderId"`
	RevertedAt time.Time `json:"revertedAt"`
}

type VendorVoucherStatisticsResponse struct {
	VoucherID          string               `json:"voucherId"`
	Code               string               `json:"code"`
	TotalUsage         int                  `json:"totalUsage"`
	UniqueUsers        int                  `json:"uniqueUsers"`
	TotalDiscountGiven float64              `json:"totalDiscountGiven"`
	TotalOrderValue    float64              `json:"totalOrderValue"`
	AverageDiscount    float64              `json:"averageDiscount"`
	AverageOrderValue  float64              `json:"averageOrderValue"`
	RemainingUsage     *int                 `json:"remainingUsage,omitempty"`
	UsageByDate        []VendorVoucherDaily `json:"usageByDate"`
}

type VendorVoucherDaily struct {
	Date     string  `json:"date"`
	Count    int     `json:"count"`
	Discount float64 `json:"discount"`
}
