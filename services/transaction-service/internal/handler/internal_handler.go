package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
	appresponse "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// InternalHandler exposes aggregate stats endpoints for admin-service consumption.
type InternalHandler struct {
	orderRepo repository.OrderRepository
}

// NewInternalHandler constructs an InternalHandler.
func NewInternalHandler(orderRepo repository.OrderRepository) *InternalHandler {
	return &InternalHandler{orderRepo: orderRepo}
}

// parseTimeParam parses a query parameter as RFC3339; returns an error response and false on failure.
func parseTimeParam(c *gin.Context, param string) (time.Time, bool) {
	raw := strings.TrimSpace(c.Query(param))
	if raw == "" {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' is required (RFC3339)", nil)
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' must be RFC3339 (e.g. 2024-01-01T00:00:00Z)", nil)
		return time.Time{}, false
	}
	return t, true
}

// GetOrderStats godoc
// GET /internal/orders/stats?from=RFC3339&to=RFC3339
func (h *InternalHandler) GetOrderStats(c *gin.Context) {
	from, ok := parseTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseTimeParam(c, "to")
	if !ok {
		return
	}

	stats, err := h.orderRepo.GetStats(c.Request.Context(), from, to)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch order stats", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total_orders":  stats.TotalOrders,
		"total_revenue": stats.TotalRevenue,
		"paid_orders":   stats.PaidOrders,
	})
}

// GetRevenueSeries godoc
// GET /internal/orders/revenue-series?from=RFC3339&to=RFC3339&bucket=day
func (h *InternalHandler) GetRevenueSeries(c *gin.Context) {
	from, ok := parseTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseTimeParam(c, "to")
	if !ok {
		return
	}

	bucket := strings.TrimSpace(c.Query("bucket"))
	if bucket == "" {
		bucket = "day"
	}
	if bucket != "day" {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "only bucket=day is supported", nil)
		return
	}

	series, err := h.orderRepo.GetRevenueSeries(c.Request.Context(), from, to)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch revenue series", nil)
		return
	}

	type point struct {
		Date    string `json:"date"`
		Revenue string `json:"revenue"`
		Orders  int64  `json:"orders"`
	}
	pts := make([]point, len(series))
	for i, s := range series {
		pts[i] = point{Date: s.Date, Revenue: s.Revenue, Orders: s.Orders}
	}

	c.JSON(http.StatusOK, gin.H{"series": pts})
}

// GetSalesByVendor godoc
// GET /internal/orders/sales-by-vendor?vendor_ids=uuid,uuid,...[&from=RFC3339][&to=RFC3339]
func (h *InternalHandler) GetSalesByVendor(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("vendor_ids"))
	if raw == "" {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "query param 'vendor_ids' is required", nil)
		return
	}

	parts := strings.Split(raw, ",")
	vids := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		vid, err := uuid.Parse(p)
		if err != nil {
			appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "invalid UUID in vendor_ids: "+p, nil)
			return
		}
		vids = append(vids, vid)
	}
	if len(vids) == 0 {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "vendor_ids must contain at least one valid UUID", nil)
		return
	}

	var from, to *time.Time
	if rawFrom := strings.TrimSpace(c.Query("from")); rawFrom != "" {
		t, err := time.Parse(time.RFC3339, rawFrom)
		if err != nil {
			appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "query param 'from' must be RFC3339 (e.g. 2024-01-01T00:00:00Z)", nil)
			return
		}
		from = &t
	}
	if rawTo := strings.TrimSpace(c.Query("to")); rawTo != "" {
		t, err := time.Parse(time.RFC3339, rawTo)
		if err != nil {
			appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "query param 'to' must be RFC3339 (e.g. 2024-01-31T23:59:59Z)", nil)
			return
		}
		to = &t
	}

	sales, err := h.orderRepo.GetSalesByVendorIDs(c.Request.Context(), vids, from, to)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch vendor sales", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"sales": sales})
}

// GetCountByUser godoc
// GET /internal/orders/count-by-user?user_ids=uuid,uuid,...
func (h *InternalHandler) GetCountByUser(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("user_ids"))
	if raw == "" {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "query param 'user_ids' is required", nil)
		return
	}

	parts := strings.Split(raw, ",")
	uids := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		uid, err := uuid.Parse(p)
		if err != nil {
			appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "invalid UUID in user_ids: "+p, nil)
			return
		}
		uids = append(uids, uid)
	}
	if len(uids) == 0 {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "user_ids must contain at least one valid UUID", nil)
		return
	}

	counts, err := h.orderRepo.GetCountByUserIDs(c.Request.Context(), uids)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch order counts", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"counts": counts})
}
