package domain

import (
	"time"

	"github.com/google/uuid"
)

type Voucher struct {
	ID                    uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Code                  string     `gorm:"type:varchar(50);uniqueIndex" json:"code"`
	UserID                uuid.UUID  `gorm:"type:uuid;not null" json:"userId"`
	Name                  string     `gorm:"type:varchar(255);not null" json:"name"`
	Description           *string    `gorm:"type:text" json:"description,omitempty"`
	Type                  string     `gorm:"type:voucher_type;not null;default:'percentage'" json:"type"`
	Value                 float64    `gorm:"type:decimal(15,2);not null" json:"value"`
	MaxDiscount           *float64   `gorm:"type:decimal(15,2)" json:"maxDiscount,omitempty"`
	MinOrderValue         float64    `gorm:"type:decimal(15,2);default:0" json:"minOrderValue"`
	ApplicableProductIDs  JSON       `gorm:"type:jsonb;default:'[]'" json:"applicableProductIds"`
	ApplicableCategoryIDs JSON       `gorm:"type:jsonb;default:'[]'" json:"applicableCategoryIds"`
	ApplicableVendorIDs   JSON       `gorm:"type:jsonb;default:'[]'" json:"applicableVendorIds"`
	Source                string     `gorm:"type:voucher_source;not null;default:'manual'" json:"source"`
	SourceRefID           *uuid.UUID `gorm:"type:uuid" json:"sourceRefId,omitempty"`
	StartDate             time.Time  `gorm:"type:timestamptz;not null" json:"startDate"`
	EndDate               time.Time  `gorm:"type:timestamptz;not null" json:"endDate"`
	Status                string     `gorm:"type:voucher_status;not null;default:'active'" json:"status"`
	UsedAt                *time.Time `gorm:"type:timestamptz" json:"usedAt,omitempty"`
	OrderID               *uuid.UUID `gorm:"type:uuid" json:"orderId,omitempty"`
	BonusPoints           int        `gorm:"type:integer;default:0" json:"bonusPoints"`
	CashbackAmount        float64    `gorm:"type:decimal(15,2);default:0" json:"cashbackAmount"`
	CreatedBy             *uuid.UUID `gorm:"type:uuid" json:"createdBy,omitempty"`
	CreatedAt             time.Time  `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt             time.Time  `gorm:"type:timestamptz;not null" json:"updatedAt"`
}

func (Voucher) TableName() string { return "vouchers" }
