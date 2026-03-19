package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProductVariant struct {
	ID              uuid.UUID  `json:"id"`
	ProductID       uuid.UUID  `json:"product_id"`
	VendorID        uuid.UUID  `json:"vendor_id"`
	SKU             *string    `json:"sku"`
	Name            string     `json:"name"`
	Options         []byte     `json:"-"` // JSONB
	Price           *float64   `json:"price"`
	PriceAdjustment float64    `json:"price_adjustment"`
	StockQuantity   int        `json:"stock_quantity"`
	StockStatus     string     `json:"stock_status"`
	ImageURL        *string    `json:"image_url"`
	IsActive        bool       `json:"is_active"`
	IsDefault       bool       `json:"is_default"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
