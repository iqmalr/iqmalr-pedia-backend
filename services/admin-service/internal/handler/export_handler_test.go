package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/middleware"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// -----------------------------------------------------------------------
// mockExportService — hand-written mock of service.ExportService.
// -----------------------------------------------------------------------

type mockExportService struct {
	rows     [][]string
	filename string
	rowCount int
	err      error
}

func (m *mockExportService) Export(
	_ context.Context,
	_ uuid.UUID,
	_ string,
	_ string,
	_ url.Values,
) ([][]string, string, int, error) {
	return m.rows, m.filename, m.rowCount, m.err
}

// compile-time assertion: mockExportService must satisfy ExportService interface.
// We reference the interface from the service package indirectly via ReportHandler.
var _ = func() {
	var _ interface {
		Export(_ context.Context, _ uuid.UUID, _ string, _ string, _ url.Values) ([][]string, string, int, error)
	} = (*mockExportService)(nil)
}

// -----------------------------------------------------------------------
// mockReportService — stub that satisfies service.ReportService used by
// NewReportHandler. All methods panic — they should not be called in
// export-focused tests.
// -----------------------------------------------------------------------

// reportHandlerWithMocks builds a *gin.Engine wired to a ReportHandler using
// mock dependencies and injects admin context values matching RequireAdmin output.
func reportHandlerWithMocks(
	exportSvc *mockExportService,
	permissions []string,
) *gin.Engine {
	handler := &ReportHandler{
		reportSvc: nil, // not used by GetReportExport
		exportSvc: exportSvc,
	}

	r := gin.New()
	r.GET("/reports/export", func(c *gin.Context) {
		// Inject admin context so adminIDFromCtx and callerHasPermission work.
		c.Set(middleware.CtxAdminID, uuid.New())
		c.Set(middleware.CtxAdminPermissions, permissions)
	}, handler.GetReportExport)

	return r
}

