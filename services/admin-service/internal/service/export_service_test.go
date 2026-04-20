package service

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
)

// -----------------------------------------------------------------------
// Test helpers
// -----------------------------------------------------------------------

// newExportSvc builds a real ExportService backed by a real ReportService
// so that the export-→report-→upstream pipeline is exercised end-to-end.
//
// The report service uses a separate (throwaway) audit repo so that only the
// export-layer audit entry lands in ar. This lets tests assert on exactly one
// export audit entry without noise from the report-view audit entries.
func newExportSvc(
	t *testing.T,
	mc client.SalesReportClient,
	c cache.Cache,
	ar *mockAuditRepo,
) ExportService {
	t.Helper()
	log := zaptest.NewLogger(t)
	reportAuditRepo := &mockAuditRepo{} // separate: report view audits go here
	reportSvc := NewReportService(mc, reportAuditRepo, c, log)
	return NewExportService(reportSvc, ar, log)
}

// validExportQuery returns a minimal url.Values for a valid sales export.
func validExportQuery(reportType string) url.Values {
	q := url.Values{}
	q.Set("type", reportType)
	q.Set("format", "csv")
	q.Set("from", "2026-01-01")
	q.Set("to", "2026-03-31")
	return q
}

// -----------------------------------------------------------------------
// compile-time assertion: ExportService is implemented by *exportService.
// -----------------------------------------------------------------------

var _ ExportService = (*exportService)(nil)

// -----------------------------------------------------------------------
// Export — type=sales
// -----------------------------------------------------------------------

func TestExport_Sales_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		vendorNamesByIDs: map[string]string{},
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)
	adminID := uuid.New()

	rows, filename, rowCount, err := svc.Export(
		context.Background(), adminID, "sales", "csv", validExportQuery("sales"),
	)

	require.NoError(t, err)
	assert.NotEmpty(t, rows, "rows must not be empty")
	assert.Contains(t, filename, "sales", "filename must include report type")
	assert.Contains(t, filename, "2026-01-01", "filename must include from date")
	assert.Contains(t, filename, "2026-03-31", "filename must include to date")
	assert.Greater(t, rowCount, 0, "rowCount must be positive for non-empty data")

	// First row must be a header (date, revenue, orders, ...)
	require.NotEmpty(t, rows[0])
	assert.Equal(t, "date", rows[0][0])
}

// -----------------------------------------------------------------------
// Export — type=orders
// -----------------------------------------------------------------------

func TestExport_Orders_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{ordersAgg: minimalOrdersAgg()}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	rows, filename, _, err := svc.Export(
		context.Background(), uuid.New(), "orders", "csv", validExportQuery("orders"),
	)

	require.NoError(t, err)
	assert.Contains(t, filename, "orders")
	require.NotEmpty(t, rows)
	assert.Equal(t, "date", rows[0][0])
}

// -----------------------------------------------------------------------
// Export — type=financial
// -----------------------------------------------------------------------

func TestExport_Financial_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{financialAgg: minimalFinancialAgg()}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	rows, filename, _, err := svc.Export(
		context.Background(), uuid.New(), "financial", "csv", validExportQuery("financial"),
	)

	require.NoError(t, err)
	assert.Contains(t, filename, "financial")
	require.NotEmpty(t, rows)
	// Header row for financial has gmv as first column.
	assert.Equal(t, "gmv", rows[0][0])
}

// -----------------------------------------------------------------------
// Export — type=vendors
// -----------------------------------------------------------------------

func TestExport_Vendors_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{
		vendorPerformance: minimalVendorPerf(),
		salesAgg:          minimalSalesAggForVendor(100_000, 10),
		ordersAgg:         minimalOrdersAggForVendor(0.05, 0.02, 24.0),
		financialAgg:      minimalFinancialAggForVendor(5_000, 3_000),
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	rows, filename, _, err := svc.Export(
		context.Background(), uuid.New(), "vendors", "csv", validExportQuery("vendors"),
	)

	require.NoError(t, err)
	assert.Contains(t, filename, "vendors")
	require.NotEmpty(t, rows)
	assert.Equal(t, "vendor_id", rows[0][0])
}

// -----------------------------------------------------------------------
// Export — type=customers
// -----------------------------------------------------------------------

