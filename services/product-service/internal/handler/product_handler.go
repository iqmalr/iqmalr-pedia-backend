package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/media"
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
		if err == service.ErrVendorNotActive {
			ErrorResponse(c, http.StatusForbidden, "VENDOR_NOT_ACTIVE", "Vendor is not approved or has been suspended.")
			return
		}
		if err == service.ErrVendorCheckFailed {
			ErrorResponse(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "vendor status check is temporarily unavailable")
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

// GetByVendorAndSlug handles GET /products/vendor/:vendorId/slug/:slug
// Resolves a product by vendor_id + slug — supports the /:vendorSlug/:productSlug FE URL pattern.
func (h *ProductHandler) GetByVendorAndSlug(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}
	slugStr := c.Param("slug")
	if slugStr == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "slug required")
		return
	}
	product, err := h.svc.GetByVendorAndSlug(c.Request.Context(), vendorID, slugStr)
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

func (h *ProductHandler) ListVariants(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	items, err := h.svc.ListVariants(c.Request.Context(), productID)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if items == nil {
		items = []dto.ProductVariantItem{}
	}
	SuccessResponse(c, http.StatusOK, "Variants retrieved successfully", gin.H{"variants": items})
}

func (h *ProductHandler) CreateVariant(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	var req dto.CreateVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.svc.CreateVariant(c.Request.Context(), productID, req)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if err == service.ErrVariantSKUExists {
			ErrorResponse(c, http.StatusConflict, "SKU_CONFLICT", "Variant SKU already exists for this vendor")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Variant created successfully", data)
}

func (h *ProductHandler) UpdateVariant(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	variantID, err := uuid.Parse(c.Param("variantId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid variant id")
		return
	}
	var req dto.UpdateVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.svc.UpdateVariant(c.Request.Context(), productID, variantID, req)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if err == service.ErrVariantNotFound {
			ErrorResponse(c, http.StatusNotFound, "VARIANT_NOT_FOUND", "Variant not found")
			return
		}
		if err == service.ErrVariantSKUExists {
			ErrorResponse(c, http.StatusConflict, "SKU_CONFLICT", "Variant SKU already exists for this vendor")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Variant updated successfully", data)
}

func (h *ProductHandler) DeleteVariant(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	variantID, err := uuid.Parse(c.Param("variantId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid variant id")
		return
	}
	if err := h.svc.DeleteVariant(c.Request.Context(), productID, variantID); err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if err == service.ErrVariantNotFound {
			ErrorResponse(c, http.StatusNotFound, "VARIANT_NOT_FOUND", "Variant not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Variant deleted successfully", nil)
}

func (h *ProductHandler) ListImages(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	items, err := h.svc.ListImages(c.Request.Context(), productID)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if items == nil {
		items = []dto.ProductImageItem{}
	}
	SuccessResponse(c, http.StatusOK, "Images retrieved successfully", gin.H{"images": items})
}

func (h *ProductHandler) UploadImage(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "file is required")
		return
	}
	if fh.Size > int64(media.MaxProductImageBytes) {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "file exceeds maximum size of 5MB")
		return
	}
	src, err := fh.Open()
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "could not read file")
		return
	}
	defer src.Close()

	var altPtr *string
	if alt := strings.TrimSpace(c.PostForm("alt_text")); alt != "" {
		altPtr = &alt
	}
	var sortPtr *int
	if v := strings.TrimSpace(c.PostForm("sort_order")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			sortPtr = &n
		}
	}
	isPrimary := c.PostForm("is_primary") == "true" || c.PostForm("is_primary") == "1"

	data, err := h.svc.UploadProductImage(c.Request.Context(), productID, src, altPtr, sortPtr, isPrimary)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if errors.Is(err, media.ErrInvalidImageType) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid image type (allowed: jpg, png, webp)")
			return
		}
		if errors.Is(err, media.ErrFileTooLarge) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "File exceeds maximum allowed size")
			return
		}
		if err == service.ErrMediaNotConfigured {
			ErrorResponse(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Media upload is not configured")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Image uploaded successfully", data)
}

func (h *ProductHandler) UpdateImage(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	imageID, err := uuid.Parse(c.Param("imageId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid image id")
		return
	}
	var req dto.UpdateProductImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.svc.UpdateProductImage(c.Request.Context(), productID, imageID, req)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if err == service.ErrImageNotFound {
			ErrorResponse(c, http.StatusNotFound, "IMAGE_NOT_FOUND", "Image not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Image updated successfully", data)
}

func (h *ProductHandler) DeleteImage(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	imageID, err := uuid.Parse(c.Param("imageId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid image id")
		return
	}
	if err := h.svc.DeleteProductImage(c.Request.Context(), productID, imageID); err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if err == service.ErrImageNotFound {
			ErrorResponse(c, http.StatusNotFound, "IMAGE_NOT_FOUND", "Image not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Image deleted successfully", nil)
}

func (h *ProductHandler) SetPrimaryImage(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}
	imageID, err := uuid.Parse(c.Param("imageId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid image id")
		return
	}
	data, err := h.svc.SetPrimaryProductImage(c.Request.Context(), productID, imageID)
	if err != nil {
		if err == service.ErrProductNotFound {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		if err == service.ErrImageNotFound {
			ErrorResponse(c, http.StatusNotFound, "IMAGE_NOT_FOUND", "Image not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Primary image updated successfully", data)
}
