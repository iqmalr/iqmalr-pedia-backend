// Package domain defines pure data structs for the transaction-service.
// Schema is managed by golang-migrate (migrations/000001_init.up.sql).
// GORM tags are retained for repository queries but AutoMigrate is NOT used.
package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CartStatus typed string constants for Cart.Status values.
type CartStatus string

const (
	CartStatusActive    CartStatus = "active"
	CartStatusAbandoned CartStatus = "abandoned"
	CartStatusConverted CartStatus = "converted"
	CartStatusExpired   CartStatus = "expired"
)

// Cart represents a shopping cart for an authenticated user or guest session.
type Cart struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"` // UUID v7 via BeforeCreate; DB may use uuid_generate_v7() when extension exists
	UserID         *uuid.UUID      `gorm:"type:uuid;index" json:"user_id"`
	SessionID      *string         `gorm:"size:255;index" json:"session_id"`
	CouponID       *uuid.UUID      `gorm:"type:uuid" json:"coupon_id"`
	Subtotal       decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"subtotal"`
	DiscountAmount decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"discount_amount"`
	ShippingCost   decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"shipping_cost"`
	TaxAmount      decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"tax_amount"`
	TotalAmount    decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"total_amount"`
	Currency       string          `gorm:"size:3;not null;default:'IDR'" json:"currency"`
	Status         string          `gorm:"size:50;not null;default:'active'" json:"status"` // active, abandoned, converted, expired
	Notes          *string         `gorm:"type:text" json:"notes"`
	ExpiresAt      *time.Time      `json:"expires_at"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	Items  []CartItem `gorm:"foreignKey:CartID" json:"items"`
	Coupon *Coupon    `gorm:"foreignKey:CouponID" json:"coupon,omitempty"`
}

// BeforeCreate assigns a UUID v7 primary key when ID is zero.
func (c *Cart) BeforeCreate(tx *gorm.DB) error {
	if c.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	c.ID = id
	return nil
}

// CartItem is a line item inside a cart with denormalized product snapshot fields.
type CartItem struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	CartID       uuid.UUID       `gorm:"type:uuid;not null;index" json:"cart_id"`
	ProductID    uuid.UUID       `gorm:"type:uuid;not null;index" json:"product_id"`
	VariantID    *uuid.UUID      `gorm:"type:uuid" json:"variant_id"`
	VendorID     uuid.UUID       `gorm:"type:uuid;not null;index" json:"vendor_id"`
	ProductName  string          `gorm:"size:255;not null" json:"product_name"`
	ProductSlug  *string         `gorm:"size:255" json:"product_slug"`
	VariantName  *string         `gorm:"size:255" json:"variant_name"`
	ProductImage *string         `gorm:"size:500" json:"product_image"`
	Quantity     int             `gorm:"not null;default:1" json:"quantity"`
	Price        decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"price"`
	DiscountPrice *decimal.Decimal `gorm:"type:decimal(15,2)" json:"discount_price"`
	Subtotal     decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"subtotal"`
	Weight       *decimal.Decimal `gorm:"type:decimal(8,2)" json:"weight"`
	IsAvailable  bool            `gorm:"not null;default:true" json:"is_available"`
	IsDigital    bool            `gorm:"not null;default:false" json:"is_digital"`
	Notes        *string         `gorm:"type:text" json:"notes"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// BeforeCreate assigns a UUID v7 primary key when ID is zero.
func (ci *CartItem) BeforeCreate(tx *gorm.DB) error {
	if ci.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	ci.ID = id
	return nil
}
