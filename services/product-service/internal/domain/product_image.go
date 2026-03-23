package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProductImage struct {
	ID           uuid.UUID  `json:"id"`
	ProductID    uuid.UUID  `json:"product_id"`
	VariantID    *uuid.UUID `json:"variant_id"`
	ImageURL     string     `json:"image_url"`
	ThumbnailURL *string    `json:"thumbnail_url"`
	AltText      *string    `json:"alt_text"`
	Position     int        `json:"position"`
	IsPrimary    bool       `json:"is_primary"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
