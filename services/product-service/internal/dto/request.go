package dto

import "github.com/google/uuid"

type CreateCategoryRequest struct {
	ParentID   *uuid.UUID `json:"parent_id"`
	Name       string     `json:"name" binding:"required,min=2,max=255"`
	Description *string   `json:"description"`
	IconURL    *string    `json:"icon_url"`
	ImageURL   *string    `json:"image_url"`
	Position   int        `json:"position"`
	IsActive   *bool      `json:"is_active"`
	IsFeatured *bool      `json:"is_featured"`
}

type UpdateCategoryRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	IconURL     *string `json:"icon_url"`
	ImageURL    *string `json:"image_url"`
	Position    *int    `json:"position"`
	IsActive    *bool   `json:"is_active"`
	IsFeatured  *bool   `json:"is_featured"`
}
