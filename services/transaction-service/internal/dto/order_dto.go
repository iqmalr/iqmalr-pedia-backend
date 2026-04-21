package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateOrderItemLine is one line in POST /orders (catalog reference only; pricing from cart snapshot).
type CreateOrderItemLine struct {
	ProductID uuid.UUID  `json:"product_id" binding:"required"`
	VariantID *uuid.UUID `json:"variant_id"`
	Quantity  int        `json:"quantity" binding:"required,min=1"`
}

// AddressSnapshot is embedded in create order for shipping/billing JSON snapshot.
type AddressSnapshot struct {
	RecipientName string   `json:"recipient_name" binding:"required"`
	Phone         string   `json:"phone" binding:"required"`
	AddressLine1  string   `json:"address_line1" binding:"required"`
	AddressLine2  *string  `json:"address_line2"`
	City          string   `json:"city" binding:"required"`
	CityID        string   `json:"city_id"`
	State         string   `json:"state" binding:"required"`
	PostalCode    string   `json:"postal_code" binding:"required"`
	Country       string   `json:"country" binding:"required"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
}

// CreateOrderRequest is the body for POST /orders.
type CreateOrderRequest struct {
	ShippingAddressID *uuid.UUID           `json:"shipping_address_id"`
	ShippingAddress   *AddressSnapshot     `json:"shipping_address"`
	BillingAddressID  *uuid.UUID           `json:"billing_address_id"`
	BillingAddress    *AddressSnapshot     `json:"billing_address"`
	ShippingMethodID  *string              `json:"shipping_method_id"`
	PaymentMethod     string               `json:"payment_method"`
	PaymentGateway    string               `json:"payment_gateway"`
	CouponCode        *string              `json:"coupon_code"`
	Notes             *string              `json:"notes"`
	Items             []CreateOrderItemLine `json:"items" binding:"required,min=1,dive"`
}

// ListOrdersQuery binds GET /orders query params.
type ListOrdersQuery struct {
	Page          int    `form:"page"`
	Limit         int    `form:"limit"`
	Status        string `form:"status"`
	PaymentStatus string `form:"payment_status"`
	StartDate     string `form:"start_date"`
	EndDate       string `form:"end_date"`
	Sort          string `form:"sort"`
	Order         string `form:"order"`
}

// ListVendorOrderItemsQuery binds GET /vendors/:id/order-items.
type ListVendorOrderItemsQuery struct {
	Page               int    `form:"page"`
	Limit              int    `form:"limit"`
	FulfillmentStatus  string `form:"fulfillment_status"`
	StartDate          string `form:"start_date"`
	EndDate            string `form:"end_date"`
}

// CancelOrderRequest is the body for PUT /orders/:id/cancel.
type CancelOrderRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// UpdateOrderStatusRequest is the body for PUT /orders/:id/status.
type UpdateOrderStatusRequest struct {
	Status         string  `json:"status" binding:"required"`
	TrackingNumber *string `json:"tracking_number"`
	Notes          *string `json:"notes"`
}

// UpdateFulfillmentRequest is the body for PUT /orders/:orderId/items/:itemId/fulfillment.
type UpdateFulfillmentRequest struct {
	FulfillmentStatus string     `json:"fulfillment_status" binding:"required"`
	TrackingNumber    *string    `json:"tracking_number"`
	ShippingCarrier   *string    `json:"shipping_carrier"`
	ShippedAt         *time.Time `json:"shipped_at"`
}

// --- Responses (API contract shapes)

type OrderShippingAddressOut struct {
	AddressLine1 *string `json:"address_line1"`
	City         *string `json:"city"`
	State        *string `json:"state"`
	PostalCode   *string `json:"postal_code"`
}

type OrderItemResponse struct {
	ID                 uuid.UUID  `json:"id"`
	ProductID          uuid.UUID  `json:"product_id"`
	ProductName        string     `json:"product_name"`
	VariantID          *uuid.UUID `json:"variant_id"`
	VariantName        *string    `json:"variant_name"`
	SKU                *string    `json:"sku"`
	Quantity           int        `json:"quantity"`
	UnitPrice          float64    `json:"unit_price"`
	Subtotal           float64    `json:"subtotal"`
	FulfillmentStatus  string     `json:"fulfillment_status"`
	VendorID           *uuid.UUID `json:"vendor_id,omitempty"`
	Vendor             *VendorMini `json:"vendor,omitempty"`
	ProductSlug        *string    `json:"product_slug,omitempty"`
	TrackingNumber     *string    `json:"tracking_number"`
	ShippedAt          *time.Time `json:"shipped_at"`
	DeliveredAt        *time.Time `json:"delivered_at"`
	ProductImage       *string    `json:"product_image,omitempty"`
}

type VendorMini struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type OrderPaymentStub struct {
	ID                   string     `json:"id"`
	PaymentMethod        string     `json:"payment_method"`
	PaymentGateway       string     `json:"payment_gateway"`
	Amount               float64    `json:"amount"`
	Status               string     `json:"status"`
	VANumber             *string    `json:"va_number"`
	VABank               *string    `json:"va_bank"`
	ExpiredAt            *time.Time `json:"expired_at"`
	PaymentInstructions  []string   `json:"payment_instructions,omitempty"`
	PaidAt               *time.Time `json:"paid_at,omitempty"`
}

type OrderShippingDetail struct {
	RecipientName string  `json:"recipient_name"`
	Phone         string  `json:"phone"`
	AddressLine1  string  `json:"address_line1"`
	AddressLine2  *string `json:"address_line2"`
	City          string  `json:"city"`
	State         string  `json:"state"`
	PostalCode    string  `json:"postal_code"`
	Country       string  `json:"country"`
}

type OrderBillingDetail struct {
	RecipientName string  `json:"recipient_name"`
	AddressLine1  string  `json:"address_line1"`
	City          string  `json:"city"`
}

type ShippingMethodOut struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Carrier       string `json:"carrier"`
	EstimatedDays string `json:"estimated_days"`
}

type StatusHistoryEntry struct {
	Status    string     `json:"status"`
	Notes     *string    `json:"notes"`
	CreatedAt time.Time  `json:"created_at"`
}

// OrderResponse is used for create/get single order (customer-facing, includes payment stub when created).
type OrderResponse struct {
	ID                 uuid.UUID               `json:"id"`
	OrderNumber        string                  `json:"order_number"`
	UserID             uuid.UUID               `json:"user_id"`
	Status             string                  `json:"status"`
	PaymentStatus      string                  `json:"payment_status"`
	FulfillmentStatus  string                  `json:"fulfillment_status,omitempty"`
	ShippingName       *string                 `json:"shipping_name,omitempty"`
	ShippingPhone      *string                 `json:"shipping_phone,omitempty"`
	ShippingAddress    interface{}             `json:"shipping_address"`
	Billing            *OrderBillingDetail     `json:"billing,omitempty"`
	Items              []OrderItemResponse     `json:"items"`
	Subtotal           float64                 `json:"subtotal"`
	ShippingCost       float64                 `json:"shipping_cost"`
	TaxAmount          float64                 `json:"tax_amount"`
	DiscountAmount     float64                 `json:"discount_amount"`
	TotalAmount        float64                 `json:"total_amount"`
	Payment            *OrderPaymentStub       `json:"payment,omitempty"`
	Payments           []OrderPaymentStub      `json:"payments,omitempty"`
	ShippingMethod     *ShippingMethodOut      `json:"shipping_method,omitempty"`
	CouponCode         *string                 `json:"coupon_code,omitempty"`
	Notes              *string                 `json:"notes,omitempty"`
	StatusHistory      []StatusHistoryEntry    `json:"status_history,omitempty"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          *time.Time              `json:"updated_at,omitempty"`
}