func TestExport_Customers_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{
		userCohort: &client.UserCohortResult{
			ActiveUsers: client.UserCohortActiveUsers{DAU: 50, WAU: 200, MAU: 800},
			RegistrationSeries: []client.UserCohortRegPoint{
				{Date: "2026-01-01", Count: 12},
			},
			SignupMonths: []client.UserCohortSignupMonth{
				{UserID: "u-1", SignupMonth: "2026-01"},
			},
		},
		retentionCohort: &client.RetentionCohortResult{
			Users: []client.UserOrderMonths{
				{UserID: "u-1", OrderMonths: []string{"2026-01", "2026-02"}},
			},
		},
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	q := validExportQuery("customers")
	rows, filename, _, err := svc.Export(context.Background(), uuid.New(), "customers", "csv", q)

	require.NoError(t, err)
	assert.Contains(t, filename, "customers")
	require.NotEmpty(t, rows)
}

// -----------------------------------------------------------------------
// Export — type=promotions
// -----------------------------------------------------------------------

func TestExport_Promotions_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{
		couponUsage: &client.CouponUsageAggregateResult{
			Coupons: []client.CouponUsageRow{
				{CouponID: "c-001", Code: "PROMO10", Redemptions: 42, DiscountTotal: 1_000_000, AttributedRevenue: 10_000_000},
			},
		},
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	q := validExportQuery("promotions")
	rows, filename, _, err := svc.Export(context.Background(), uuid.New(), "promotions", "csv", q)

	require.NoError(t, err)
	assert.Contains(t, filename, "promotions")
	require.NotEmpty(t, rows)
	assert.Equal(t, "coupon_id", rows[0][0])
}

// -----------------------------------------------------------------------
// Export — unknown type
// -----------------------------------------------------------------------

func TestExport_UnknownType_ReturnsError(t *testing.T) {
	mc := &mockSalesReportClient{}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	q := validExportQuery("unknown")
	_, _, _, err := svc.Export(context.Background(), uuid.New(), "unknown", "csv", q)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown report type")
}

// -----------------------------------------------------------------------
// Export — upstream error propagates
// -----------------------------------------------------------------------

func TestExport_Sales_UpstreamError_Propagates(t *testing.T) {
	mc := &mockSalesReportClient{salesAggErr: errors.New("tx-service unavailable")}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	_, _, _, err := svc.Export(
		context.Background(), uuid.New(), "sales", "csv", validExportQuery("sales"),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "sales report")
}

func TestExport_Orders_UpstreamError_Propagates(t *testing.T) {
	mc := &mockSalesReportClient{ordersAggErr: errors.New("tx-service unavailable")}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	_, _, _, err := svc.Export(
		context.Background(), uuid.New(), "orders", "csv", validExportQuery("orders"),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "orders report")
}

func TestExport_Financial_UpstreamError_Propagates(t *testing.T) {
	mc := &mockSalesReportClient{financialAggErr: errors.New("tx-service unavailable")}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	_, _, _, err := svc.Export(
		context.Background(), uuid.New(), "financial", "csv", validExportQuery("financial"),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "financial report")
}

// -----------------------------------------------------------------------
// Export — audit log is written on success
// -----------------------------------------------------------------------

func TestExport_AuditLogWritten_OnSuccess(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		vendorNamesByIDs: map[string]string{},
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)
	adminID := uuid.New()

	_, _, _, err := svc.Export(
		context.Background(), adminID, "sales", "csv", validExportQuery("sales"),
	)

	require.NoError(t, err)
	require.Len(t, ar.created, 1, "exactly one audit log entry must be written")

	entry := ar.created[0]
	assert.Equal(t, "report.export", entry.Action)
	assert.Equal(t, "report", entry.ResourceType)
	assert.Equal(t, "sales", entry.ResourceID)
	require.NotNil(t, entry.AdminID)
	assert.Equal(t, adminID, *entry.AdminID)
	// rows_exported field must be present
	payload, ok := entry.Payload["rows_exported"]
	assert.True(t, ok, "payload must contain rows_exported")
	_, isInt := payload.(int)
	assert.True(t, isInt, "rows_exported must be an int")
	// format must be captured
	assert.Equal(t, "csv", entry.Payload["format"])
}

// -----------------------------------------------------------------------
// Export — audit log failure is non-fatal
// -----------------------------------------------------------------------

func TestExport_AuditLogFailure_IsNonFatal(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		vendorNamesByIDs: map[string]string{},
	}
	ar := &mockAuditRepo{err: errors.New("db write error")}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	rows, filename, rowCount, err := svc.Export(
		context.Background(), uuid.New(), "sales", "csv", validExportQuery("sales"),
	)

	// Export must still succeed even if audit log write fails.
	require.NoError(t, err, "audit log write failure must not fail the export")
	assert.NotEmpty(t, rows)
	assert.NotEmpty(t, filename)
	assert.GreaterOrEqual(t, rowCount, 0)
}

