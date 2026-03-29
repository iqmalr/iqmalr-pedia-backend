package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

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
