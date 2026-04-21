package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product struct {
	ID                uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CategoryID        *uuid.UUID     `gorm:"type:uuid;index" json:"category_id"`
	VendorID          uuid.UUID      `gorm:"type:uuid;not null;index" json:"vendor_id"`
	Name              string         `gorm:"not null" json:"name"`
	Slug              string         `gorm:"not null" json:"slug"`
	SKU               *string        `json:"sku"`
	Description       *string        `gorm:"type:text" json:"description"`
	ShortDesc         *string        `gorm:"size:500" json:"short_desc"`
	Price             float64        `gorm:"type:decimal(15,2);not null" json:"price"`
	ComparePrice      *float64       `gorm:"type:decimal(15,2)" json:"compare_price"`
	CostPrice         *float64       `gorm:"type:decimal(15,2)" json:"cost_price"`
	Currency          string         `gorm:"size:3;not null;default:IDR" json:"currency"`
	StockQuantity     int            `gorm:"not null;default:0" json:"stock_quantity"`
	StockStatus       string         `gorm:"type:stock_status;not null;default:in_stock" json:"stock_status"`
	LowStockThreshold int            `gorm:"default:5" json:"low_stock_threshold"`
	TrackInventory    bool           `gorm:"not null;default:true" json:"track_inventory"`
	AllowBackorder    bool           `gorm:"not null;default:false" json:"allow_backorder"`
	Weight            *float64       `gorm:"type:decimal(8,2)" json:"weight"`
	WeightUnit        string         `gorm:"size:10;default:kg" json:"weight_unit"`
	Dimensions        []byte         `gorm:"type:jsonb" json:"-"`
	Status            string         `gorm:"type:product_status;not null;default:draft" json:"status"`
	IsFeatured        bool           `gorm:"not null;default:false" json:"is_featured"`
	IsDigital         bool           `gorm:"not null;default:false" json:"is_digital"`
	RequiresShipping  bool           `gorm:"not null;default:true" json:"requires_shipping"`
	Brand             *string        `json:"brand"`
	Tags              []byte         `gorm:"type:jsonb" json:"-"`
	MetaTitle         *string        `gorm:"size:60" json:"meta_title"`
	MetaDescription   *string        `gorm:"size:160" json:"meta_description"`
	MetaKeywords      *string        `gorm:"type:text" json:"meta_keywords"`
	RatingAvg         float64        `gorm:"type:decimal(3,2);not null;default:0" json:"rating_avg"`
	TotalReviews      int            `gorm:"not null;default:0" json:"total_reviews"`
	TotalSold         int            `gorm:"not null;default:0" json:"total_sold"`
	ViewCount         int            `gorm:"not null;default:0" json:"view_count"`
	WishlistCount     int            `gorm:"not null;default:0" json:"wishlist_count"`
	ShippingInfo      []byte         `gorm:"type:jsonb" json:"-"`
	Metadata          []byte         `gorm:"type:jsonb" json:"-"`
	ModerationStatus    string     `gorm:"not null;default:pending" json:"moderation_status"`
	ModerationNotes     *string    `gorm:"type:text" json:"moderation_notes"`
	ModeratedByAdminID  *uuid.UUID `gorm:"type:uuid" json:"moderated_by_admin_id"`
	ModeratedAt         *time.Time `json:"moderated_at"`
	RejectedReason      *string    `gorm:"type:text" json:"rejected_reason"`
	ApprovedBy          *uuid.UUID `gorm:"type:uuid" json:"approved_by"`
	ApprovedAt          *time.Time `json:"approved_at"`
	PublishedAt         *time.Time `json:"published_at"`
	CreatedAt         time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}
