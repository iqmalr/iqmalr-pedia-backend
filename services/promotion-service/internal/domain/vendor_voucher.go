package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VendorVoucher struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	VendorID      uuid.UUID      `gorm:"type:uuid;not null" json:"vendorId"`
	Code          string         `gorm:"type:varchar(20);uniqueIndex" json:"code"`
	Name          string         `gorm:"type:varchar(255);not null" json:"name"`
	Description   *string        `gorm:"type:text" json:"description,omitempty"`
	Type          string         `gorm:"type:vendor_voucher_type;not null;default:'percentage'" json:"type"`
	Value         float64        `gorm:"type:decimal(15,2);not null" json:"value"`
	MaxDiscount   *float64       `gorm:"type:decimal(15,2)" json:"maxDiscount,omitempty"`
	MinOrderValue float64        `gorm:"type:decimal(15,2);not null;default:0" json:"minOrderValue"`
	ApplicableTo  string         `gorm:"type:vendor_voucher_applicable;not null;default:'all_products'" json:"applicableTo"`
	UsageLimit    *int           `gorm:"type:integer" json:"usageLimit,omitempty"`
	UsageCount    int            `gorm:"type:integer;not null;default:0" json:"usageCount"`
	UsagePerUser  int            `gorm:"type:integer;not null;default:1" json:"usagePerUser"`
	StartDate     time.Time      `gorm:"type:timestamptz;not null" json:"startDate"`
	EndDate       time.Time      `gorm:"type:timestamptz;not null" json:"endDate"`
	Status        string         `gorm:"type:vendor_voucher_status;not null;default:'active'" json:"status"`
	IsPublic      bool           `gorm:"type:boolean;not null;default:true" json:"isPublic"`
	CreatedAt     time.Time      `gorm:"type:timestamptz;not null" json:"createdAt"`
	UpdatedAt     time.Time      `gorm:"type:timestamptz;not null" json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	Products []VendorVoucherProduct `gorm:"foreignKey:VoucherID" json:"products,omitempty"`
}

func (VendorVoucher) TableName() string { return "vendor_vouchers" }

type VendorVoucherProduct struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	VoucherID uuid.UUID `gorm:"type:uuid;not null" json:"voucherId"`
	ProductID uuid.UUID `gorm:"type:uuid;not null" json:"productId"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null" json:"createdAt"`
}

func (VendorVoucherProduct) TableName() string { return "vendor_voucher_products" }

type VendorVoucherUsage struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	VoucherID       uuid.UUID `gorm:"type:uuid;not null" json:"voucherId"`
	UserID          uuid.UUID `gorm:"type:uuid;not null" json:"userId"`
	OrderID         uuid.UUID `gorm:"type:uuid;not null" json:"orderId"`
	VendorID        uuid.UUID `gorm:"type:uuid;not null" json:"vendorId"`
	DiscountAmount  float64   `gorm:"type:decimal(15,2);not null" json:"discountAmount"`
	OrderValue      float64   `gorm:"type:decimal(15,2);not null" json:"orderValue"`
	AppliedProducts JSON      `gorm:"type:jsonb;default:'[]'" json:"appliedProducts"`
	UsedAt          time.Time `gorm:"type:timestamptz;not null" json:"usedAt"`
	CreatedAt       time.Time `gorm:"type:timestamptz;not null" json:"createdAt"`
}

func (VendorVoucherUsage) TableName() string { return "vendor_voucher_usages" }
