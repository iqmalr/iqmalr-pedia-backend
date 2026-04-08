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

// CouponUsage records each time a coupon is redeemed against an order.
// The composite unique index idx_coupon_order prevents double-logging per order.
type CouponUsage struct {
	ID                 uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	CouponID           uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_coupon_order" json:"coupon_id"`
	OrderID            uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_coupon_order" json:"order_id"`
	UserID             uuid.UUID       `gorm:"type:uuid;not null" json:"user_id"`
	DiscountAmount     decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"discount_amount"`
	DiscountType       string          `gorm:"size:50;not null" json:"discount_type"`
	DiscountValue      decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"discount_value"`
	OrderAmount        decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"order_amount"`
	IsValid            bool            `gorm:"not null;default:true" json:"is_valid"`
	InvalidatedAt      *time.Time      `json:"invalidated_at,omitempty"`
	InvalidationReason *string         `gorm:"size:500" json:"invalidation_reason,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
}

// BeforeCreate assigns a UUID v7 primary key when ID is zero.
func (cu *CouponUsage) BeforeCreate(tx *gorm.DB) error {
	if cu.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	cu.ID = id
	return nil
}

// TableName overrides the GORM default so the table is named coupon_usages.
func (cu *CouponUsage) TableName() string {
	return "coupon_usages"
}

// Coupon is a simplified promotion record used when applying discounts to a cart.
type Coupon struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	Code           string          `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name           string          `gorm:"size:255;not null" json:"name"`
	Type           string          `gorm:"size:50;not null" json:"type"` // percentage, fixed, shipping
	Value          decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"value"`
	MinOrderAmount decimal.Decimal `gorm:"type:decimal(15,2);not null;default:0" json:"min_order_amount"`
	MaxDiscount    *decimal.Decimal `gorm:"type:decimal(15,2)" json:"max_discount"`
	UsageLimit     *int            `json:"usage_limit"`
	UsagePerUser   int             `gorm:"not null;default:1" json:"usage_per_user"`
	UsedCount      int             `gorm:"not null;default:0" json:"used_count"`
	ValidFrom      time.Time       `json:"valid_from"`
	ValidUntil     time.Time       `json:"valid_until"`
	IsActive       bool            `gorm:"not null;default:true" json:"is_active"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
}

// BeforeCreate assigns a UUID v7 primary key when ID is zero.
func (c *Coupon) BeforeCreate(tx *gorm.DB) error {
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
