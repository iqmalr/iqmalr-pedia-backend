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
	ChildrenCount int       `json:"children_count"`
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
