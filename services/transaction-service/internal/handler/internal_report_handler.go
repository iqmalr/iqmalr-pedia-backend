package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
	appresponse "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// InternalReportHandler exposes batch aggregate report endpoints for admin-service.
// All endpoints are token-gated via the /internal group middleware.
type InternalReportHandler struct {
	reportRepo repository.ReportRepository
}

// NewInternalReportHandler constructs an InternalReportHandler.
func NewInternalReportHandler(reportRepo repository.ReportRepository) *InternalReportHandler {
	return &InternalReportHandler{reportRepo: reportRepo}
}

// -----------------------------------------------------------------------
// Shared helpers
// -----------------------------------------------------------------------

// parseReportFilter extracts and validates the common filter params.
// Returns (filter, true) on success; writes an error response and returns (_, false) on failure.
//
// category_id is NOT supported at the transaction-service layer because orders have no
// category_id column. Admin-service must apply category-based filtering by resolving
// product_ids from product-service first, then pass them as the product_ids param.
func parseReportFilter(c *gin.Context) (repository.ReportFilter, bool) {
	// Reject category_id early with a clear message.
	if c.Query("category_id") != "" {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM",
			"category filter must be applied in admin-service via product-service enrichment; "+
				"pass product_ids instead", nil)
		return repository.ReportFilter{}, false
	}

	from, ok := parseTimeParam(c, "from")
	if !ok {
		return repository.ReportFilter{}, false
	}
	to, ok := parseTimeParam(c, "to")
	if !ok {
		return repository.ReportFilter{}, false
	}
	if !to.After(from) {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM",
			"'to' must be after 'from'", nil)
		return repository.ReportFilter{}, false
	}

	gran := strings.TrimSpace(c.Query("granularity"))
	if gran == "" {
		gran = "day"
	}
	if gran != "day" && gran != "week" && gran != "month" {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM",
			"granularity must be one of: day, week, month", nil)
		return repository.ReportFilter{}, false
	}

	var productIDs []string
	if raw := strings.TrimSpace(c.Query("product_ids")); raw != "" {
		for _, p := range strings.Split(raw, ",") {
			if s := strings.TrimSpace(p); s != "" {
				productIDs = append(productIDs, s)
			}
		}
	}

	return repository.ReportFilter{
		From:        from,
		To:          to,
		Granularity: gran,
		VendorID:    strings.TrimSpace(c.Query("vendor_id")),
		ProductIDs:  productIDs,
	}, true
}

// -----------------------------------------------------------------------
// GET /internal/reports/sales-aggregate
// Query: from, to, granularity, vendor_id, product_ids
// -----------------------------------------------------------------------

func (h *InternalReportHandler) GetSalesAggregate(c *gin.Context) {
	f, ok := parseReportFilter(c)
	if !ok {
		return
	}
	result, err := h.reportRepo.GetSalesAggregate(c.Request.Context(), f)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR",
			"failed to compute sales aggregate", nil)
		return
	}
	c.JSON(http.StatusOK, result)
}

// -----------------------------------------------------------------------
// GET /internal/reports/orders-aggregate
// Query: from, to, granularity, vendor_id
// -----------------------------------------------------------------------

func (h *InternalReportHandler) GetOrdersAggregate(c *gin.Context) {
	f, ok := parseReportFilter(c)
	if !ok {
		return
	}
	result, err := h.reportRepo.GetOrdersAggregate(c.Request.Context(), f)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR",
			"failed to compute orders aggregate", nil)
		return
	}
	c.JSON(http.StatusOK, result)
}

// -----------------------------------------------------------------------
// GET /internal/reports/financial-aggregate
// Query: from, to, vendor_id
// (granularity not used for the financial report — scalar totals only)
// -----------------------------------------------------------------------

func (h *InternalReportHandler) GetFinancialAggregate(c *gin.Context) {
	// Reject category_id with a clear message.
	if c.Query("category_id") != "" {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM",
			"category filter must be applied in admin-service via product-service enrichment; "+
				"pass product_ids instead", nil)
		return
	}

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

	f := repository.ReportFilter{
		From:     from,
		To:       to,
		VendorID: strings.TrimSpace(c.Query("vendor_id")),
	}
	result, err := h.reportRepo.GetFinancialAggregate(c.Request.Context(), f)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR",
			"failed to compute financial aggregate", nil)
		return
	}
	c.JSON(http.StatusOK, result)
}

// parseInt is defined in internal_admin_handler.go; reused here.
// parseTimeParam is defined in internal_handler.go; reused here.
