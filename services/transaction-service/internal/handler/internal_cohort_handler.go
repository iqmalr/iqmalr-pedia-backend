package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
	appresponse "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// InternalCohortHandler exposes coupon-usage aggregate and retention-cohort endpoints
// for admin-service consumption.
// All endpoints are token-gated via the /internal group middleware.
type InternalCohortHandler struct {
	reportRepo repository.ReportRepository
}

// NewInternalCohortHandler constructs an InternalCohortHandler.
func NewInternalCohortHandler(reportRepo repository.ReportRepository) *InternalCohortHandler {
	return &InternalCohortHandler{reportRepo: reportRepo}
}

// -----------------------------------------------------------------------
// GET /internal/coupons/usage-aggregate?from=RFC3339&to=RFC3339
//
// Returns per-coupon redemption metrics for the given window.
// roi_pct is NOT computed here — admin-service computes it locally as
// (attributed_revenue - discount_total) / discount_total * 100.
// -----------------------------------------------------------------------

func (h *InternalCohortHandler) GetCouponUsageAggregate(c *gin.Context) {
	from, ok := parseTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseTimeParam(c, "to")
	if !ok {
		return
	}
	if !to.After(from) {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM",
			"'to' must be after 'from'", nil)
		return
	}

	result, err := h.reportRepo.GetCouponUsageAggregate(c.Request.Context(), from, to)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR",
			"failed to compute coupon usage aggregate", nil)
		return
	}
	c.JSON(http.StatusOK, result)
}

// -----------------------------------------------------------------------
// GET /internal/orders/retention-cohort?from=RFC3339&to=RFC3339
//
// Returns per-user distinct order months (YYYY-MM) within the window.
// Admin-service joins this with signup_months from user-service to
// build the cohort × month-offset retention matrix.
// Shape: { "users": [{ "user_id": "...", "order_months": ["2025-01","2025-02"] }] }
// -----------------------------------------------------------------------

func (h *InternalCohortHandler) GetRetentionCohort(c *gin.Context) {
	from, ok := parseTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseTimeParam(c, "to")
	if !ok {
		return
	}
	if !to.After(from) {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM",
			"'to' must be after 'from'", nil)
		return
	}

	result, err := h.reportRepo.GetRetentionCohort(c.Request.Context(), from, to)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR",
			"failed to compute retention cohort", nil)
		return
	}
	c.JSON(http.StatusOK, result)
}
