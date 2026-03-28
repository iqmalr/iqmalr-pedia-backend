package dto

import "github.com/google/uuid"

type CreateCategoryRequest struct {
	ParentID    *uuid.UUID `json:"parent_id"`
	Name        string     `json:"name" binding:"required,min=2,max=255"`
	Description *string    `json:"description"`
	IconURL     *string    `json:"icon_url"`
	ImageURL    *string    `json:"image_url"`
	Position    int        `json:"position"`
	IsActive    *bool      `json:"is_active"`
	IsFeatured  *bool      `json:"is_featured"`
}

type UpdateCategoryRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	IconURL     *string `json:"icon_url"`
	ImageURL    *string `json:"image_url"`
	Position    *int    `json:"position"`
	IsActive    *bool   `json:"is_active"`
	IsFeatured  *bool   `json:"is_featured"`
}

// AttributeInput for product create/update
type AttributeInput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type CreateProductRequest struct {
	Name              string            `json:"name" binding:"required,min=3,max=255"`
	Description       *string           `json:"description"`
	ShortDescription  *string           `json:"short_description"`
	CategoryID        *string           `json:"category_id"`
	VendorID          string            `json:"vendor_id" binding:"required"`
	Price             float64           `json:"price" binding:"required,min=0"`
	ComparePrice      *float64          `json:"compare_price"`
	CostPrice         *float64          `json:"cost_price"`
	Stock             int               `json:"stock" binding:"min=0"`
	LowStockThreshold *int              `json:"low_stock_threshold"`
	SKU               *string           `json:"sku"`
	Weight            *float64          `json:"weight"`
	WeightUnit        *string           `json:"weight_unit"`
	Length            *float64          `json:"length"`
	Width             *float64          `json:"width"`
	Height            *float64          `json:"height"`
	DimensionUnit     *string           `json:"dimension_unit"`
	Status            *string           `json:"status"`
	IsFeatured        *bool             `json:"is_featured"`
	Brand             *string           `json:"brand"`
	MetaTitle         *string           `json:"meta_title"`
	MetaDescription   *string          `json:"meta_description"`
	Tags              []string          `json:"tags"`
	Attributes        []AttributeInput  `json:"attributes"`
}

// UpdateProductRequest for PUT /products/:id (partial update, all optional)
type UpdateProductRequest struct {
	Name              *string           `json:"name"`
	Description       *string           `json:"description"`
	ShortDescription  *string           `json:"short_description"`
	CategoryID        *string           `json:"category_id"`
	Price             *float64          `json:"price"`
	ComparePrice      *float64          `json:"compare_price"`
	CostPrice         *float64          `json:"cost_price"`
	Stock             *int              `json:"stock"`
	LowStockThreshold *int              `json:"low_stock_threshold"`
	SKU               *string           `json:"sku"`
	Weight            *float64          `json:"weight"`
	WeightUnit        *string           `json:"weight_unit"`
	Length            *float64          `json:"length"`
	Width             *float64          `json:"width"`
	Height            *float64          `json:"height"`
	DimensionUnit     *string           `json:"dimension_unit"`
	Status            *string           `json:"status"`
	IsFeatured        *bool             `json:"is_featured"`
	Brand             *string           `json:"brand"`
	MetaTitle         *string           `json:"meta_title"`
	MetaDescription   *string           `json:"meta_description"`
	Tags              []string          `json:"tags"`
	Attributes        []AttributeInput  `json:"attributes"`
}

// CreateVariantRequest for POST /products/:id/variants
type CreateVariantRequest struct {
	Name     string            `json:"name" binding:"required,min=1,max=255"`
	SKU      *string           `json:"sku"`
	Price    *float64          `json:"price"`
	Stock    int               `json:"stock" binding:"min=0"`
	Options  map[string]string `json:"options"`
	ImageURL *string           `json:"image_url"`
}

// UpdateVariantRequest for PUT /products/:id/variants/:variantId (partial)
type UpdateVariantRequest struct {
	Name            *string           `json:"name"`
	SKU             *string           `json:"sku"`
	Price           *float64          `json:"price"`
	PriceAdjustment *float64          `json:"price_adjustment"`
	Stock           *int              `json:"stock"`
	Options         map[string]string `json:"options"`
	ImageURL        *string           `json:"image_url"`
	IsActive        *bool             `json:"is_active"`
}

// UpdateProductImageRequest for PUT /products/:id/images/:imageId
type UpdateProductImageRequest struct {
	AltText   *string `json:"alt_text"`
	SortOrder *int    `json:"sort_order"`
	IsPrimary *bool   `json:"is_primary"`
}
