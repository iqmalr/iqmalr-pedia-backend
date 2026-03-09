package domain

import (
	"time"

	"github.com/google/uuid"
)

type Category struct {
	ID             uuid.UUID  `json:"id"`
	ParentID       *uuid.UUID `json:"parent_id"`
	Name           string     `json:"name"`
	Slug           string     `json:"slug"`
	Description    *string    `json:"description"`
	IconURL        *string    `json:"icon_url"`
	ImageURL       *string    `json:"image_url"`
	Level          int        `json:"level"`
	Path           *string    `json:"path"`
	Position       int        `json:"position"`
	IsActive       bool       `json:"is_active"`
	IsFeatured     bool       `json:"is_featured"`
	MetaTitle      *string    `json:"meta_title"`
	MetaDescription *string   `json:"meta_description"`
	TotalProducts  int        `json:"total_products"`
	TotalChildren  int        `json:"total_children"`
	Metadata       []byte     `json:"-"` // JSONB
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-"`
}

// CategoryTree node for GET /categories/tree
type CategoryTree struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Slug     string          `json:"slug"`
	Level    int             `json:"level"`
	Children []*CategoryTree `json:"children"`
}
