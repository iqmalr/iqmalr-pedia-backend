package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/service"
)

type CategoryHandler struct {
	svc *service.CategoryService
}

func NewCategoryHandler(svc *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

// List categories (optional filters: parent_id, level, is_active, sort, order)
func (h *CategoryHandler) List(c *gin.Context) {
	var parentID *uuid.UUID
	if p := c.Query("parent_id"); p != "" {
		id, err := uuid.Parse(p)
		if err != nil {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid parent_id")
			return
		}
		parentID = &id
	}
	var level *int
	if l := c.Query("level"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil || n < 0 || n > 4 {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid level")
			return
		}
		level = &n
	}
	var isActive *bool
	if a := c.Query("is_active"); a != "" {
		b := a == "true" || a == "1"
		isActive = &b
	}
	sort := c.DefaultQuery("sort", "position")
	order := c.DefaultQuery("order", "asc")
	list, err := h.svc.List(c.Request.Context(), parentID, level, isActive, sort, order)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Categories retrieved successfully", gin.H{"categories": list})
}

// GetTree returns category tree
func (h *CategoryHandler) GetTree(c *gin.Context) {
	activeOnly := c.Query("is_active") != "false"
	tree, err := h.svc.GetTree(c.Request.Context(), activeOnly)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Category tree retrieved successfully", gin.H{"categories": tree})
}

// GetByID returns category by ID
func (h *CategoryHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid category id")
		return
	}
	cat, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Category not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Category retrieved successfully", cat)
}

// GetBySlug returns category by slug
func (h *CategoryHandler) GetBySlug(c *gin.Context) {
	slugStr := c.Param("slug")
	if slugStr == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "slug required")
		return
	}
	cat, err := h.svc.GetBySlug(c.Request.Context(), slugStr)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Category not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Category retrieved successfully", cat)
}

// Create category (Admin)
func (h *CategoryHandler) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	cat, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "parent category not found")
			return
		}
		if err == service.ErrCategorySlugExists {
			ErrorResponse(c, http.StatusConflict, "CONFLICT", "Category with this name/slug already exists")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Category created successfully", gin.H{
		"id":     cat.ID,
		"name":   cat.Name,
		"slug":   cat.Slug,
		"level":  cat.Level,
		"path":   cat.Path,
	})
}

// Update category (Admin)
func (h *CategoryHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid category id")
		return
	}
	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	cat, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Category not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Category updated successfully", categoryToDTO(cat))
}

// Delete category (Admin)
func (h *CategoryHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid category id")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if err == service.ErrCategoryNotFound {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Category not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Category deleted successfully", nil)
}

func categoryToDTO(c *domain.Category) *dto.CategoryResponse {
	return &dto.CategoryResponse{
		ID:             c.ID,
		ParentID:       c.ParentID,
		Name:           c.Name,
		Slug:           c.Slug,
		Description:    c.Description,
		IconURL:        c.IconURL,
		ImageURL:       c.ImageURL,
		Level:          c.Level,
		Path:           c.Path,
		SortOrder:      c.Position,
		IsActive:       c.IsActive,
		IsFeatured:     c.IsFeatured,
		ProductCount:   c.TotalProducts,
		ChildrenCount:  c.TotalChildren,
		CreatedAt:      c.CreatedAt,
	}
}
