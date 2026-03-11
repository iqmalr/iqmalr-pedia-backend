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

type ProductDetailResponse struct {
	ID                 string            `json:"id"`
	VendorID           string            `json:"vendor_id"`
	Name               string            `json:"name"`
	Slug               string            `json:"slug"`
	SKU                *string           `json:"sku,omitempty"`
	Description        *string           `json:"description,omitempty"`
	ShortDescription   *string           `json:"short_description,omitempty"`
	Price              float64           `json:"price"`
	ComparePrice       *float64          `json:"compare_price,omitempty"`
	DiscountPercentage int               `json:"discount_percentage,omitempty"`
	CostPrice          *float64          `json:"cost_per_item,omitempty"`
	Stock              int               `json:"stock"`
	StockStatus        string            `json:"stock_status"`
	LowStockThreshold  int               `json:"low_stock_threshold,omitempty"`
	TrackInventory     bool              `json:"track_inventory"`
	AllowBackorder     bool              `json:"allow_backorder"`
	Weight             *float64          `json:"weight,omitempty"`
	WeightUnit         string            `json:"weight_unit,omitempty"`
	Status             string            `json:"status"`
	IsFeatured         bool              `json:"is_featured"`
	PublishedAt        *time.Time        `json:"published_at,omitempty"`
	MetaTitle          *string           `json:"meta_title,omitempty"`
	MetaDescription    *string           `json:"meta_description,omitempty"`
	Tags               []string          `json:"tags,omitempty"`
	RatingAvg          float64           `json:"rating_avg"`
	ReviewCount        int               `json:"review_count"`
	ViewCount          int               `json:"view_count"`
	SoldCount          int               `json:"sold_count"`
	Categories         []CategorySummary `json:"categories,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
}
