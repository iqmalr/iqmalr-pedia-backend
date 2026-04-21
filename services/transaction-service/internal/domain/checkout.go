// Package domain defines pure data structs for the transaction-service.
// Schema is managed by golang-migrate (migrations/000001_init.up.sql).
// GORM tags are retained for repository queries but AutoMigrate is NOT used.
package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// CheckoutStatus is persisted on checkout_sessions.status.
type CheckoutStatus string

const (
	CheckoutStatusActive     CheckoutStatus = "active"
	CheckoutStatusExpired    CheckoutStatus = "expired"
	CheckoutStatusConverted  CheckoutStatus = "converted"
	CheckoutStatusCancelled  CheckoutStatus = "cancelled"
)

// CheckoutSession is a multi-step checkout state machine row.
type CheckoutSession struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	UserID          *uuid.UUID      `gorm:"type:uuid;index" json:"user_id"`
	SessionID       *string         `gorm:"size:255;index" json:"session_id"`
	CartID          uuid.UUID       `gorm:"type:uuid;not null;index" json:"cart_id"`
	CartSnapshot    datatypes.JSON  `gorm:"type:jsonb;not null" json:"cart_snapshot"`
	ShippingAddress datatypes.JSON  `gorm:"type:jsonb" json:"shipping_address"`
	ShippingMethod  *string         `gorm:"size:100" json:"shipping_method"`
	ShippingCost    decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"shipping_cost"`
	PromoCode       *string         `gorm:"size:50" json:"promo_code"`
	DiscountAmount  decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"discount_amount"`
	VendorVouchers  datatypes.JSON  `gorm:"type:jsonb;default:'[]'" json:"vendor_vouchers"`
	Status          CheckoutStatus  `gorm:"size:50;not null;default:active;index" json:"status"`
	ExpiresAt       time.Time       `gorm:"not null;index" json:"expires_at"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// AppliedVendorVoucher holds vendor voucher state within a checkout session.
type AppliedVendorVoucher struct {
	VoucherID          string  `json:"voucher_id"`
	Code               string  `json:"code"`
	VendorID           string  `json:"vendor_id"`
	VendorName         string  `json:"vendor_name"`
	Type               string  `json:"type"`
	DiscountAmount     float64 `json:"discount_amount"`
	ApplicableSubtotal float64 `json:"applicable_subtotal"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (c *CheckoutSession) BeforeCreate(tx *gorm.DB) error {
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

// TableName returns the DB table name.
func (CheckoutSession) TableName() string { return "checkout_sessions" }

// StockReservation holds reserved quantity for a checkout session.
type StockReservation struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CheckoutSessionID uuid.UUID  `gorm:"type:uuid;not null;index" json:"checkout_session_id"`
	ProductID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"product_id"`
	VariantID         *uuid.UUID `gorm:"type:uuid" json:"variant_id"`
	Quantity          int       `gorm:"not null" json:"quantity"`
	Released          bool      `gorm:"not null;default:false;index" json:"released"`
	ExpiresAt         time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt         time.Time `json:"created_at"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (s *StockReservation) BeforeCreate(tx *gorm.DB) error {
	if s.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	s.ID = id
	return nil
}

// TableName returns the DB table name.
func (StockReservation) TableName() string { return "stock_reservations" }
