package service

import (
	"context"
	"fmt"
	"net/url"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/export"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// ExportService converts a report query to a streamable [][]string dataset.
type ExportService interface {
	// Export fetches the requested report, converts it to rows, writes an audit
	// log entry, and returns the rows together with a suggested filename and the
	// number of data rows (excluding header).
	Export(
		ctx context.Context,
		adminID uuid.UUID,
		reportType string,
		format string,
		query url.Values,
	) (rows [][]string, filename string, rowCount int, err error)
}

type exportService struct {
	reportSvc ReportService
	auditRepo repository.AdminAuditLogRepository
	log       *zap.Logger
}

// NewExportService constructs an ExportService.
func NewExportService(
	reportSvc ReportService,
	auditRepo repository.AdminAuditLogRepository,
	log *zap.Logger,
) ExportService {
	return &exportService{
		reportSvc: reportSvc,
		auditRepo: auditRepo,
		log:       log,
	}
}

// Export implements ExportService.
func (s *exportService) Export(
	ctx context.Context,
	adminID uuid.UUID,
	reportType string,
	format string,
	query url.Values,
) ([][]string, string, int, error) {
	fromStr := query.Get("from")
	toStr := query.Get("to")

	var rows [][]string
	var err error

	switch reportType {
	case "sales":
		rows, err = s.exportSales(ctx, adminID, query)
	case "orders":
		rows, err = s.exportOrders(ctx, adminID, query)
	case "financial":
		rows, err = s.exportFinancial(ctx, adminID, query)
	case "vendors":
		rows, err = s.exportVendors(ctx, adminID, query)
	case "customers":
		rows, err = s.exportCustomers(ctx, adminID, query)
	case "promotions":
		rows, err = s.exportPromotions(ctx, adminID, query)
	default:
		return nil, "", 0, fmt.Errorf("unknown report type %q", reportType)
	}
	if err != nil {
		return nil, "", 0, err
	}

	// Row count excludes the header row and blank separator rows.
	dataRows := 0
	for _, row := range rows {
		if len(row) > 0 {
			dataRows++
		}
	}
	// Subtract header rows (at least 1; more for multi-section reports).
	// We conservatively subtract 1 so the audit count is the data row count.
	if dataRows > 0 {
		dataRows--
	}

	filename := fmt.Sprintf("admin-%s-%s-%s", reportType, fromStr, toStr)

	// Audit log — non-fatal.
	payload := map[string]any{
		"format":        format,
		"rows_exported": dataRows,
		"filters":       queryToMap(query),
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "report.export",
		ResourceType: "report",
		ResourceID:   reportType,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("export audit log failed",
			zap.String("report_type", reportType),
			zap.Error(auditErr))
	}

	return rows, filename, dataRows, nil
}

// -----------------------------------------------------------------------
// Per-type export helpers
// -----------------------------------------------------------------------

func (s *exportService) exportSales(ctx context.Context, adminID uuid.UUID, q url.Values) ([][]string, error) {
	req := buildReportQueryRequest(q)
	result, err := s.reportSvc.Sales(ctx, adminID, req)
	if err != nil {
		return nil, fmt.Errorf("sales report: %w", err)
	}
	return export.SalesRows(result), nil
}

func (s *exportService) exportOrders(ctx context.Context, adminID uuid.UUID, q url.Values) ([][]string, error) {
	req := buildReportQueryRequest(q)
	result, err := s.reportSvc.Orders(ctx, adminID, req)
	if err != nil {
		return nil, fmt.Errorf("orders report: %w", err)
	}
	return export.OrdersRows(result), nil
}

func (s *exportService) exportFinancial(ctx context.Context, adminID uuid.UUID, q url.Values) ([][]string, error) {
	req := buildReportQueryRequest(q)
	// canBypassCache=false for exports; cache bypass is only honoured interactively.
	result, err := s.reportSvc.Financial(ctx, adminID, req, false)
	if err != nil {
		return nil, fmt.Errorf("financial report: %w", err)
	}
	return export.FinancialRows(result), nil
}

func (s *exportService) exportVendors(ctx context.Context, adminID uuid.UUID, q url.Values) ([][]string, error) {
	f := dto.VendorReportFilter{
		From:  q.Get("from"),
		To:    q.Get("to"),
		Sort:  q.Get("sort"),
		Order: q.Get("order"),
	}
	if p := q.Get("page"); p != "" {
		fmt.Sscanf(p, "%d", &f.Page) //nolint:errcheck
	}
	if l := q.Get("limit"); l != "" {
		fmt.Sscanf(l, "%d", &f.Limit) //nolint:errcheck
	}
	result, err := s.reportSvc.VendorReport(ctx, adminID, f)
	if err != nil {
		return nil, fmt.Errorf("vendor report: %w", err)
	}
	return export.VendorRows(result), nil
}

func (s *exportService) exportCustomers(ctx context.Context, adminID uuid.UUID, q url.Values) ([][]string, error) {
	f := dto.CustomerReportFilter{
		From: q.Get("from"),
		To:   q.Get("to"),
	}
	result, err := s.reportSvc.CustomerReport(ctx, adminID, f)
	if err != nil {
		return nil, fmt.Errorf("customer report: %w", err)
	}
	return export.CustomerRows(result), nil
}

func (s *exportService) exportPromotions(ctx context.Context, adminID uuid.UUID, q url.Values) ([][]string, error) {
	f := dto.PromotionReportFilter{
		From: q.Get("from"),
		To:   q.Get("to"),
	}
	result, err := s.reportSvc.PromotionReport(ctx, adminID, f)
	if err != nil {
		return nil, fmt.Errorf("promotion report: %w", err)
	}
	return export.PromotionRows(result), nil
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// buildReportQueryRequest maps url.Values → ReportQueryRequest for the
// common report types (sales / orders / financial).
func buildReportQueryRequest(q url.Values) dto.ReportQueryRequest {
	return dto.ReportQueryRequest{
		From:        q.Get("from"),
		To:          q.Get("to"),
		Granularity: q.Get("granularity"),
		VendorID:    q.Get("vendor_id"),
		CategoryID:  q.Get("category_id"),
		ProductIDs:  q.Get("product_ids"),
	}
}

// queryToMap converts url.Values to map[string]any for audit payloads.
func queryToMap(q url.Values) map[string]any {
	m := make(map[string]any, len(q))
	for k, v := range q {
		if len(v) == 1 {
			m[k] = v[0]
		} else {
			m[k] = v
		}
	}
	return m
}
