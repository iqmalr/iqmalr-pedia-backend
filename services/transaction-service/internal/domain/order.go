// Package domain defines pure data structs for the transaction-service.
// Schema is managed by golang-migrate (migrations/000001_init.up.sql).
// GORM tags are retained for repository queries but AutoMigrate is NOT used.
package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// OrderStatus mirrors transaction_db order_status enum.
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
	OrderStatusFailed     OrderStatus = "failed"
)

// PaymentStatus mirrors payment_status enum.
type PaymentStatus string

const (
	PaymentStatusPending         PaymentStatus = "pending"
	PaymentStatusPaid            PaymentStatus = "paid"
	PaymentStatusPartial         PaymentStatus = "partial"
	PaymentStatusFailed          PaymentStatus = "failed"
	PaymentStatusRefunded        PaymentStatus = "refunded"
	PaymentStatusPartialRefunded PaymentStatus = "partial_refunded"
	PaymentStatusExpired         PaymentStatus = "expired"
)

// FulfillmentStatus mirrors fulfillment_status enum.
type FulfillmentStatus string

const (
	FulfillmentStatusUnfulfilled FulfillmentStatus = "unfulfilled"
	FulfillmentStatusPartial     FulfillmentStatus = "partial"
	FulfillmentStatusFulfilled   FulfillmentStatus = "fulfilled"
)

// OrderItemStatus mirrors order_item_status enum.
type OrderItemStatus string

const (
	OrderItemStatusPending    OrderItemStatus = "pending"
	OrderItemStatusConfirmed  OrderItemStatus = "confirmed"
	OrderItemStatusProcessing OrderItemStatus = "processing"
	OrderItemStatusShipped    OrderItemStatus = "shipped"
	OrderItemStatusDelivered  OrderItemStatus = "delivered"
	OrderItemStatusCancelled  OrderItemStatus = "cancelled"
	OrderItemStatusRefunded   OrderItemStatus = "refunded"
	OrderItemStatusReturned   OrderItemStatus = "returned"
)

// GenerateOrderNumber returns a human-readable order number: ORD-YYYYMMDD-XXXX (4-digit sequence).
func GenerateOrderNumber(date time.Time, sequence int) string {
	if sequence < 0 {
		sequence = 0
	}
	if sequence > 9999 {
		sequence = 9999
	}
	return fmt.Sprintf("ORD-%s-%04d", date.UTC().Format("20060102"), sequence)
}

