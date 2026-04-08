package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
)

// productInternalProvider is the minimal interface the internal handler needs from ProductRepository.
type productInternalProvider interface {
	CountLowStock(ctx context.Context, threshold int) (int64, error)
	CountByVendorIDs(ctx context.Context, vendorIDs []uuid.UUID) (map[string]int64, error)
	ListForModeration(ctx context.Context, f repository.ModerationFilter) ([]*domain.Product, int64, error)
	GetForAdmin(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	Moderate(ctx context.Context, id uuid.UUID, action, notes string, adminID uuid.UUID) (*domain.Product, error)
	SetFeatured(ctx context.Context, id uuid.UUID, featured bool, adminID uuid.UUID) (*domain.Product, error)
}

// ProductInternalHandler exposes aggregate stats and moderation endpoints for admin-service consumption.
type ProductInternalHandler struct {
	productRepo productInternalProvider
}

// NewProductInternalHandler constructs a ProductInternalHandler.
func NewProductInternalHandler(productRepo productInternalProvider) *ProductInternalHandler {
	return &ProductInternalHandler{productRepo: productRepo}
}

// GetLowStockCount godoc
// GET /internal/products/low-stock-count?threshold=10
func (h *ProductInternalHandler) GetLowStockCount(c *gin.Context) {
	threshold := 10
	if raw := strings.TrimSpace(c.Query("threshold")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "threshold must be a non-negative integer")
			return
		}
		threshold = v
	}

	count, err := h.productRepo.CountLowStock(c.Request.Context(), threshold)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch low-stock count")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{"count": count})
}

// GetCountByVendor godoc
// GET /internal/products/count-by-vendor?vendor_ids=uuid,uuid,...
// Returns active product counts keyed by vendor_id; zero is returned for IDs with no active products.
func (h *ProductInternalHandler) GetCountByVendor(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("vendor_ids"))
	if raw == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "vendor_ids query parameter is required")
		return
	}

	parts := strings.Split(raw, ",")
	vendorIDs := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := uuid.Parse(p)
		if err != nil {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "invalid uuid in vendor_ids: "+p)
			return
		}
		vendorIDs = append(vendorIDs, id)
	}

	if len(vendorIDs) == 0 {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "vendor_ids must contain at least one valid uuid")
		return
	}

	counts, err := h.productRepo.CountByVendorIDs(c.Request.Context(), vendorIDs)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch product counts")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{"counts": counts})
}

// ListForModeration godoc
// GET /internal/products/moderation?status=&vendor_id=&category_id=&from=&to=&page=&limit=
// Returns products pending moderation, oldest-first.
// When status is omitted, all non-approved products are returned.
func (h *ProductInternalHandler) ListForModeration(c *gin.Context) {
	adminID := strings.TrimSpace(c.GetHeader("X-Admin-Id"))
	if adminID == "" {
		ErrorResponse(c, http.StatusBadRequest, "MISSING_HEADER", "X-Admin-Id header is required")
		return
	}

	f := repository.ModerationFilter{}

	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		f.Status = raw
	}
	if raw := strings.TrimSpace(c.Query("vendor_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "vendor_id must be a valid UUID")
			return
		}
		f.VendorID = &id
	}
	if raw := strings.TrimSpace(c.Query("category_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "category_id must be a valid UUID")
			return
		}
		f.CategoryID = &id
	}
	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "from must be RFC3339 format")
			return
		}
		f.From = &t
	}
	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "to must be RFC3339 format")
			return
		}
		f.To = &t
	}
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "page must be a positive integer")
			return
		}
		f.Page = v
	}
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "limit must be a positive integer")
			return
		}
		f.Limit = v
	}

	products, total, err := h.productRepo.ListForModeration(c.Request.Context(), f)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch moderation queue")
		return
	}

	page := f.Page
	if page <= 0 {
		page = 1
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"data": products,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// GetProductForAdmin godoc
// GET /internal/products/:id/admin
// Returns the full product record including moderation fields.
func (h *ProductInternalHandler) GetProductForAdmin(c *gin.Context) {
	adminID := strings.TrimSpace(c.GetHeader("X-Admin-Id"))
	if adminID == "" {
		ErrorResponse(c, http.StatusBadRequest, "MISSING_HEADER", "X-Admin-Id header is required")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID")
		return
	}

	p, err := h.productRepo.GetForAdmin(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch product")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", p)
}

// moderateRequest is the JSON body for POST /internal/products/:id/moderate.
type moderateRequest struct {
	Action string `json:"action" binding:"required"`
	Notes  string `json:"notes"`
}

// ModerateProduct godoc
// POST /internal/products/:id/moderate
// Body: { "action": "approve|reject|request_changes|takedown", "notes": "..." }
func (h *ProductInternalHandler) ModerateProduct(c *gin.Context) {
	rawAdminID := strings.TrimSpace(c.GetHeader("X-Admin-Id"))
	if rawAdminID == "" {
		ErrorResponse(c, http.StatusBadRequest, "MISSING_HEADER", "X-Admin-Id header is required")
		return
	}
	adminID, err := uuid.Parse(rawAdminID)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_HEADER", "X-Admin-Id must be a valid UUID")
		return
	}

	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID")
		return
	}

	var req moderateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	validActions := map[string]bool{
		"approve":          true,
		"reject":           true,
		"request_changes":  true,
		"takedown":         true,
	}
	if !validActions[req.Action] {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"action must be one of: approve, reject, request_changes, takedown")
		return
	}

	updated, err := h.productRepo.Moderate(c.Request.Context(), productID, req.Action, req.Notes, adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to apply moderation action")
		return
	}

	SuccessResponse(c, http.StatusOK, "product moderated", updated)
}

// featureRequest is the JSON body for POST /internal/products/:id/feature.
type featureRequest struct {
	Featured bool `json:"featured"`
}

// FeatureProduct godoc
// POST /internal/products/:id/feature
// Body: { "featured": true|false }
func (h *ProductInternalHandler) FeatureProduct(c *gin.Context) {
	rawAdminID := strings.TrimSpace(c.GetHeader("X-Admin-Id"))
	if rawAdminID == "" {
		ErrorResponse(c, http.StatusBadRequest, "MISSING_HEADER", "X-Admin-Id header is required")
		return
	}
	adminID, err := uuid.Parse(rawAdminID)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_HEADER", "X-Admin-Id must be a valid UUID")
		return
	}

	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID")
		return
	}

	var req featureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	updated, err := h.productRepo.SetFeatured(c.Request.Context(), productID, req.Featured, adminID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update featured status")
		return
	}

	SuccessResponse(c, http.StatusOK, "product feature status updated", updated)
}
