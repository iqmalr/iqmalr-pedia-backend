package domain

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID                uuid.UUID  `json:"id"`
	CategoryID        *uuid.UUID `json:"category_id"`
	VendorID          uuid.UUID  `json:"vendor_id"`
	Name              string     `json:"name"`
	Slug              string     `json:"slug"`
	SKU               *string    `json:"sku"`
	Description       *string    `json:"description"`
	ShortDesc         *string    `json:"short_desc"`
	Price             float64    `json:"price"`
	ComparePrice      *float64   `json:"compare_price"`
	CostPrice         *float64   `json:"cost_price"`
	Currency          string     `json:"currency"`
	StockQuantity     int        `json:"stock_quantity"`
	StockStatus       string     `json:"stock_status"`
	LowStockThreshold int        `json:"low_stock_threshold"`
	TrackInventory    bool       `json:"track_inventory"`
	AllowBackorder    bool       `json:"allow_backorder"`
	Weight            *float64   `json:"weight"`
	WeightUnit        string     `json:"weight_unit"`
	Dimensions        []byte     `json:"-"`
	Status            string     `json:"status"`
	IsFeatured        bool       `json:"is_featured"`
	IsDigital         bool       `json:"is_digital"`
	RequiresShipping  bool       `json:"requires_shipping"`
	Brand             *string    `json:"brand"`
	Tags              []byte     `json:"-"`
	MetaTitle         *string    `json:"meta_title"`
	MetaDescription   *string    `json:"meta_description"`
	MetaKeywords      *string    `json:"meta_keywords"`
	RatingAvg         float64    `json:"rating_avg"`
	TotalReviews      int        `json:"total_reviews"`
	TotalSold         int        `json:"total_sold"`
	ViewCount         int        `json:"view_count"`
	WishlistCount     int        `json:"wishlist_count"`
	ShippingInfo      []byte     `json:"-"`
	Metadata          []byte     `json:"-"`
	RejectedReason    *string    `json:"rejected_reason"`
	ApprovedBy        *uuid.UUID `json:"approved_by"`
	ApprovedAt        *time.Time `json:"approved_at"`
	PublishedAt       *time.Time `json:"published_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"-"`
}
