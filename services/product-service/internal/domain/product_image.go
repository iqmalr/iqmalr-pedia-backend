package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductImage struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"product_id"`
	VariantID    *uuid.UUID     `gorm:"type:uuid;index" json:"variant_id"`
	ImageURL     string         `gorm:"not null;size:500" json:"image_url"`
	ThumbnailURL *string        `gorm:"size:500" json:"thumbnail_url"`
	AltText      *string        `gorm:"size:255" json:"alt_text"`
	Position     int            `gorm:"not null;default:0" json:"position"`
	IsPrimary    bool           `gorm:"not null;default:false" json:"is_primary"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ProductImage) TableName() string {
	return "product_images"
}