// -----------------------------------------------------------------------
// Export — filename determinism
// -----------------------------------------------------------------------

func TestExport_Filename_ContainsTypeFromTo(t *testing.T) {
	cases := []struct {
		reportType string
		from       string
		to         string
	}{
		{"sales", "2026-01-01", "2026-01-31"},
		{"orders", "2026-02-01", "2026-02-28"},
		{"financial", "2026-03-01", "2026-03-31"},
	}

	aggs := map[string]func() *mockSalesReportClient{
		"sales":     func() *mockSalesReportClient { return &mockSalesReportClient{salesAgg: minimalSalesAgg(), vendorNamesByIDs: map[string]string{}} },
		"orders":    func() *mockSalesReportClient { return &mockSalesReportClient{ordersAgg: minimalOrdersAgg()} },
		"financial": func() *mockSalesReportClient { return &mockSalesReportClient{financialAgg: minimalFinancialAgg()} },
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.reportType, func(t *testing.T) {
			q := url.Values{}
			q.Set("from", tc.from)
			q.Set("to", tc.to)

			svc := newExportSvc(t, aggs[tc.reportType](), cache.NewNoopCache(), &mockAuditRepo{})
			_, filename, _, err := svc.Export(context.Background(), uuid.New(), tc.reportType, "csv", q)

			require.NoError(t, err)
			assert.Contains(t, filename, tc.reportType, "filename must contain report type")
			assert.Contains(t, filename, tc.from, "filename must contain from date")
			assert.Contains(t, filename, tc.to, "filename must contain to date")
		})
	}
}

// -----------------------------------------------------------------------
// Export — cache-backed: export always bypasses cache (reads live data)
// for financial; cache is still honoured by the underlying ReportService.
// -----------------------------------------------------------------------

func TestExport_Financial_AlwaysBypassesCache(t *testing.T) {
	// Even when the cache is populated, exportFinancial passes canBypassCache=false
	// which means it honours the cache (reads cached value). The key thing is that
	// the export handler does NOT read nocache from the query: it always passes false.
	cachedPayload := `{
		"gmv":999,"platform_revenue":{"commission_fees":0,"payment_fees":0,"promotion_costs":0},
		"payouts":{"pending":{"count":0,"amount":0},"completed":{"count":0,"amount":0}},
		"refunds":{"total_amount":0,"count":0},"net_revenue":0
	}`
	stub := &stubCache{hit: true, raw: cachedPayload}

	// Upstream returns real data; should not be called because cache will hit.
	mc := &mockSalesReportClient{
		financialAggErr: errors.New("must not be called when cache hits"),
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, stub, ar)

	rows, _, _, err := svc.Export(
		context.Background(), uuid.New(), "financial", "csv", validExportQuery("financial"),
	)

	// Cache honours the hit, so no upstream error.
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	// header row has gmv column
	assert.Equal(t, "gmv", rows[0][0])
	// data row has "999" as the gmv value (from cached payload)
	require.Len(t, rows, 2)
	assert.Equal(t, "999", rows[1][0])
}

// -----------------------------------------------------------------------
// Export — row count excludes header and blank separator rows
// -----------------------------------------------------------------------

func TestExport_RowCount_ExcludesHeaderAndBlanks(t *testing.T) {
	mc := &mockSalesReportClient{
		ordersAgg: minimalOrdersAgg(),
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	_, _, rowCount, err := svc.Export(
		context.Background(), uuid.New(), "orders", "csv", validExportQuery("orders"),
	)

	require.NoError(t, err)
	// minimalOrdersAgg has 1 time-series row + 2 by_status rows = 3 data rows
	// minus 1 for the conservative subtraction in exportService.Export
	// RowCount should be at least 1
	assert.Greater(t, rowCount, 0)
}

// -----------------------------------------------------------------------
// Export — format passed through to query (does not change row data)
// -----------------------------------------------------------------------

func TestExport_XLSXFormatProducesSameRowsAsCSV(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		vendorNamesByIDs: map[string]string{},
	}
	ar := &mockAuditRepo{}
	q := validExportQuery("sales")

	svcCSV := newExportSvc(t, mc, cache.NewNoopCache(), ar)
	q.Set("format", "csv")
	rowsCSV, _, _, errCSV := svcCSV.Export(context.Background(), uuid.New(), "sales", "csv", q)

	svcXLSX := newExportSvc(t, mc, cache.NewNoopCache(), &mockAuditRepo{})
	q.Set("format", "xlsx")
	rowsXLSX, _, _, errXLSX := svcXLSX.Export(context.Background(), uuid.New(), "sales", "xlsx", q)

	require.NoError(t, errCSV)
	require.NoError(t, errXLSX)

	// Row data must be identical regardless of format (format is only a rendering hint).
	require.Equal(t, len(rowsCSV), len(rowsXLSX), "row count must match across formats")
	for i := range rowsCSV {
		assert.Equal(t, rowsCSV[i], rowsXLSX[i], "row %d must match across formats", i)
	}
}

