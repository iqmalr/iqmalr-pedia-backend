package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Category struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ParentID        *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id"`
	Name            string         `gorm:"not null" json:"name"`
	Slug            string         `gorm:"not null;uniqueIndex" json:"slug"`
	Description     *string        `gorm:"type:text" json:"description"`
	IconURL         *string        `gorm:"size:500" json:"icon_url"`
	ImageURL        *string        `gorm:"size:500" json:"image_url"`
	Level           int            `gorm:"not null;default:0" json:"level"`
	Path            *string        `gorm:"size:1000" json:"path"`
	Position        int            `gorm:"not null;default:0" json:"position"`
	IsActive        bool           `gorm:"not null;default:true" json:"is_active"`
	IsFeatured      bool           `gorm:"not null;default:false" json:"is_featured"`
	MetaTitle       *string        `gorm:"size:60" json:"meta_title"`
	MetaDescription *string        `gorm:"size:160" json:"meta_description"`
	TotalProducts   int            `gorm:"not null;default:0" json:"total_products"`
	TotalChildren   int            `gorm:"not null;default:0" json:"total_children"`
	Metadata        []byte         `gorm:"type:jsonb" json:"-"` // JSONB
	CreatedAt       time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// CategoryTree node for GET /categories/tree
type CategoryTree struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Slug     string          `json:"slug"`
	Level    int             `json:"level"`
	Children []*CategoryTree `json:"children"`
}
