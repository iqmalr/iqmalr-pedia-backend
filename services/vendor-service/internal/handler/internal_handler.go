package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
)

// vendorStatsProvider is the minimal interface the internal handler needs from VendorRepository.
type vendorStatsProvider interface {
	GetStats(ctx context.Context, from, to time.Time) (repository.VendorStatsResult, error)
	GetPendingCount(ctx context.Context) (int64, error)
}

// VendorInternalHandler exposes aggregate stats endpoints for admin-service consumption.
type VendorInternalHandler struct {
	vendorRepo vendorStatsProvider
}

// NewVendorInternalHandler constructs a VendorInternalHandler.
func NewVendorInternalHandler(vendorRepo vendorStatsProvider) *VendorInternalHandler {
	return &VendorInternalHandler{vendorRepo: vendorRepo}
}

// parseVendorTimeParam parses a query parameter as RFC3339; aborts with 400 on failure.
func parseVendorTimeParam(c *gin.Context, param string) (time.Time, bool) {
	raw := strings.TrimSpace(c.Query(param))
	if raw == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' is required (RFC3339)")
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' must be RFC3339 (e.g. 2024-01-01T00:00:00Z)")
		return time.Time{}, false
	}
	return t, true
}

// GetVendorStats godoc
// GET /internal/vendors/stats?from=RFC3339&to=RFC3339
func (h *VendorInternalHandler) GetVendorStats(c *gin.Context) {
	from, ok := parseVendorTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseVendorTimeParam(c, "to")
	if !ok {
		return
	}

	stats, err := h.vendorRepo.GetStats(c.Request.Context(), from, to)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch vendor stats")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"total_vendors":    stats.TotalVendors,
		"new_vendors":      stats.NewVendors,
		"approved_vendors": stats.ApprovedVendors,
	})
}

// GetVendorPendingCount godoc
// GET /internal/vendors/pending-count
func (h *VendorInternalHandler) GetVendorPendingCount(c *gin.Context) {
	count, err := h.vendorRepo.GetPendingCount(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch pending vendor count")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{"count": count})
}
