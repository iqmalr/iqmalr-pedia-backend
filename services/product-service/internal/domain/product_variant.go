package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductVariant struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"product_id"`
	VendorID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"vendor_id"`
	SKU             *string        `gorm:"size:100" json:"sku"`
	Name            string         `gorm:"not null;size:255" json:"name"`
	Options         []byte         `gorm:"type:jsonb" json:"-"`
	Price           *float64       `gorm:"type:decimal(15,2)" json:"price"`
	PriceAdjustment float64        `gorm:"type:decimal(15,2);not null;default:0" json:"price_adjustment"`
	StockQuantity   int            `gorm:"not null;default:0" json:"stock_quantity"`
	StockStatus     string         `gorm:"type:stock_status;not null;default:in_stock" json:"stock_status"`
	ImageURL        *string        `gorm:"size:500" json:"image_url"`
	IsActive        bool           `gorm:"not null;default:true" json:"is_active"`
	IsDefault       bool           `gorm:"not null;default:false" json:"is_default"`
	CreatedAt       time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ProductVariant) TableName() string {
	return "product_variants"
}
