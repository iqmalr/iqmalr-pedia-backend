package handler

import (
	"net/http"
	"strconv"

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

func (h *ProductHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")

	var vendorID, categoryID *uuid.UUID
	if v := c.Query("vendor_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			vendorID = &id
		}
	}
	if v := c.Query("category_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			categoryID = &id
		}
	}

	var minPrice, maxPrice *float64
	if v := c.Query("min_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			minPrice = &f
		}
	}
	if v := c.Query("max_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			maxPrice = &f
		}
	}

	var status *string
	if v := c.Query("status"); v != "" {
		status = &v
	}
	var isFeatured, isPublished *bool
	if v := c.Query("is_featured"); v != "" {
		b := v == "true" || v == "1"
		isFeatured = &b
	}
	if v := c.Query("is_published"); v != "" {
		b := v == "true" || v == "1"
		isPublished = &b
	}

	params := service.ListProductsParams{
		Page:        page,
		Limit:       limit,
		Search:      search,
		VendorID:    vendorID,
		CategoryID:  categoryID,
		MinPrice:    minPrice,
		MaxPrice:    maxPrice,
		Status:      status,
		IsFeatured:  isFeatured,
		IsPublished: isPublished,
		Sort:        sort,
		Order:       order,
	}

	products, pagination, err := h.svc.List(c.Request.Context(), params)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if products == nil {
		products = []*dto.ProductListResponse{}
	}
	SuccessResponse(c, http.StatusOK, "Products retrieved successfully", gin.H{
		"products":   products,
		"pagination": pagination,
	})
}

func (h *ProductHandler) ListByVendor(c *gin.Context) {
	vendorIDStr := c.Param("vendorId")
	vendorID, err := uuid.Parse(vendorIDStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor id")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	var categoryID *uuid.UUID
	if v := c.Query("category_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			categoryID = &id
		}
	}
	var minPrice, maxPrice *float64
	if v := c.Query("min_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			minPrice = &f
		}
	}
	if v := c.Query("max_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			maxPrice = &f
		}
	}
	var status *string
	if v := c.Query("status"); v != "" {
		status = &v
	}
	var isFeatured, isPublished *bool
	if v := c.Query("is_featured"); v != "" {
		b := v == "true" || v == "1"
		isFeatured = &b
	}
	if v := c.Query("is_published"); v != "" {
		b := v == "true" || v == "1"
		isPublished = &b
	}
	params := service.ListProductsParams{
		Page:        page,
		Limit:       limit,
		Search:      search,
		VendorID:    &vendorID,
		CategoryID:  categoryID,
		MinPrice:    minPrice,
		MaxPrice:    maxPrice,
		Status:      status,
		IsFeatured:  isFeatured,
		IsPublished: isPublished,
		Sort:        sort,
		Order:       order,
	}
	products, pagination, err := h.svc.List(c.Request.Context(), params)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if products == nil {
		products = []*dto.ProductListResponse{}
	}
	SuccessResponse(c, http.StatusOK, "Products retrieved successfully", gin.H{
		"products":   products,
		"pagination": pagination,
	})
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

func (h *ProductHandler) UpdateStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if err := h.svc.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Product status updated successfully", gin.H{"status": req.Status})
}

func (h *ProductHandler) Publish(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	p, err := h.svc.Publish(c.Request.Context(), id)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Product published successfully", gin.H{
		"id":            p.ID.String(),
		"is_published":  true,
		"published_at":  p.PublishedAt,
	})
}

func (h *ProductHandler) Unpublish(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	if err := h.svc.Unpublish(c.Request.Context(), id); err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Product unpublished successfully", nil)
}
