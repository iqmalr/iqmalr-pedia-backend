package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProductReview struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"product_id"`
	UserID             uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	VendorID           uuid.UUID  `gorm:"type:uuid;not null" json:"vendor_id"`
	OrderID            *uuid.UUID `gorm:"type:uuid" json:"order_id"`
	Rating             int        `gorm:"not null" json:"rating"`
	Title              *string    `gorm:"size:200" json:"title"`
	Content            string     `gorm:"type:text;not null" json:"content"`
	Pros               []byte     `gorm:"type:jsonb;default:'[]'" json:"-"`
	Cons               []byte     `gorm:"type:jsonb;default:'[]'" json:"-"`
	IsVerifiedPurchase bool       `gorm:"not null;default:false" json:"is_verified_purchase"`
	IsAnonymous        bool       `gorm:"not null;default:false" json:"is_anonymous"`
	Status             string     `gorm:"type:review_status;not null;default:pending" json:"status"`
	HelpfulCount       int        `gorm:"not null;default:0" json:"helpful_count"`
	NotHelpfulCount    int        `gorm:"not null;default:0" json:"not_helpful_count"`
	VendorResponse     *string    `gorm:"type:text" json:"vendor_response"`
	VendorRespondedAt  *time.Time `json:"vendor_responded_at"`
	CreatedAt          time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt          *time.Time `gorm:"index" json:"-"`
}

func (ProductReview) TableName() string {
	return "product_reviews"
}

type ProductReviewImage struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ReviewID     uuid.UUID `gorm:"type:uuid;not null;index" json:"review_id"`
	ImageURL     string    `gorm:"type:text;not null" json:"image_url"`
	ThumbnailURL *string   `gorm:"type:text" json:"thumbnail_url"`
	Position     int       `gorm:"not null;default:0" json:"position"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (ProductReviewImage) TableName() string {
	return "product_review_images"
}

type ProductReviewHelpful struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ReviewID  uuid.UUID `gorm:"type:uuid;not null;index" json:"review_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	IsHelpful bool      `gorm:"not null;default:true" json:"is_helpful"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (ProductReviewHelpful) TableName() string {
	return "product_review_helpful"
}
