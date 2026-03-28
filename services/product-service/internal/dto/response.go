package dto

import (
	"time"

	"github.com/google/uuid"
)

type CategoryResponse struct {
	ID            uuid.UUID  `json:"id"`
	ParentID      *uuid.UUID `json:"parent_id"`
	Name          string     `json:"name"`
	Slug          string     `json:"slug"`
	Description   *string    `json:"description"`
	IconURL       *string    `json:"icon_url,omitempty"`
	ImageURL      *string    `json:"image_url,omitempty"`
	Level         int        `json:"level"`
	Path          *string    `json:"path,omitempty"`
	SortOrder     int        `json:"sort_order"`
	IsActive      bool       `json:"is_active"`
	IsFeatured    bool       `json:"is_featured"`
	ProductCount  int        `json:"product_count"`
	ChildrenCount int        `json:"children_count"`
	CreatedAt     time.Time  `json:"created_at"`
}

type CategoryTreeNode struct {
	ID       uuid.UUID           `json:"id"`
	Name     string              `json:"name"`
	Slug     string              `json:"slug"`
	Level    int                 `json:"level"`
	Children []*CategoryTreeNode `json:"children"`
}

type CategoryDetailResponse struct {
	CategoryResponse
	Parent   *CategoryResponse   `json:"parent,omitempty"`
	Children []*CategoryResponse `json:"children,omitempty"`
}

type CategorySummary struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Slug string  `json:"slug"`
	Path *string `json:"path,omitempty"`
}

// VendorSummary for product list/detail (name, slug, rating from vendor service when integrated)
type VendorSummary struct {
	ID       string  `json:"id"`
	Name     string  `json:"name,omitempty"`
	Slug     string  `json:"slug,omitempty"`
	RatingAvg float64 `json:"rating_avg,omitempty"`
}

// PrimaryImageSummary for product list
type PrimaryImageSummary struct {
	ID        string  `json:"id,omitempty"`
	URL       string  `json:"url,omitempty"`
	Thumbnail string  `json:"thumbnail,omitempty"`
	AltText   string  `json:"alt_text,omitempty"`
}

// ProductListResponse for GET /products
type ProductListResponse struct {
	ID                 string              `json:"id"`
	VendorID           string              `json:"vendor_id"`
	Vendor             *VendorSummary      `json:"vendor,omitempty"`
	Name               string              `json:"name"`
	Slug               string              `json:"slug"`
	SKU                *string             `json:"sku,omitempty"`
	ShortDescription   *string             `json:"short_description,omitempty"`
	Price              float64             `json:"price"`
	ComparePrice       *float64            `json:"compare_price,omitempty"`
	DiscountPercentage int                 `json:"discount_percentage,omitempty"`
	Stock              int                 `json:"stock"`
	StockStatus        string              `json:"stock_status"`
	Status             string              `json:"status"`
	IsPublished        bool                `json:"is_published"`
	IsFeatured         bool                `json:"is_featured"`
	RatingAvg          float64             `json:"rating_avg"`
	ReviewCount        int                 `json:"review_count"`
	SoldCount          int                 `json:"sold_count"`
	PrimaryImage       *PrimaryImageSummary `json:"primary_image,omitempty"`
	Categories         []CategorySummary   `json:"categories,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
}

// Pagination for list responses
type Pagination struct {
	Total       int64   `json:"total"`
	Page        int     `json:"page"`
	Limit       int     `json:"limit"`
	TotalPages  int     `json:"total_pages"`
	NextCursor  *string  `json:"next_cursor,omitempty"`
}

// ProductImageDetail for product detail gallery
type ProductImageDetail struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Medium    string `json:"medium,omitempty"`
	AltText   string `json:"alt_text,omitempty"`
	SortOrder int    `json:"sort_order"`
	IsPrimary bool   `json:"is_primary"`
}

// ProductVariantDetail for product detail variants
type ProductVariantDetail struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	SKU         *string           `json:"sku,omitempty"`
	Price       float64           `json:"price"`
	Stock       int               `json:"stock"`
	IsAvailable bool              `json:"is_available"`
	Options     map[string]string `json:"options,omitempty"`
	ImageURL    string            `json:"image_url,omitempty"`
}

// ProductVariantItem for GET /products/:id/variants and variant mutations
type ProductVariantItem struct {
	ID              string            `json:"id"`
	ProductID       string            `json:"product_id"`
	Name            string            `json:"name"`
	SKU             *string           `json:"sku,omitempty"`
	Price           float64           `json:"price"`
	PriceAdjustment float64           `json:"price_adjustment"`
	Stock           int               `json:"stock"`
	IsAvailable     bool              `json:"is_available"`
	Options         map[string]string `json:"options,omitempty"`
	ImageURL        string            `json:"image_url,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
}

// ProductImageItem for GET /products/:id/images lists
type ProductImageItem struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Medium    string `json:"medium,omitempty"`
	AltText   string `json:"alt_text,omitempty"`
	SortOrder int    `json:"sort_order"`
	IsPrimary bool   `json:"is_primary"`
}

// ProductImageUploadedData for POST /products/:id/images (201)
type ProductImageUploadedData struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Medium    string `json:"medium,omitempty"`
	AltText   string `json:"alt_text,omitempty"`
	IsPrimary bool   `json:"is_primary"`
}

// AttributeItem for product specs
type AttributeItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ProductDetailResponse struct {
	ID                 string                  `json:"id"`
	VendorID           string                  `json:"vendor_id"`
	Vendor             *VendorSummary          `json:"vendor,omitempty"`
	Name               string                  `json:"name"`
	Slug               string                  `json:"slug"`
	SKU                *string                 `json:"sku,omitempty"`
	Description        *string                 `json:"description,omitempty"`
	ShortDescription   *string                 `json:"short_description,omitempty"`
	Price              float64                 `json:"price"`
	ComparePrice       *float64                `json:"compare_price,omitempty"`
	DiscountPercentage int                     `json:"discount_percentage,omitempty"`
	CostPrice          *float64                `json:"cost_per_item,omitempty"`
	Stock              int                     `json:"stock"`
	StockStatus        string                  `json:"stock_status"`
	LowStockThreshold  int                     `json:"low_stock_threshold,omitempty"`
	TrackInventory     bool                    `json:"track_inventory"`
	AllowBackorder     bool                    `json:"allow_backorder"`
	Weight             *float64                `json:"weight,omitempty"`
	WeightUnit         string                  `json:"weight_unit,omitempty"`
	Length             *float64                `json:"length,omitempty"`
	Width              *float64                `json:"width,omitempty"`
	Height             *float64                `json:"height,omitempty"`
	DimensionUnit      string                  `json:"dimension_unit,omitempty"`
	Status             string                  `json:"status"`
	IsFeatured         bool                    `json:"is_featured"`
	PublishedAt        *time.Time               `json:"published_at,omitempty"`
	MetaTitle          *string                 `json:"meta_title,omitempty"`
	MetaDescription    *string                 `json:"meta_description,omitempty"`
	Tags               []string                `json:"tags,omitempty"`
	RatingAvg          float64                 `json:"rating_avg"`
	ReviewCount        int                     `json:"review_count"`
	ViewCount          int                     `json:"view_count"`
	SoldCount          int                     `json:"sold_count"`
	Categories         []CategorySummary       `json:"categories,omitempty"`
	Images             []ProductImageDetail    `json:"images,omitempty"`
	Variants           []ProductVariantDetail  `json:"variants,omitempty"`
	Attributes         []AttributeItem         `json:"attributes,omitempty"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
}
