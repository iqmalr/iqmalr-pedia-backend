package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

// DashboardHandler handles dashboard, metrics, and alerts endpoints.
type DashboardHandler struct {
	dashboardSvc service.DashboardService
}

// NewDashboardHandler creates a DashboardHandler.
func NewDashboardHandler(dashboardSvc service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardSvc: dashboardSvc}
}

// GetDashboard godoc
// GET /api/v1/admin/dashboard
// Response is cached up to 60s in Redis; returns partial data if any upstream is unavailable.
// Pass ?nocache=1 to bypass the cache (debugging only).
func (h *DashboardHandler) GetDashboard(c *gin.Context) {
	bypassCache := c.Query("nocache") == "1"
	dashboard, err := h.dashboardSvc.GetDashboard(c.Request.Context(), bypassCache)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch dashboard data", nil)
		return
	}
	SuccessResponse(c, http.StatusOK, "dashboard data retrieved", dashboard)
}

// GetMetrics godoc
// GET /api/v1/admin/metrics
// Returns today's live metrics; never cached.
func (h *DashboardHandler) GetMetrics(c *gin.Context) {
	metrics, err := h.dashboardSvc.GetMetrics(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch metrics", nil)
		return
	}
	SuccessResponse(c, http.StatusOK, "metrics retrieved", metrics)
}

// GetAlerts godoc
// GET /api/v1/admin/alerts
// Returns current alert counts; never cached.
func (h *DashboardHandler) GetAlerts(c *gin.Context) {
	alerts, err := h.dashboardSvc.GetAlerts(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch alerts", nil)
		return
	}
	SuccessResponse(c, http.StatusOK, "alerts retrieved", alerts)
}
