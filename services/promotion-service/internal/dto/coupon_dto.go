package dto

import (
	"time"

	"github.com/google/uuid"
)

// --- Requests ---

type CreateCouponRequest struct {
	Name              string               `json:"name" binding:"required,max=100"`
	Code              string               `json:"code" binding:"required,max=20"`
	Description       *string              `json:"description"`
	Type              string               `json:"type" binding:"required,oneof=PERCENTAGE FIXED_AMOUNT FREE_SHIPPING BUY_X_GET_Y"`
	Value             float64              `json:"value" binding:"required,gt=0"`
	MaxDiscount       *float64             `json:"maxDiscount"`
	MinPurchase       *float64             `json:"minPurchase"`
	UsageLimit        *int                 `json:"usageLimit"`
	UsagePerUser      *int                 `json:"usagePerUser"`
	StartDate         time.Time            `json:"startDate" binding:"required"`
	EndDate           time.Time            `json:"endDate" binding:"required"`
	ApplicableTo      *ApplicableToRequest `json:"applicableTo" binding:"required"`
	CustomerSegment   *CustomerSegment     `json:"customerSegment"`
	FirstPurchaseOnly bool                 `json:"firstPurchaseOnly"`
	Stackable         bool                 `json:"stackable"`
	PaymentMethods    []string             `json:"paymentMethods"`
	IsActive          *bool                `json:"isActive"`
}

type ApplicableToRequest struct {
	Type        string      `json:"type" binding:"required,oneof=ALL PRODUCTS CATEGORIES VENDORS"`
	ProductIDs  []uuid.UUID `json:"productIds"`
	CategoryIDs []uuid.UUID `json:"categoryIds"`
	VendorIDs   []uuid.UUID `json:"vendorIds"`
	BrandIDs    []uuid.UUID `json:"brandIds"`
}

type CustomerSegment struct {
	Type          string      `json:"type"`
	CustomerIDs   []uuid.UUID `json:"customerIds"`
	MinOrders     *int        `json:"minOrders"`
	IsNewCustomer *bool       `json:"isNewCustomer"`
}

type UpdateCouponRequest struct {
	Name         *string    `json:"name"`
	Description  *string    `json:"description"`
	EndDate      *time.Time `json:"endDate"`
	UsageLimit   *int       `json:"usageLimit"`
	IsActive     *bool      `json:"isActive"`
}

type ListCouponsQuery struct {
	Page      int    `form:"page,default=1"`
	Limit     int    `form:"limit,default=20"`
	Status    string `form:"status"`
	Type      string `form:"type"`
	Search    string `form:"search"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
	Sort      string `form:"sort,default=-createdAt"`
}

type ValidateCouponRequest struct {
	Code          string         `json:"code" binding:"required"`
	UserID        string         `json:"userId" binding:"required"`
	CartItems     []CartItem     `json:"cartItems" binding:"required"`
	Subtotal      float64        `json:"subtotal" binding:"required"`
	ShippingCost  float64        `json:"shippingCost"`
	IsNewCustomer bool           `json:"isNewCustomer"`
	PaymentMethod string         `json:"paymentMethod"`
}

type CartItem struct {
	ProductID  uuid.UUID `json:"productId" binding:"required"`
	VariantID  *uuid.UUID `json:"variantId"`
	Quantity   int       `json:"quantity" binding:"required,gt=0"`
	Price      float64   `json:"price" binding:"required"`
	CategoryID string    `json:"categoryId"`
	VendorID   string    `json:"vendorId"`
	BrandID    string    `json:"brandId"`
}

type ApplyCouponRequest struct {
	PromotionID   string            `json:"promotionId" binding:"required"`
	OrderID       string            `json:"orderId" binding:"required"`
	UserID        string            `json:"userId" binding:"required"`
	DiscountAmount float64          `json:"discountAmount" binding:"required"`
	AppliedItems  []AppliedItem     `json:"appliedItems"`
}

type AppliedItem struct {
	ProductID      uuid.UUID `json:"productId"`
	VariantID      *uuid.UUID `json:"variantId"`
	Quantity       int       `json:"quantity"`
	DiscountAmount float64   `json:"discountAmount"`
}

type RevertCouponRequest struct {
	UsageID string `json:"usageId" binding:"required"`
	OrderID string `json:"orderId" binding:"required"`
	Reason  string `json:"reason"`
}

// --- Responses ---

type CouponResponse struct {
	PromotionID     string           `json:"promotionId"`
	Name            string           `json:"name"`
	Code            string           `json:"code"`
	Description     *string          `json:"description,omitempty"`
	Type            string           `json:"type"`
	Value           float64          `json:"value"`
	MaxDiscount     *float64         `json:"maxDiscount,omitempty"`
	MinPurchase     float64          `json:"minPurchase"`
	UsageLimit      *int             `json:"usageLimit,omitempty"`
	UsedCount       int              `json:"usedCount"`
	UsagePerUser    int              `json:"usagePerUser"`
	StartDate       time.Time        `json:"startDate"`
	EndDate         time.Time        `json:"endDate"`
	ApplicableTo    *ApplicableToRequest `json:"applicableTo,omitempty"`
	CustomerSegment *CustomerSegment `json:"customerSegment,omitempty"`
	FirstPurchaseOnly bool           `json:"firstPurchaseOnly"`
	Stackable       bool             `json:"stackable"`
	IsActive        bool             `json:"isActive"`
	Status          string           `json:"status,omitempty"`
	Statistics      *CouponStats     `json:"statistics,omitempty"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}