// doExportRequest fires GET /reports/export with the given query parameters.
func doExportRequest(r *gin.Engine, params map[string]string) *httptest.ResponseRecorder {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	req := httptest.NewRequest(http.MethodGet, "/reports/export?"+q.Encode(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// -----------------------------------------------------------------------
// Validation: missing required parameters
// -----------------------------------------------------------------------

func TestGetReportExport_MissingType_Returns400(t *testing.T) {
	svc := &mockExportService{}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
	assert.Contains(t, w.Body.String(), "type must be one of")
}

func TestGetReportExport_InvalidType_Returns400(t *testing.T) {
	svc := &mockExportService{}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "unknown_type",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

func TestGetReportExport_MissingFormat_Returns400(t *testing.T) {
	svc := &mockExportService{}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type": "sales",
		"from": "2026-01-01",
		"to":   "2026-03-31",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
	assert.Contains(t, w.Body.String(), "format must be csv or xlsx")
}

func TestGetReportExport_InvalidFormat_Returns400(t *testing.T) {
	svc := &mockExportService{}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "sales",
		"format": "pdf", // not csv or xlsx
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

func TestGetReportExport_MissingFrom_Returns400(t *testing.T) {
	svc := &mockExportService{}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "sales",
		"format": "csv",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
	assert.Contains(t, w.Body.String(), "from and to query parameters are required")
}

func TestGetReportExport_MissingTo_Returns400(t *testing.T) {
	svc := &mockExportService{}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "sales",
		"format": "csv",
		"from":   "2026-01-01",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

// -----------------------------------------------------------------------
// Financial report: permission gate
// -----------------------------------------------------------------------

func TestGetReportExport_Financial_WithoutFinancialPermission_Returns403(t *testing.T) {
	// Caller only has reports.view, NOT reports.financial → must be rejected.
	svc := &mockExportService{}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "financial",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "FORBIDDEN")
}

func TestGetReportExport_Financial_WithFinancialPermission_Proceeds(t *testing.T) {
	svc := &mockExportService{
		rows:     [][]string{{"gmv", "net_revenue"}, {"1000000", "900000"}},
		filename: "admin-financial-2026-01-01-2026-03-31",
		rowCount: 1,
	}
	// reports.financial grants access to financial export.
	r := reportHandlerWithMocks(svc, []string{"reports.financial"})

	w := doExportRequest(r, map[string]string{
		"type":   "financial",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/csv; charset=utf-8", w.Header().Get("Content-Type"))
}

func TestGetReportExport_Financial_WithWildcardPermission_Proceeds(t *testing.T) {
	svc := &mockExportService{
		rows:     [][]string{{"gmv"}, {"999"}},
		filename: "admin-financial-2026-01-01-2026-03-31",
		rowCount: 1,
	}
	// super_admin wildcard also grants access.
	r := reportHandlerWithMocks(svc, []string{"*"})

	w := doExportRequest(r, map[string]string{
		"type":   "financial",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetReportExport_Financial_WithReportsWildcard_Proceeds(t *testing.T) {
	svc := &mockExportService{
		rows:     [][]string{{"gmv"}, {"999"}},
		filename: "admin-financial-2026-01-01-2026-03-31",
		rowCount: 1,
	}
	r := reportHandlerWithMocks(svc, []string{"reports.*"})

	w := doExportRequest(r, map[string]string{
		"type":   "financial",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusOK, w.Code)
}

// -----------------------------------------------------------------------
// CSV export: content-type and Content-Disposition headers
// -----------------------------------------------------------------------

func TestGetReportExport_CSV_SalesReport_HappyPath(t *testing.T) {
	svc := &mockExportService{
		rows: [][]string{
			{"date", "revenue", "orders"},
			{"2026-01-01", "450000000", "320"},
		},
		filename: "admin-sales-2026-01-01-2026-03-31",
		rowCount: 1,
	}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "sales",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/csv; charset=utf-8", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Header().Get("Content-Disposition"), "attachment")
	assert.Contains(t, w.Header().Get("Content-Disposition"), ".csv")
	// Body must contain the CSV data.
	assert.Contains(t, w.Body.String(), "date,revenue,orders")
	assert.Contains(t, w.Body.String(), "2026-01-01")
}

func TestGetReportExport_CSV_AllNonFinancialTypes_Return200(t *testing.T) {
	types := []string{"sales", "orders", "vendors", "customers", "promotions"}
	for _, typ := range types {
		typ := typ
		t.Run(typ, func(t *testing.T) {
			svc := &mockExportService{
				rows:     [][]string{{"col1"}, {"val1"}},
				filename: "admin-" + typ + "-2026-01-01-2026-03-31",
				rowCount: 1,
			}
			r := reportHandlerWithMocks(svc, []string{"reports.view"})

			w := doExportRequest(r, map[string]string{
				"type":   typ,
				"format": "csv",
				"from":   "2026-01-01",
				"to":     "2026-03-31",
			})

			assert.Equal(t, http.StatusOK, w.Code, "type %q must return 200", typ)
		})
	}
}

// -----------------------------------------------------------------------
// XLSX export: content-type header
// -----------------------------------------------------------------------

func TestGetReportExport_XLSX_SalesReport_HappyPath(t *testing.T) {
	svc := &mockExportService{
		rows: [][]string{
			{"date", "revenue"},
			{"2026-01-01", "100000"},
		},
		filename: "admin-sales-2026-01-01-2026-03-31",
		rowCount: 1,
	}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "sales",
		"format": "xlsx",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		w.Header().Get("Content-Type"),
	)
	assert.Contains(t, w.Header().Get("Content-Disposition"), ".xlsx")
}

// -----------------------------------------------------------------------
// Upstream error: ExportService returns error
// -----------------------------------------------------------------------

func TestGetReportExport_UpstreamError_Returns502(t *testing.T) {
	svc := &mockExportService{err: errors.New("upstream unavailable")}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "sales",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	assert.Equal(t, http.StatusBadGateway, w.Code)
	assert.Contains(t, w.Body.String(), "UPSTREAM_ERROR")
}

// -----------------------------------------------------------------------
// Validation error from ExportService: Returns 400
// -----------------------------------------------------------------------

func TestGetReportExport_ExportValidationError_Returns400(t *testing.T) {
	// The service layer wraps date validation errors with "validation:" prefix.
	svc := &mockExportService{err: errors.New("validation: 'to' must be after 'from'")}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "sales",
		"format": "csv",
		"from":   "2026-03-31",
		"to":     "2026-01-01",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

// -----------------------------------------------------------------------
// callerHasPermission helper tests (handler package)
// -----------------------------------------------------------------------

func TestCallerHasPermission_Wildcard_ReturnsTrue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(middleware.CtxAdminPermissions, []string{"*"})

	assert.True(t, callerHasPermission(c, "reports.financial"))
	assert.True(t, callerHasPermission(c, "any.thing"))
}

func TestCallerHasPermission_ExactMatch_ReturnsTrue(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(middleware.CtxAdminPermissions, []string{"reports.financial", "reports.view"})

	assert.True(t, callerHasPermission(c, "reports.financial"))
	assert.True(t, callerHasPermission(c, "reports.view"))
	assert.False(t, callerHasPermission(c, "users.ban"))
}

func TestCallerHasPermission_PrefixWildcard_ReturnsTrue(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(middleware.CtxAdminPermissions, []string{"reports.*"})

	assert.True(t, callerHasPermission(c, "reports.view"))
	assert.True(t, callerHasPermission(c, "reports.financial"))
	assert.False(t, callerHasPermission(c, "users.view"))
}

func TestCallerHasPermission_NoPermissionsInCtx_ReturnsFalse(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	// CtxAdminPermissions not set at all.

	assert.False(t, callerHasPermission(c, "reports.financial"))
}

func TestCallerHasPermission_WrongTypeInCtx_ReturnsFalse(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	// Store wrong type (string instead of []string).
	c.Set(middleware.CtxAdminPermissions, "reports.financial")

	assert.False(t, callerHasPermission(c, "reports.financial"))
}

// -----------------------------------------------------------------------
// Filename passed through to Content-Disposition header
// -----------------------------------------------------------------------

func TestGetReportExport_CSV_FilenameInContentDisposition(t *testing.T) {
	svc := &mockExportService{
		rows:     [][]string{{"date"}, {"2026-01-01"}},
		filename: "admin-orders-2026-01-01-2026-03-31",
		rowCount: 1,
	}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "orders",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	require.Equal(t, http.StatusOK, w.Code)
	disposition := w.Header().Get("Content-Disposition")
	assert.Contains(t, disposition, "admin-orders-2026-01-01-2026-03-31.csv")
}

func TestGetReportExport_XLSX_FilenameInContentDisposition(t *testing.T) {
	svc := &mockExportService{
		rows:     [][]string{{"date"}, {"2026-01-01"}},
		filename: "admin-vendors-2026-01-01-2026-03-31",
		rowCount: 1,
	}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "vendors",
		"format": "xlsx",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	require.Equal(t, http.StatusOK, w.Code)
	disposition := w.Header().Get("Content-Disposition")
	assert.Contains(t, disposition, "admin-vendors-2026-01-01-2026-03-31.xlsx")
}

// -----------------------------------------------------------------------
// Empty rows: export must still succeed (edge case for empty result set)
// -----------------------------------------------------------------------

func TestGetReportExport_EmptyRows_CSV_Returns200(t *testing.T) {
	svc := &mockExportService{
		rows:     [][]string{},
		filename: "admin-promotions-2026-01-01-2026-03-31",
		rowCount: 0,
	}
	r := reportHandlerWithMocks(svc, []string{"reports.view"})

	w := doExportRequest(r, map[string]string{
		"type":   "promotions",
		"format": "csv",
		"from":   "2026-01-01",
		"to":     "2026-03-31",
	})

	// Handler does not gate on empty rows — streamer handles it gracefully.
	assert.Equal(t, http.StatusOK, w.Code)
}
