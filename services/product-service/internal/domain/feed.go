package domain

import (
	"time"

	"github.com/google/uuid"
)

// ProductView tracks which products a user has viewed (for recently_viewed feed section).
type ProductView struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	ProductID uuid.UUID `gorm:"type:uuid;not null" json:"product_id"`
	ViewedAt  time.Time `gorm:"not null;default:NOW()" json:"viewed_at"`
}

func (ProductView) TableName() string { return "product_views" }

// FeedProduct is a simplified product representation for feed responses.
// It avoids loading full product details for performance.
type FeedProduct struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Price        float64   `json:"price"`
	ComparePrice *float64  `json:"compare_price,omitempty"`
	RatingAvg    float64   `json:"rating_avg"`
	ReviewCount  int       `json:"review_count"`
	SoldCount    int       `json:"sold_count"`
	StockStatus  string    `json:"stock_status"`
	VendorID     uuid.UUID `json:"-"`
	VendorName   string    `json:"vendor_name"`
	VendorSlug   string    `json:"vendor_slug"`
	PrimaryImage string    `json:"primary_image"`
	CategoryID   *uuid.UUID `json:"-"`
	CreatedAt    time.Time `json:"-"`
}