// OrderListItem is one row in order list.
type OrderListItem struct {
	ID            uuid.UUID              `json:"id"`
	OrderNumber   string                 `json:"order_number"`
	Status        string                 `json:"status"`
	PaymentStatus string                 `json:"payment_status"`
	TotalAmount   float64                `json:"total_amount"`
	ItemCount     int                    `json:"item_count"`
	ItemsPreview  []OrderItemPreview     `json:"items_preview"`
	CreatedAt     time.Time              `json:"created_at"`
}

type OrderItemPreview struct {
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Thumbnail   *string `json:"thumbnail"`
}

type PaginationMeta struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

// OrderListResponse is GET /orders data envelope.
type OrderListResponse struct {
	Orders     []OrderListItem `json:"orders"`
	Pagination PaginationMeta  `json:"pagination"`
}

// VendorOrderItemRow is one row for vendor order-items list (includes order context).
type VendorOrderItemRow struct {
	Item          OrderItemResponse `json:"item"`
	OrderID       uuid.UUID         `json:"order_id"`
	OrderNumber   string            `json:"order_number"`
	OrderStatus   string            `json:"order_status"`
	OrderCreatedAt time.Time        `json:"order_created_at"`
}

// VendorOrderItemListResponse is GET /vendors/:id/order-items.
type VendorOrderItemListResponse struct {
	Items      []VendorOrderItemRow `json:"items"`
	Pagination PaginationMeta       `json:"pagination"`
}

// CancelOrderData is returned after cancel.
type CancelOrderData struct {
	ID           uuid.UUID `json:"id"`
	Status       string    `json:"status"`
	RefundStatus string    `json:"refund_status"`
	RefundAmount float64   `json:"refund_amount"`
	CancelledAt  time.Time `json:"cancelled_at"`
}
