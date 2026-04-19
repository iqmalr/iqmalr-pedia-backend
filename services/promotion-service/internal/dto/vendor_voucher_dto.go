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
	Type          string     `json:"type" binding:"required,oneof=percentage fixed_amount free_shipping"`
	Value         float64    `json:"value" binding:"required,gt=0"`
	MaxDiscount   *float64   `json:"max_discount"`
	MinOrderValue *float64   `json:"min_order_value"`
	ApplicableTo  string     `json:"applicable_to" binding:"required,oneof=all_products specific_products"`
	ProductIDs    []uuid.UUID `json:"product_ids"`
	UsageLimit    *int       `json:"usage_limit"`
	UsagePerUser  *int       `json:"usage_per_user"`
	StartDate     time.Time  `json:"start_date" binding:"required"`
	EndDate       time.Time  `json:"end_date" binding:"required"`
	IsPublic      *bool      `json:"is_public"`
}

type UpdateVendorVoucherRequest struct {
	Name          *string     `json:"name"`
	Description   *string     `json:"description"`
	MaxDiscount   *float64    `json:"max_discount"`
	MinOrderValue *float64    `json:"min_order_value"`
	UsageLimit    *int        `json:"usage_limit"`
	UsagePerUser  *int        `json:"usage_per_user"`
	EndDate       *time.Time  `json:"end_date"`
	IsPublic      *bool       `json:"is_public"`
	ProductIDs    *[]uuid.UUID `json:"product_ids"`
}

type ListVendorVouchersQuery struct {
	Page      int    `form:"page,default=1"`
	Limit     int    `form:"limit,default=20"`
	Status    string `form:"status"`
	Search    string `form:"search"`
	SortBy    string `form:"sort_by,default=created_at"`
	SortOrder string `form:"sort_order,default=desc"`
}

type ValidateVendorVoucherRequest struct {
	Code      string               `json:"code" binding:"required"`
	VendorID  string               `json:"vendor_id" binding:"required"`
	CartItems []VendorVoucherCartItem `json:"cart_items" binding:"required"`
}

type VendorVoucherCartItem struct {
	ProductID uuid.UUID  `json:"product_id" binding:"required"`
	VariantID *uuid.UUID `json:"variant_id"`
	Quantity  int        `json:"quantity" binding:"required,gt=0"`
	Price     float64    `json:"price" binding:"required"`
}

type ApplyVendorVoucherRequest struct {
	VoucherID       string                   `json:"voucher_id" binding:"required"`
	UserID          string                   `json:"user_id" binding:"required"`
	OrderID         string                   `json:"order_id" binding:"required"`
	VendorID        string                   `json:"vendor_id" binding:"required"`
	DiscountAmount  float64                  `json:"discount_amount" binding:"required"`
	OrderValue      float64                  `json:"order_value" binding:"required"`
	AppliedProducts []AppliedItem            `json:"applied_products"`
}

type RevertVendorVoucherRequest struct {
	VoucherID string `json:"voucher_id" binding:"required"`
	OrderID   string `json:"order_id" binding:"required"`
	UserID    string `json:"user_id" binding:"required"`
}

// --- Responses ---

type VendorVoucherResponse struct {
	ID            string     `json:"id"`
	VendorID      string     `json:"vendor_id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Description   *string    `json:"description,omitempty"`
	Type          string     `json:"type"`
	Value         float64    `json:"value"`
	MaxDiscount   *float64   `json:"max_discount,omitempty"`
	MinOrderValue float64    `json:"min_order_value"`
	ApplicableTo  string     `json:"applicable_to"`
	ProductIDs    []string   `json:"product_ids,omitempty"`
	UsageLimit    *int       `json:"usage_limit,omitempty"`
	UsageCount    int        `json:"usage_count"`
	UsagePerUser  int        `json:"usage_per_user"`
	StartDate     time.Time  `json:"start_date"`
	EndDate       time.Time  `json:"end_date"`
	Status        string     `json:"status"`
	IsPublic      bool       `json:"is_public"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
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
	MaxDiscount   *float64  `json:"max_discount,omitempty"`
	MinOrderValue float64   `json:"min_order_value"`
	ApplicableTo  string    `json:"applicable_to"`
	StartDate     time.Time `json:"start_date"`
	EndDate       time.Time `json:"end_date"`
}

type ValidateVendorVoucherResponse struct {
	Valid              bool                         `json:"valid"`
	Voucher            *VendorVoucherPublicResponse `json:"voucher,omitempty"`
	ApplicableSubtotal float64                      `json:"applicable_subtotal"`
	DiscountAmount     float64                      `json:"discount_amount"`
	Reason             string                       `json:"reason,omitempty"`
	Message            string                       `json:"message,omitempty"`
}

type ApplyVendorVoucherResponse struct {
	Applied        bool      `json:"applied"`
	UsageID        string    `json:"usage_id"`
	VoucherID      string    `json:"voucher_id"`
	OrderID        string    `json:"order_id"`
	DiscountAmount float64   `json:"discount_amount"`
	RemainingUsage *int      `json:"remaining_usage,omitempty"`
	AppliedAt      time.Time `json:"applied_at"`
}

type RevertVendorVoucherResponse struct {
	Reverted  bool      `json:"reverted"`
	VoucherID string    `json:"voucher_id"`
	OrderID   string    `json:"order_id"`
	RevertedAt time.Time `json:"reverted_at"`
}

type VendorVoucherStatisticsResponse struct {
	VoucherID          string               `json:"voucher_id"`
	Code               string               `json:"code"`
	TotalUsage         int                  `json:"total_usage"`
	UniqueUsers        int                  `json:"unique_users"`
	TotalDiscountGiven float64              `json:"total_discount_given"`
	TotalOrderValue    float64              `json:"total_order_value"`
	AverageDiscount    float64              `json:"average_discount"`
	AverageOrderValue  float64              `json:"average_order_value"`
	RemainingUsage     *int                 `json:"remaining_usage,omitempty"`
	UsageByDate        []VendorVoucherDaily `json:"usage_by_date"`
}

type VendorVoucherDaily struct {
	Date     string  `json:"date"`
	Count    int     `json:"count"`
	Discount float64 `json:"discount"`
}