type CouponStats struct {
	TotalRedemptions int     `json:"totalRedemptions"`
	TotalDiscount    float64 `json:"totalDiscount"`
	AverageDiscount  float64 `json:"averageDiscount"`
	UniqueUsers      int     `json:"uniqueUsers"`
}

type CouponListItem struct {
	PromotionID string    `json:"promotionId"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Type        string    `json:"type"`
	Value       float64   `json:"value"`
	UsageLimit  *int      `json:"usageLimit,omitempty"`
	UsedCount   int       `json:"usedCount"`
	StartDate   time.Time `json:"startDate"`
	EndDate     time.Time `json:"endDate"`
	IsActive    bool      `json:"isActive"`
	Status      string    `json:"status"`
}

type ListCouponsResponse struct {
	Promotions []CouponListItem    `json:"promotions"`
	Pagination Pagination          `json:"pagination"`
	Summary    CouponStatusSummary `json:"summary"`
}

type CouponStatusSummary struct {
	Active    int `json:"active"`
	Scheduled int `json:"scheduled"`
	Expired   int `json:"expired"`
	Inactive  int `json:"inactive"`
}

type ValidateCouponResponse struct {
	Valid           bool                    `json:"valid"`
	Promotion       *ValidatePromoInfo      `json:"promotion,omitempty"`
	Discount        *DiscountInfo           `json:"discount,omitempty"`
	ApplicableItems []ApplicableItemInfo    `json:"applicableItems,omitempty"`
	Summary         *OrderSummary           `json:"summary,omitempty"`
	RemainingUsage  int                     `json:"remainingUsage"`
	Message         string                  `json:"message"`
}

type ValidatePromoInfo struct {
	PromotionID string  `json:"promotionId"`
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Type        string  `json:"type"`
	Value       float64 `json:"value"`
}

type DiscountInfo struct {
	Type             string  `json:"type"`
	Value            float64 `json:"value"`
	CalculatedAmount float64 `json:"calculatedAmount"`
	MaxDiscount      *float64 `json:"maxDiscount,omitempty"`
	AppliedAmount    float64 `json:"appliedAmount"`
	AppliedTo        string  `json:"appliedTo"`
}

type ApplicableItemInfo struct {
	ProductID      uuid.UUID `json:"productId"`
	OriginalPrice  float64   `json:"originalPrice"`
	DiscountAmount float64   `json:"discountAmount"`
	FinalPrice     float64   `json:"finalPrice"`
}

type OrderSummary struct {
	Subtotal     float64 `json:"subtotal"`
	Discount     float64 `json:"discount"`
	ShippingCost float64 `json:"shippingCost"`
	Total        float64 `json:"total"`
}

type ApplyCouponResponse struct {
	Applied        bool      `json:"applied"`
	UsageID        string    `json:"usageId"`
	PromotionID    string    `json:"promotionId"`
	OrderID        string    `json:"orderId"`
	UserID         string    `json:"userId"`
	DiscountAmount float64   `json:"discountAmount"`
	RemainingUsage int       `json:"remainingUsage"`
	AppliedAt      time.Time `json:"appliedAt"`
}

type RevertCouponResponse struct {
	Reverted      bool      `json:"reverted"`
	UsageID       string    `json:"usageId"`
	PromotionID   string    `json:"promotionId"`
	RestoredUsage int       `json:"restoredUsage"`
	RevertedAt    time.Time `json:"revertedAt"`
}
