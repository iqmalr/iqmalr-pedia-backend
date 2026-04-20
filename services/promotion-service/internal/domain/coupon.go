package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Coupon struct {
	ID                      uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Code                    string         `gorm:"type:varchar(50);uniqueIndex" json:"code"`
	Name                    string         `gorm:"type:varchar(255);not null" json:"name"`
	Description             *string        `gorm:"type:text" json:"description,omitempty"`
	Type                    string         `gorm:"type:coupon_type;not null;default:'percentage'" json:"type"`
	Value                   float64        `gorm:"type:decimal(15,2);not null" json:"value"`
	MaxDiscount             *float64       `gorm:"type:decimal(15,2)" json:"maxDiscount,omitempty"`
	MinOrderValue           float64        `gorm:"type:decimal(15,2);not null;default:0" json:"minOrderValue"`
	UsageLimit              *int           `gorm:"type:integer" json:"usageLimit,omitempty"`
	UsageCount              int            `gorm:"type:integer;not null;default:0" json:"usageCount"`
	UsagePerUser            int            `gorm:"type:integer;not null;default:1" json:"usagePerUser"`
	ApplicableType          string         `gorm:"type:coupon_applicable_type;not null;default:'all'" json:"applicableType"`
	ApplicableIDs           JSON           `gorm:"type:jsonb;default:'[]'" json:"applicableIds"`
	StartDate               time.Time      `gorm:"type:timestamptz;not null" json:"startDate"`
	EndDate                 time.Time      `gorm:"type:timestamptz;not null" json:"endDate"`
	Status                  string         `gorm:"type:coupon_status;not null;default:'draft'" json:"status"`
	IsFirstPurchase         bool           `gorm:"type:boolean;not null;default:false" json:"isFirstPurchase"`
	IsPublic                bool           `gorm:"type:boolean;not null;default:true" json:"isPublic"`
	IsStackable             bool           `gorm:"type:boolean;not null;default:false" json:"isStackable"`
	ApplicableRegions       JSON           `gorm:"type:jsonb;default:'[]'" json:"applicableRegions"`
	ApplicablePaymentMethods JSON          `gorm:"type:jsonb;default:'[]'" json:"applicablePaymentMethods"`
	CreatedBy               *uuid.UUID     `gorm:"type:uuid" json:"createdBy,omitempty"`
	CreatedAt               time.Time      `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt               time.Time      `gorm:"type:timestamptz;not null" json:"updatedAt"`
	DeletedAt               gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Coupon) TableName() string { return "coupons" }

type CouponUsage struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CouponID        uuid.UUID  `gorm:"type:uuid;not null" json:"couponId"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null" json:"userId"`
	OrderID         uuid.UUID  `gorm:"type:uuid;not null" json:"orderId"`
	DiscountAmount  float64    `gorm:"type:decimal(15,2);not null" json:"discountAmount"`
	OrderValue      float64    `gorm:"type:decimal(15,2);not null" json:"orderValue"`
	AppliedProducts JSON       `gorm:"type:jsonb;default:'[]'" json:"appliedProducts"`
	IPAddress       *string    `gorm:"type:varchar(45)" json:"ipAddress,omitempty"`
	UserAgent       *string    `gorm:"type:text" json:"userAgent,omitempty"`
	UsedAt          time.Time  `gorm:"type:timestamptz;not null" json:"usedAt"`
	CreatedAt       time.Time  `gorm:"type:timestamptz;not null" json:"createdAt"`
	Coupon          *Coupon    `gorm:"foreignKey:CouponID" json:"coupon,omitempty"`
}

func (CouponUsage) TableName() string { return "coupon_usages" }
