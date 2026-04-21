package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProductAttribute struct {
	ID            uuid.UUID `json:"id"`
	ProductID     uuid.UUID `json:"product_id"`
	AttributeKey  string    `json:"attribute_key"`
	AttributeValue string   `json:"attribute_value"`
	DisplayName   *string  `json:"display_name"`
	SortOrder     int      `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