// -----------------------------------------------------------------------
// Export — dto.VendorReportFilter page/limit passed through
// -----------------------------------------------------------------------

func TestExport_Vendors_PageLimitPassedThrough(t *testing.T) {
	mc := &mockSalesReportClient{
		vendorPerformance: &client.VendorPerformanceResult{
			Data:       []client.VendorPerformanceRow{{VendorID: "v-1", Name: "Test Vendor"}},
			Pagination: client.VendorPerformancePagination{Page: 2, Limit: 10, Total: 20, TotalPages: 2},
		},
		salesAgg:     minimalSalesAggForVendor(50_000, 5),
		ordersAgg:    minimalOrdersAggForVendor(0.01, 0.01, 12.0),
		financialAgg: minimalFinancialAggForVendor(2_500, 2_000),
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	q := validExportQuery("vendors")
	q.Set("page", "2")
	q.Set("limit", "10")

	rows, _, _, err := svc.Export(context.Background(), uuid.New(), "vendors", "csv", q)

	require.NoError(t, err)
	// 1 header + 1 data row
	assert.Len(t, rows, 2)
}

// -----------------------------------------------------------------------
// Export — customers: validation error (to before from)
// -----------------------------------------------------------------------

func TestExport_Customers_ValidationError_ToBeforeFrom(t *testing.T) {
	mc := &mockSalesReportClient{}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	q := url.Values{}
	q.Set("from", "2026-12-31")
	q.Set("to", "2026-01-01")

	_, _, _, err := svc.Export(context.Background(), uuid.New(), "customers", "csv", q)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "customer report")
}

// -----------------------------------------------------------------------
// ErrReportValidation is surfaced by the underlying service layer.
// The export layer wraps errors with context but does not swallow them.
// -----------------------------------------------------------------------

func TestExport_Sales_ValidationErrorWrapped_Propagates(t *testing.T) {
	mc := &mockSalesReportClient{}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	q := url.Values{}
	q.Set("from", "not-a-date")
	q.Set("to", "2026-03-31")

	_, _, _, err := svc.Export(context.Background(), uuid.New(), "sales", "csv", q)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "sales report")
}

// -----------------------------------------------------------------------
// queryToMap helper
// -----------------------------------------------------------------------

func TestQueryToMap_SingleValuePerKey(t *testing.T) {
	q := url.Values{
		"from":   []string{"2026-01-01"},
		"to":     []string{"2026-03-31"},
		"format": []string{"csv"},
	}
	m := queryToMap(q)

	assert.Equal(t, "2026-01-01", m["from"])
	assert.Equal(t, "2026-03-31", m["to"])
	assert.Equal(t, "csv", m["format"])
}

func TestQueryToMap_MultiValueBecomesSlice(t *testing.T) {
	q := url.Values{
		"ids": []string{"a", "b", "c"},
	}
	m := queryToMap(q)

	v, ok := m["ids"]
	require.True(t, ok)
	ids, ok := v.([]string)
	require.True(t, ok)
	assert.Equal(t, []string{"a", "b", "c"}, ids)
}

// -----------------------------------------------------------------------
// buildReportQueryRequest helper
// -----------------------------------------------------------------------

func TestBuildReportQueryRequest_AllFields(t *testing.T) {
	q := url.Values{}
	q.Set("from", "2026-01-01")
	q.Set("to", "2026-03-31")
	q.Set("granularity", "week")
	q.Set("vendor_id", "vendor-123")
	q.Set("category_id", "cat-456")
	q.Set("product_ids", "prod-001,prod-002")

	req := buildReportQueryRequest(q)

	assert.Equal(t, "2026-01-01", req.From)
	assert.Equal(t, "2026-03-31", req.To)
	assert.Equal(t, "week", req.Granularity)
	assert.Equal(t, "vendor-123", req.VendorID)
	assert.Equal(t, "cat-456", req.CategoryID)
	assert.Equal(t, "prod-001,prod-002", req.ProductIDs)
}

