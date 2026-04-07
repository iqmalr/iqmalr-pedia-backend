package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// productLowStockProvider is the minimal interface the internal handler needs from ProductRepository.
type productLowStockProvider interface {
	CountLowStock(ctx context.Context, threshold int) (int64, error)
}

// ProductInternalHandler exposes aggregate stats endpoints for admin-service consumption.
type ProductInternalHandler struct {
	productRepo productLowStockProvider
}

// NewProductInternalHandler constructs a ProductInternalHandler.
func NewProductInternalHandler(productRepo productLowStockProvider) *ProductInternalHandler {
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
