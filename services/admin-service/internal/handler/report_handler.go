package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/export"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/middleware"
)

// ReportHandler handles admin report endpoints.
type ReportHandler struct {
	reportSvc service.ReportService
	exportSvc service.ExportService
}

// NewReportHandler creates a ReportHandler.
func NewReportHandler(svc service.ReportService, exportSvc service.ExportService) *ReportHandler {
	return &ReportHandler{reportSvc: svc, exportSvc: exportSvc}
}

// GetSalesReport godoc
// GET /api/v1/admin/reports/sales
// Permission: reports.view
// Query: from (required), to (required), granularity, vendor_id, category_id,
//        product_ids, compare_previous, nocache
func (h *ReportHandler) GetSalesReport(c *gin.Context) {
	var req dto.ReportQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	// Reject category_id at the handler layer with a helpful message.
	// category_id must be resolved to product_ids by the API caller via product-service.
	if strings.TrimSpace(req.CategoryID) != "" {
		ErrorResponse(c, http.StatusBadRequest, "UNSUPPORTED_FILTER",
			"category_id must be resolved to product_ids before calling this endpoint; "+
				"use GET /api/v1/products?category_id=... to obtain product UUIDs",
			nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.reportSvc.Sales(c.Request.Context(), adminID, req)
	if err != nil {
		if isReportValidationError(err) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to compute sales report", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "sales report retrieved", result)
}

// GetOrdersReport godoc
// GET /api/v1/admin/reports/orders
// Permission: reports.view
// Query: from (required), to (required), granularity, vendor_id, compare_previous, nocache
func (h *ReportHandler) GetOrdersReport(c *gin.Context) {
	var req dto.ReportQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.reportSvc.Orders(c.Request.Context(), adminID, req)
	if err != nil {
		if isReportValidationError(err) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to compute orders report", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "orders report retrieved", result)
}

// GetFinancialReport godoc
// GET /api/v1/admin/reports/financial
// Permission: reports.financial
// Query: from (required), to (required), vendor_id, compare_previous, nocache
// nocache=1 is only honoured when the caller has reports.financial permission (checked here
// by reading admin_permissions from context — reports.view does NOT grant bypass).
func (h *ReportHandler) GetFinancialReport(c *gin.Context) {
	var req dto.ReportQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	// Check if the caller has reports.financial (this handler is already gated by
	// RequirePermission("reports.financial") in routes, so they do — but we need
	// to pass the flag down so the service can honour nocache=1 correctly).
	canBypassCache := callerHasPermission(c, "reports.financial")

	result, err := h.reportSvc.Financial(c.Request.Context(), adminID, req, canBypassCache)
	if err != nil {
		if isReportValidationError(err) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to compute financial report", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "financial report retrieved", result)
}

// GetVendorReport godoc
// GET /api/v1/admin/reports/vendors
// Permission: reports.view
// Query: from (required), to (required), page, limit, sort, order
func (h *ReportHandler) GetVendorReport(c *gin.Context) {
	var req dto.VendorReportFilter
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.reportSvc.VendorReport(c.Request.Context(), adminID, req)
	if err != nil {
		if isReportValidationError(err) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to compute vendor report", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "vendor report retrieved", result)
}

// GetCustomerReport godoc
// GET /api/v1/admin/reports/customers
// Permission: reports.view
// Query: from (required), to (required)
func (h *ReportHandler) GetCustomerReport(c *gin.Context) {
	var req dto.CustomerReportFilter
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.reportSvc.CustomerReport(c.Request.Context(), adminID, req)
	if err != nil {
		if isReportValidationError(err) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to compute customer report", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "customer report retrieved", result)
}

// GetPromotionReport godoc
// GET /api/v1/admin/reports/promotions
// Permission: reports.view
// Query: from (required), to (required)
func (h *ReportHandler) GetPromotionReport(c *gin.Context) {
	var req dto.PromotionReportFilter
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.reportSvc.PromotionReport(c.Request.Context(), adminID, req)
	if err != nil {
		if isReportValidationError(err) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to compute promotion report", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "promotion report retrieved", result)
}

// GetReportExport godoc
// GET /api/v1/admin/reports/export
// Permission: reports.view (reports.financial required for type=financial)
// Query: type (required), format (required: csv|xlsx), from (required), to (required),
//        granularity, vendor_id, product_ids, page, limit, sort, order
func (h *ReportHandler) GetReportExport(c *gin.Context) {
	reportType := strings.TrimSpace(c.Query("type"))
	format := strings.TrimSpace(c.Query("format"))

	validTypes := map[string]bool{
		"sales": true, "orders": true, "financial": true,
		"vendors": true, "customers": true, "promotions": true,
	}
	if !validTypes[reportType] {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"type must be one of: sales, orders, financial, vendors, customers, promotions", nil)
		return
	}

	if format != "csv" && format != "xlsx" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"format must be csv or xlsx", nil)
		return
	}

	// Financial reports require reports.financial permission even for export.
	if reportType == "financial" && !callerHasPermission(c, "reports.financial") {
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN",
			"financial report export requires reports.financial permission", nil)
		return
	}

	from := c.Query("from")
	to := c.Query("to")
	if from == "" || to == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"from and to query parameters are required", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	rows, filename, _, err := h.exportSvc.Export(
		c.Request.Context(),
		adminID,
		reportType,
		format,
		c.Request.URL.Query(),
	)
	if err != nil {
		if isReportValidationError(err) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to generate export", nil)
		return
	}

	var streamer export.Streamer
	switch format {
	case "xlsx":
		streamer = export.NewXLSXStreamer()
	default:
		streamer = export.NewCSVStreamer()
	}

	if streamErr := streamer.Stream(c.Writer, rows, filename); streamErr != nil {
		// Headers may already be written at this point; only log.
		_ = streamErr
	}
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// isReportValidationError returns true if the error originates from input validation.
func isReportValidationError(err error) bool {
	return errors.Is(err, service.ErrReportValidation) ||
		strings.Contains(err.Error(), "validation:")
}

// callerHasPermission reads the admin_permissions slice from gin context and
// delegates to the same wildcard logic as RequirePermission middleware.
func callerHasPermission(c *gin.Context, perm string) bool {
	raw, exists := c.Get(middleware.CtxAdminPermissions)
	if !exists {
		return false
	}
	permissions, ok := raw.([]string)
	if !ok {
		return false
	}
	for _, p := range permissions {
		if p == "*" || p == perm {
			return true
		}
		if strings.HasSuffix(p, ".*") {
			prefix := strings.TrimSuffix(p, "*")
			if strings.HasPrefix(perm, prefix) {
				return true
			}
		}
	}
	return false
}
