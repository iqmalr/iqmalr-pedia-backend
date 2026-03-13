package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/service"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	p, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "category not found")
			return
		}
		if err == service.ErrProductSlugExists {
			ErrorResponse(c, http.StatusConflict, "SLUG_CONFLICT", "Product with this name/slug already exists for this vendor")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Product created successfully", gin.H{
		"id":         p.ID,
		"name":       p.Name,
		"slug":       p.Slug,
		"status":     p.Status,
		"created_at": p.CreatedAt,
	})
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	product, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Product retrieved successfully", product)
}

func (h *ProductHandler) GetBySlug(c *gin.Context) {
	slugStr := c.Param("slug")
	if slugStr == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "slug required")
		return
	}
	product, err := h.svc.GetBySlug(c.Request.Context(), slugStr)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Product retrieved successfully", product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	product, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if err == service.ErrCategoryNotFound {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "category not found")
			return
		}
		if err == service.ErrProductSlugExists {
			ErrorResponse(c, http.StatusConflict, "SLUG_CONFLICT", "Product with this name/slug already exists for this vendor")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Product updated successfully", product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Product deleted successfully", nil)
}