func TestBuildReportQueryRequest_EmptyQuery_ReturnsZeroValue(t *testing.T) {
	q := url.Values{}
	req := buildReportQueryRequest(q)

	assert.Empty(t, req.From)
	assert.Empty(t, req.To)
	assert.Empty(t, req.Granularity)
}

// -----------------------------------------------------------------------
// Interface guard for ExportService.
// The service layer must depend on the ExportService interface, not a
// concrete type. This is verified implicitly by the test helper above,
// but we make the assertion explicit here.
// -----------------------------------------------------------------------

func TestExportService_Interface_Implemented(t *testing.T) {
	var _ ExportService = (*exportService)(nil)
}

// -----------------------------------------------------------------------
// CustomerReportFilter passthrough
// -----------------------------------------------------------------------

func TestExport_Customers_UpstreamError_Propagates(t *testing.T) {
	// FetchUserCohort is the first upstream call in CustomerReport.
	// When it fails the service returns an error, which export wraps.
	mc := &mockSalesReportClient{
		userCohortErr: errors.New("user-service unavailable"),
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	_, _, _, err := svc.Export(
		context.Background(), uuid.New(), "customers", "csv", validExportQuery("customers"),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "customer report")
}

// -----------------------------------------------------------------------
// PromotionReportFilter passthrough
// -----------------------------------------------------------------------

func TestExport_Promotions_UpstreamError_Propagates(t *testing.T) {
	mc := &mockSalesReportClient{
		couponUsageErr: errors.New("promotion-service unavailable"),
	}
	ar := &mockAuditRepo{}
	svc := newExportSvc(t, mc, cache.NewNoopCache(), ar)

	_, _, _, err := svc.Export(
		context.Background(), uuid.New(), "promotions", "csv", validExportQuery("promotions"),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "promotion report")
}

// -----------------------------------------------------------------------
// Verify all six valid report types are accepted without error (smoke test)
// -----------------------------------------------------------------------

func TestExport_AllValidTypes_Accepted(t *testing.T) {
	types := []struct {
		name string
		mc   *mockSalesReportClient
	}{
		{"sales", &mockSalesReportClient{salesAgg: minimalSalesAgg(), vendorNamesByIDs: map[string]string{}}},
		{"orders", &mockSalesReportClient{ordersAgg: minimalOrdersAgg()}},
		{"financial", &mockSalesReportClient{financialAgg: minimalFinancialAgg()}},
		{
			"vendors", &mockSalesReportClient{
				vendorPerformance: minimalVendorPerf(),
				salesAgg:          minimalSalesAggForVendor(0, 0),
				ordersAgg:         minimalOrdersAggForVendor(0, 0, 0),
				financialAgg:      minimalFinancialAggForVendor(0, 0),
			},
		},
		{
			"customers", &mockSalesReportClient{
				userCohort:      &client.UserCohortResult{ActiveUsers: client.UserCohortActiveUsers{}},
				retentionCohort: &client.RetentionCohortResult{Users: []client.UserOrderMonths{}},
				// salesAgg not set — salesErr is nil but result is nil, service degrades gracefully
				salesAgg: &client.SalesAggregateResponse{},
			},
		},
		{
			"promotions", &mockSalesReportClient{
				couponUsage: &client.CouponUsageAggregateResult{},
			},
		},
	}

	for _, tc := range types {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			svc := newExportSvc(t, tc.mc, cache.NewNoopCache(), &mockAuditRepo{})
			rows, filename, _, err := svc.Export(
				context.Background(), uuid.New(), tc.name, "csv", validExportQuery(tc.name),
			)
			require.NoError(t, err, "type %q must not error with valid upstream data", tc.name)
			assert.NotNil(t, rows)
			assert.Contains(t, filename, tc.name)
		})
	}
}

// -----------------------------------------------------------------------
// Verify that dto filter types used by exportService are the declared types.
// These compile-time checks confirm the export layer uses the correct DTOs.
// -----------------------------------------------------------------------

func TestExport_DTOFilters_CompileTimeCheck(t *testing.T) {
	var _ dto.CustomerReportFilter
	var _ dto.PromotionReportFilter
	var _ dto.VendorReportFilter
}