// Order is the order header (table: orders).
type Order struct {
	ID                  uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	UserID              uuid.UUID           `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderNumber         string              `gorm:"size:20;uniqueIndex;not null" json:"order_number"`
	Status              OrderStatus         `gorm:"size:30;not null;default:pending;index" json:"status"`
	PaymentStatus       PaymentStatus       `gorm:"size:30;not null;default:pending;index" json:"payment_status"`
	FulfillmentStatus   FulfillmentStatus   `gorm:"size:30;not null;default:unfulfilled;index" json:"fulfillment_status"`
	ShippingAddress     datatypes.JSON      `gorm:"type:jsonb;not null" json:"shipping_address"`
	BillingAddress      datatypes.JSON      `gorm:"type:jsonb" json:"billing_address"`
	ShippingMethod      *string             `gorm:"size:100" json:"shipping_method"`
	ShippingProvider    *string             `gorm:"size:100" json:"shipping_provider"`
	ShippingService     *string             `gorm:"size:100" json:"shipping_service"`
	TrackingNumber      *string             `gorm:"size:100" json:"tracking_number"`
	TrackingURL         *string             `gorm:"size:500" json:"tracking_url"`
	EstimatedDelivery   *time.Time          `gorm:"type:date" json:"estimated_delivery"`
	Subtotal            decimal.Decimal     `gorm:"type:decimal(15,2);not null" json:"subtotal"`
	DiscountAmount      decimal.Decimal     `gorm:"type:decimal(15,2);not null;default:0" json:"discount_amount"`
	ShippingCost        decimal.Decimal     `gorm:"type:decimal(15,2);not null;default:0" json:"shipping_cost"`
	TaxAmount           decimal.Decimal     `gorm:"type:decimal(15,2);not null;default:0" json:"tax_amount"`
	ServiceFee          decimal.Decimal     `gorm:"type:decimal(15,2);not null;default:0" json:"service_fee"`
	TotalAmount         decimal.Decimal     `gorm:"type:decimal(15,2);not null" json:"total_amount"`
	Currency            string              `gorm:"size:3;not null;default:IDR" json:"currency"`
	CouponID            *uuid.UUID          `gorm:"type:uuid;index" json:"coupon_id"`
	CouponCode          *string             `gorm:"size:50" json:"coupon_code"`
	Notes               *string             `gorm:"type:text" json:"notes"`
	InternalNotes       *string             `gorm:"type:text" json:"internal_notes"`
	ConfirmedAt         *time.Time          `json:"confirmed_at"`
	ProcessedAt         *time.Time          `json:"processed_at"`
	ShippedAt           *time.Time          `json:"shipped_at"`
	DeliveredAt         *time.Time          `json:"delivered_at"`
	CompletedAt         *time.Time          `json:"completed_at"`
	CancelledAt         *time.Time          `json:"cancelled_at"`
	RefundedAt          *time.Time          `json:"refunded_at"`
	CancelledBy         *uuid.UUID          `gorm:"type:uuid" json:"cancelled_by"`
	CancellationReason  *string             `gorm:"type:text" json:"cancellation_reason"`
	Source              string              `gorm:"size:50;not null;default:web" json:"source"`
	IPAddress           *string             `gorm:"size:45" json:"ip_address"`
	UserAgent           *string             `gorm:"type:text" json:"user_agent"`
	CreatedAt           time.Time           `json:"created_at"`
	UpdatedAt           time.Time           `json:"updated_at"`
	DeletedAt           gorm.DeletedAt      `gorm:"index" json:"-"`

	Items          []OrderItem            `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
	StatusHistory  []OrderStatusHistory   `gorm:"foreignKey:OrderID" json:"status_history,omitempty"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	o.ID = id
	return nil
}

// OrderItem is a line on an order (table: order_items).
type OrderItem struct {
	ID                uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID           uuid.UUID         `gorm:"type:uuid;not null;index" json:"order_id"`
	ProductID         uuid.UUID         `gorm:"type:uuid;not null;index" json:"product_id"`
	VariantID         *uuid.UUID        `gorm:"type:uuid;index" json:"variant_id"`
	VendorID          uuid.UUID         `gorm:"type:uuid;not null;index" json:"vendor_id"`
	ProductName       string            `gorm:"size:255;not null" json:"product_name"`
	ProductSlug       *string           `gorm:"size:255" json:"product_slug"`
	VariantName       *string           `gorm:"size:255" json:"variant_name"`
	ProductImage      *string           `gorm:"size:500" json:"product_image"`
	SKU               *string           `gorm:"size:100" json:"sku"`
	Quantity          int               `gorm:"not null" json:"quantity"`
	Price             decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"price"`
	DiscountPrice     *decimal.Decimal  `gorm:"type:decimal(15,2)" json:"discount_price"`
	Subtotal          decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"subtotal"`
	Weight            *decimal.Decimal  `gorm:"type:decimal(8,2)" json:"weight"`
	TotalWeight       *decimal.Decimal  `gorm:"type:decimal(10,2)" json:"total_weight"`
	Status            OrderItemStatus   `gorm:"size:30;not null;default:pending;index" json:"status"`
	IsDigital         bool              `gorm:"not null;default:false" json:"is_digital"`
	DownloadURL       *string           `gorm:"size:500" json:"download_url"`
	DownloadExpiry    *time.Time        `json:"download_expiry"`
	DownloadCount     int               `gorm:"not null;default:0" json:"download_count"`
	MaxDownloads      *int              `json:"max_downloads"`
	FulfilledQuantity int               `gorm:"not null;default:0" json:"fulfilled_quantity"`
	FulfilledAt       *time.Time        `json:"fulfilled_at"`
	TrackingNumber    *string           `gorm:"size:100" json:"tracking_number"`
	TrackingURL       *string           `gorm:"size:500" json:"tracking_url"`
	ShippedAt         *time.Time        `json:"shipped_at"`
	DeliveredAt       *time.Time        `json:"delivered_at"`
	VendorAmount      *decimal.Decimal  `gorm:"type:decimal(15,2)" json:"vendor_amount"`
	RefundQuantity    int               `gorm:"not null;default:0" json:"refund_quantity"`
	RefundAmount      decimal.Decimal   `gorm:"type:decimal(15,2);not null;default:0" json:"refund_amount"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`

	Order *Order `gorm:"foreignKey:OrderID" json:"-"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	if oi.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	oi.ID = id
	return nil
}

// OrderStatusHistory records status transitions (table: order_status_history).
type OrderStatusHistory struct {
	ID                      uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID                 uuid.UUID       `gorm:"type:uuid;not null;index" json:"order_id"`
	OrderItemID             *uuid.UUID      `gorm:"type:uuid;index" json:"order_item_id"`
	StatusFrom              *string         `gorm:"size:30" json:"status_from"`
	StatusTo                string          `gorm:"size:30;not null" json:"status_to"`
	PaymentStatusFrom       *string         `gorm:"size:30" json:"payment_status_from"`
	PaymentStatusTo         *string         `gorm:"size:30" json:"payment_status_to"`
	FulfillmentStatusFrom   *string         `gorm:"size:30" json:"fulfillment_status_from"`
	FulfillmentStatusTo     *string         `gorm:"size:30" json:"fulfillment_status_to"`
	ItemStatusFrom          *string         `gorm:"size:30" json:"item_status_from"`
	ItemStatusTo            *string         `gorm:"size:30" json:"item_status_to"`
	Reason                  *string         `gorm:"type:text" json:"reason"`
	Notes                   *string         `gorm:"type:text" json:"notes"`
	ChangedBy               *uuid.UUID      `gorm:"type:uuid" json:"changed_by"`
	ChangedByType           string          `gorm:"size:50;not null;default:system" json:"changed_by_type"`
	ChangedByName           *string         `gorm:"size:255" json:"changed_by_name"`
	Metadata                datatypes.JSON  `gorm:"type:jsonb;default:'{}'" json:"metadata"`
	CreatedAt               time.Time       `json:"created_at"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (h *OrderStatusHistory) BeforeCreate(tx *gorm.DB) error {
	if h.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	h.ID = id
	return nil
}
