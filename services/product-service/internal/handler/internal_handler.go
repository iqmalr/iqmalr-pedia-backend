package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// productInternalProvider is the minimal interface the internal handler needs from ProductRepository.
type productInternalProvider interface {
	CountLowStock(ctx context.Context, threshold int) (int64, error)
	CountByVendorIDs(ctx context.Context, vendorIDs []uuid.UUID) (map[string]int64, error)
}

// ProductInternalHandler exposes aggregate stats endpoints for admin-service consumption.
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
