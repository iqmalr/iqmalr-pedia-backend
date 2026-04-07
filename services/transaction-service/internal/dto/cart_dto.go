package dto

import "github.com/google/uuid"

// AddItemRequest is the body for POST /api/v1/cart/items.
type AddItemRequest struct {
	ProductID   uuid.UUID  `json:"product_id" binding:"required"`
	VariantID   *uuid.UUID `json:"variant_id"`
	VendorID    uuid.UUID  `json:"vendor_id" binding:"required"`
	Quantity    int        `json:"quantity" binding:"required,min=1"`
	Price       float64    `json:"price" binding:"required"`
	ProductName string     `json:"product_name" binding:"required"`
	ProductSlug *string    `json:"product_slug"`
	VariantName *string    `json:"variant_name"`
	ProductImage *string   `json:"product_image"`
}

// UpdateItemRequest is the body for PUT /api/v1/cart/items/:id.
type UpdateItemRequest struct {
	Quantity int `json:"quantity" binding:"required,min=0"`
}

// ApplyCouponRequest is the body for POST /api/v1/cart/coupon.
type ApplyCouponRequest struct {
	Code string `json:"code" binding:"required"`
}

// MergeCartRequest is the body for POST /api/v1/cart/merge.
type MergeCartRequest struct {
	SessionID string `json:"session_id" binding:"required"`
}

// CartSummary is returned after mutating cart lines.
type CartSummary struct {
	ItemCount       int     `json:"item_count"`
	Subtotal        float64 `json:"subtotal"`
	DiscountAmount  float64 `json:"discount_amount"`
	TotalAmount     float64 `json:"total_amount"`
}

// CartItemResponse is a single line in cart API payloads.
type CartItemResponse struct {
	ID           uuid.UUID  `json:"id"`
	ProductID    uuid.UUID  `json:"product_id"`
	VariantID    *uuid.UUID `json:"variant_id"`
	VendorID     uuid.UUID  `json:"vendor_id"`
	ProductName  string     `json:"product_name"`
	ProductSlug  *string    `json:"product_slug"`
	VariantName  *string    `json:"variant_name"`
	ProductImage *string    `json:"product_image"`
	Quantity     int        `json:"quantity"`
	Price        float64    `json:"price"`
	Subtotal     float64    `json:"subtotal"`
	IsAvailable  bool       `json:"is_available"`
}

// AppliedCouponResponse describes a coupon applied to the cart.
type AppliedCouponResponse struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	DiscountType   string   `json:"discount_type"`
	DiscountValue  float64  `json:"discount_value"`
	MinPurchase    float64  `json:"min_purchase"`
	MaxDiscount    *float64 `json:"max_discount,omitempty"`
}

// CartGetData is the `data` object for GET /api/v1/cart.
type CartGetData struct {
	ID              uuid.UUID              `json:"id"`
	UserID          *uuid.UUID             `json:"user_id"`
	SessionID       *string                `json:"session_id"`
	Items           []CartItemResponse     `json:"items"`
	ItemCount       int                    `json:"item_count"`
	Subtotal        float64                `json:"subtotal"`
	DiscountAmount  float64                `json:"discount_amount"`
	ShippingCost    float64                `json:"shipping_cost"`
	TaxAmount       float64                `json:"tax_amount"`
	TotalAmount     float64                `json:"total_amount"`
	AppliedCoupon   *AppliedCouponResponse `json:"applied_coupon"`
}

// AddItemData is returned from POST /api/v1/cart/items.
type AddItemData struct {
	Item        CartItemResponse `json:"item"`
	CartSummary CartSummary      `json:"cart_summary"`
}

// UpdateItemData is returned from PUT /api/v1/cart/items/:id.
type UpdateItemData struct {
	ID          uuid.UUID   `json:"id"`
	Quantity    int         `json:"quantity"`
	Subtotal    float64     `json:"subtotal"`
	CartSummary CartSummary `json:"cart_summary"`
}

// RemoveItemData is returned from DELETE /api/v1/cart/items/:id.
type RemoveItemData struct {
	CartSummary CartSummary `json:"cart_summary"`
}

// ApplyCouponData is returned from POST /api/v1/cart/coupon.
type ApplyCouponData struct {
	Coupon      AppliedCouponResponse `json:"coupon"`
	DiscountAmount float64            `json:"discount_amount"`
	CartSummary CartSummary           `json:"cart_summary"`
}

// MergeCartData is returned from POST /api/v1/cart/merge.
type MergeCartData struct {
	MergedItems  int         `json:"merged_items"`
	SkippedItems int         `json:"skipped_items"`
	CartSummary  CartSummary `json:"cart_summary"`
}

// ValidateCartItemResult is the per-line result for POST /api/v1/cart/validate.
type ValidateCartItemResult struct {
	CartItemID        uuid.UUID `json:"cart_item_id"`
	ProductID         uuid.UUID `json:"product_id"`
	ProductName       string    `json:"product_name"`
	RequestedQuantity int       `json:"requested_quantity"`
	AvailableStock    int       `json:"available_stock"`
	// Status is one of: "available", "insufficient_stock", "unavailable".
	Status       string  `json:"status"`
	PriceChanged bool    `json:"price_changed"`
	CurrentPrice float64 `json:"current_price"`
	CartPrice    float64 `json:"cart_price"`
}

// RemovedCartItem describes an item that is no longer available in the cart.
type RemovedCartItem struct {
	CartItemID  uuid.UUID `json:"cart_item_id"`
	ProductName string    `json:"product_name"`
	Reason      string    `json:"reason"`
}

// CartValidationWarning is a non-fatal advisory returned during cart validation.
type CartValidationWarning struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// ValidateCartData is the `data` object for POST /api/v1/cart/validate.
type ValidateCartData struct {
	Valid        bool                    `json:"valid"`
	Items        []ValidateCartItemResult `json:"items"`
	RemovedItems []RemovedCartItem        `json:"removed_items"`
	Warnings     []CartValidationWarning  `json:"warnings"`
}
