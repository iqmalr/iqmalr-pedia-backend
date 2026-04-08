package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
)

// -----------------------------------------------------------------------
// mockSalesReportClient — hand-written mock for client.SalesReportClient.
// -----------------------------------------------------------------------

type mockSalesReportClient struct {
	salesAgg              *client.SalesAggregateResponse
	salesAggErr           error
	ordersAgg             *client.OrdersAggregateResponse
	ordersAggErr          error
	financialAgg          *client.FinancialAggregateResponse
	financialAggErr       error
	couponUsage           *client.CouponUsageAggregateResult
	couponUsageErr        error
	retentionCohort       *client.RetentionCohortResult
	retentionCohortErr    error
	productsByIDs         []client.ProductCategoryItem
	productsByIDsErr      error
	vendorNamesByIDs      map[string]string
	vendorNamesByIDsErr   error
	vendorPerformance     *client.VendorPerformanceResult
	vendorPerformanceErr  error
	userCohort            *client.UserCohortResult
	userCohortErr         error
}

func (m *mockSalesReportClient) GetSalesAggregate(_ context.Context, _ client.ReportSalesAggregateParams) (*client.SalesAggregateResponse, error) {
	return m.salesAgg, m.salesAggErr
}
func (m *mockSalesReportClient) GetOrdersAggregate(_ context.Context, _, _ time.Time, _, _ string) (*client.OrdersAggregateResponse, error) {
	return m.ordersAgg, m.ordersAggErr
}
func (m *mockSalesReportClient) GetFinancialAggregate(_ context.Context, _, _ time.Time, _ string) (*client.FinancialAggregateResponse, error) {
	return m.financialAgg, m.financialAggErr
}
func (m *mockSalesReportClient) FetchCouponUsageAggregate(_ context.Context, _, _ time.Time) (*client.CouponUsageAggregateResult, error) {
	return m.couponUsage, m.couponUsageErr
}
func (m *mockSalesReportClient) FetchOrderRetentionCohort(_ context.Context, _, _ time.Time) (*client.RetentionCohortResult, error) {
	return m.retentionCohort, m.retentionCohortErr
}
func (m *mockSalesReportClient) GetProductsByIDs(_ context.Context, _ []string) ([]client.ProductCategoryItem, error) {
	return m.productsByIDs, m.productsByIDsErr
}
func (m *mockSalesReportClient) GetVendorNamesByIDs(_ context.Context, _ []string) (map[string]string, error) {
	return m.vendorNamesByIDs, m.vendorNamesByIDsErr
}
func (m *mockSalesReportClient) FetchVendorPerformance(_ context.Context, _, _ time.Time, _, _ int, _, _ string) (*client.VendorPerformanceResult, error) {
	return m.vendorPerformance, m.vendorPerformanceErr
}
func (m *mockSalesReportClient) FetchUserCohort(_ context.Context, _, _ time.Time) (*client.UserCohortResult, error) {
	return m.userCohort, m.userCohortErr
}

// compile-time assertion: mockSalesReportClient must satisfy SalesReportClient.
var _ client.SalesReportClient = (*mockSalesReportClient)(nil)

// -----------------------------------------------------------------------
// Test helpers
// mockAuditRepo is declared in user_admin_service_test.go (same package).
// stubCache is declared in dashboard_service_test.go (same package).
// -----------------------------------------------------------------------

func newReportSvc(t *testing.T, mc client.SalesReportClient, c cache.Cache) ReportService {
	t.Helper()
	log := zaptest.NewLogger(t)
	return NewReportService(mc, &mockAuditRepo{}, c, log)
}

// validSalesReq returns a minimal valid ReportQueryRequest for the sales endpoint.
func validSalesReq() dto.ReportQueryRequest {
	return dto.ReportQueryRequest{
		From:        "2026-01-01",
		To:          "2026-03-31",
		Granularity: "day",
	}
}

// minimalSalesAgg returns a populated SalesAggregateResponse for happy-path tests.
func minimalSalesAgg() *client.SalesAggregateResponse {
	r := &client.SalesAggregateResponse{}
	r.Summary.TotalRevenue = 450_000_000
	r.Summary.TotalOrders = 320
	r.Summary.AverageOrderValue = 1_406_250
	r.Summary.UniqueCustomers = 215
	r.TimeSeries = []struct {
		Bucket          string  `json:"bucket"`
		Revenue         float64 `json:"revenue"`
		Orders          int64   `json:"orders"`
		UniqueCustomers int64   `json:"unique_customers"`
	}{{Bucket: "2026-01-01", Revenue: 45_000_000, Orders: 32}}
	r.TopProducts = []struct {
		ProductID string  `json:"product_id"`
		UnitsSold int64   `json:"units_sold"`
		Revenue   float64 `json:"revenue"`
	}{{ProductID: "prod-001", UnitsSold: 50, Revenue: 750_000_000}}
	r.TopVendors = []struct {
		VendorID string  `json:"vendor_id"`
		Revenue  float64 `json:"revenue"`
		Orders   int64   `json:"orders"`
	}{{VendorID: "vendor-001", Revenue: 300_000_000, Orders: 200}}
	return r
}

// minimalOrdersAgg returns a populated OrdersAggregateResponse for happy-path tests.
func minimalOrdersAgg() *client.OrdersAggregateResponse {
	r := &client.OrdersAggregateResponse{}
	r.FulfillmentAvgHours = 36.5
	r.CancellationRate = 0.094
	r.ReturnRate = 0.025
	r.ByStatus = []struct {
		Status     string  `json:"status"`
		Count      int64   `json:"count"`
		Percentage float64 `json:"percentage"`
	}{
		{Status: "delivered", Count: 250, Percentage: 78.1},
		{Status: "cancelled", Count: 30, Percentage: 9.4},
	}
	r.TimeSeries = []struct {
		Bucket    string `json:"bucket"`
		Created   int64  `json:"created"`
		Completed int64  `json:"completed"`
		Cancelled int64  `json:"cancelled"`
	}{{Bucket: "2026-01-01", Created: 32, Completed: 28, Cancelled: 3}}
	return r
}

// minimalFinancialAgg returns a populated FinancialAggregateResponse.
func minimalFinancialAgg() *client.FinancialAggregateResponse {
	r := &client.FinancialAggregateResponse{
		GMV:            450_000_000,
		CommissionFees: 22_500_000,
		PaymentFees:    900_000,
		PromotionCosts: 4_500_000,
		NetRevenue:     13_000_000,
		RefundAmount:   5_000_000,
		RefundCount:    8,
	}
	r.PayoutsPending.Count = 12
	r.PayoutsPending.Amount = 8_000_000
	r.PayoutsCompleted.Count = 85
	r.PayoutsCompleted.Amount = 95_000_000
	return r
}

// -----------------------------------------------------------------------
// Sales report tests
// -----------------------------------------------------------------------

func TestSalesReport_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		productsByIDs:    []client.ProductCategoryItem{{ID: "prod-001", Name: "Laptop ASUS ROG"}},
		vendorNamesByIDs: map[string]string{"vendor-001": "Toko Elektronik Jaya"},
	}
	svc := newReportSvc(t, mc, cache.NewNoopCache())
	adminID := uuid.New()

	result, err := svc.Sales(context.Background(), adminID, validSalesReq())

	require.NoError(t, err)
	require.NotNil(t, result)

	// summary fields must map exactly to upstream values
	assert.Equal(t, float64(450_000_000), result.Summary.TotalRevenue)
	assert.Equal(t, int64(320), result.Summary.TotalOrders)
	assert.Equal(t, float64(1_406_250), result.Summary.AverageOrderValue)
	assert.Equal(t, int64(215), result.Summary.UniqueCustomers)

	// time_series must be mapped with Bucket→Date rename
	require.Len(t, result.TimeSeries, 1)
	assert.Equal(t, "2026-01-01", result.TimeSeries[0].Date)
	assert.Equal(t, float64(45_000_000), result.TimeSeries[0].Revenue)
	assert.Equal(t, int64(32), result.TimeSeries[0].Orders)

	// top_products must be enriched with product names
	require.Len(t, result.TopProducts, 1)
	assert.Equal(t, "prod-001", result.TopProducts[0].ProductID)
	assert.Equal(t, "Laptop ASUS ROG", result.TopProducts[0].Name)
	assert.Equal(t, int64(50), result.TopProducts[0].UnitsSold)

	// top_vendors must be enriched with vendor names
	require.Len(t, result.TopVendors, 1)
	assert.Equal(t, "vendor-001", result.TopVendors[0].VendorID)
	assert.Equal(t, "Toko Elektronik Jaya", result.TopVendors[0].Name)

	// by_category and by_vendor_tier are empty (no backing data available)
	assert.Empty(t, result.ByCategory)
	assert.Empty(t, result.ByVendorTier)

	// comparison must be absent when compare_previous is false (default)
	assert.Nil(t, result.Comparison)
}

func TestSalesReport_ComparePrevious_AttachesComparison(t *testing.T) {
	// GetSalesAggregate is called twice: current period then previous period.
	// altSalesAggMock sequences responses per call index.
	prevAgg := minimalSalesAgg()
	prevAgg.Summary.TotalRevenue = 390_000_000
	prevAgg.Summary.TotalOrders = 280

	currAgg := minimalSalesAgg() // 450M / 320 orders

	altMock := &altSalesAggMock{
		responses: []*client.SalesAggregateResponse{currAgg, prevAgg},
		errOnCall: -1, // never error
	}
	altMock.vendorNamesByIDs = map[string]string{}

	svc := newReportSvc(t, altMock, cache.NewNoopCache())
	req := validSalesReq()
	req.ComparePrevious = true

	result, err := svc.Sales(context.Background(), uuid.New(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Comparison, "comparison block must be present when compare_previous=true")

	assert.Equal(t, float64(390_000_000), result.Comparison.PreviousRevenue)
	assert.Equal(t, int64(280), result.Comparison.PreviousOrders)
	// revenue_delta_pct = (450M - 390M) / 390M * 100 ≈ 15.38%
	assert.InDelta(t, 15.38, result.Comparison.RevenueDeltaPct, 0.05)
	// orders_delta_pct = (320 - 280) / 280 * 100 ≈ 14.29%
	assert.InDelta(t, 14.29, result.Comparison.OrdersDeltaPct, 0.05)
}

func TestSalesReport_ComparePrevious_UpstreamFailure_ComparisonOmitted(t *testing.T) {
	// First call returns normally; second call (previous period) errors.
	errMock := &altSalesAggMock{
		responses: []*client.SalesAggregateResponse{minimalSalesAgg()},
		errOnCall: 1, // error on the second call (index 1 = previous period)
	}
	errMock.vendorNamesByIDs = map[string]string{}
	svc := newReportSvc(t, errMock, cache.NewNoopCache())
	req := validSalesReq()
	req.ComparePrevious = true

	result, err := svc.Sales(context.Background(), uuid.New(), req)

	require.NoError(t, err, "upstream failure on compare_previous must not propagate as error")
	assert.Nil(t, result.Comparison, "comparison must be nil when previous-period fetch fails")
}

func TestSalesReport_CacheHit_SkipsUpstream(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAggErr: errors.New("must not be called"),
	}
	cachedPayload := `{
		"summary":{"total_revenue":111,"total_orders":5,"average_order_value":22.2,"unique_customers":3},
		"by_category":[],"by_vendor_tier":[],"top_products":[],"top_vendors":[],"time_series":[]
	}`
	stub := &stubCache{hit: true, raw: cachedPayload}
	svc := newReportSvc(t, mc, stub)

	result, err := svc.Sales(context.Background(), uuid.New(), validSalesReq())

	require.NoError(t, err)
	assert.Equal(t, float64(111), result.Summary.TotalRevenue, "must return cached data, not call upstream")
}

func TestSalesReport_UpstreamError_PropagatesError(t *testing.T) {
	mc := &mockSalesReportClient{salesAggErr: errors.New("tx-service unavailable")}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	_, err := svc.Sales(context.Background(), uuid.New(), validSalesReq())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "sales aggregate upstream")
}

func TestSalesReport_ValidationError_InvalidDateRange(t *testing.T) {
	mc := &mockSalesReportClient{}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	// to is before from
	req := dto.ReportQueryRequest{From: "2026-03-31", To: "2026-01-01"}
	_, err := svc.Sales(context.Background(), uuid.New(), req)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation:")
}

func TestSalesReport_ValidationError_InvalidGranularity(t *testing.T) {
	mc := &mockSalesReportClient{}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := validSalesReq()
	req.Granularity = "quarter" // not a valid value
	_, err := svc.Sales(context.Background(), uuid.New(), req)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation:")
}

func TestSalesReport_ProductEnrichmentFailure_NamesBlank_NoError(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		productsByIDsErr: errors.New("product-service down"),
		vendorNamesByIDs: map[string]string{},
	}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	result, err := svc.Sales(context.Background(), uuid.New(), validSalesReq())

	require.NoError(t, err, "product enrichment failure must degrade gracefully")
	require.Len(t, result.TopProducts, 1)
	assert.Equal(t, "", result.TopProducts[0].Name, "name must be empty when enrichment fails")
}

func TestSalesReport_VendorEnrichmentFailure_NamesBlank_NoError(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:            minimalSalesAgg(),
		vendorNamesByIDsErr: errors.New("vendor-service down"),
	}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	result, err := svc.Sales(context.Background(), uuid.New(), validSalesReq())

	require.NoError(t, err, "vendor enrichment failure must degrade gracefully")
	require.Len(t, result.TopVendors, 1)
	assert.Equal(t, "", result.TopVendors[0].Name, "name must be empty when enrichment fails")
}

func TestSalesReport_DefaultGranularity_IsDayWhenEmpty(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		vendorNamesByIDs: map[string]string{},
	}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := validSalesReq()
	req.Granularity = "" // omit to trigger default

	result, err := svc.Sales(context.Background(), uuid.New(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestSalesReport_VendorIDFilter_Forwarded(t *testing.T) {
	// Verify the service doesn't block or reject vendor_id filter
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		vendorNamesByIDs: map[string]string{},
	}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := validSalesReq()
	req.VendorID = "vendor-uuid-123"

	result, err := svc.Sales(context.Background(), uuid.New(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestSalesReport_ProductIDsFilter_Parsed(t *testing.T) {
	mc := &mockSalesReportClient{
		salesAgg:         minimalSalesAgg(),
		vendorNamesByIDs: map[string]string{},
	}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := validSalesReq()
	req.ProductIDs = "prod-001, prod-002, prod-003"

	result, err := svc.Sales(context.Background(), uuid.New(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
}

// -----------------------------------------------------------------------
// Orders report tests
// -----------------------------------------------------------------------

func TestOrdersReport_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{ordersAgg: minimalOrdersAgg()}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := dto.ReportQueryRequest{From: "2026-01-01", To: "2026-03-31"}
	result, err := svc.Orders(context.Background(), uuid.New(), req)

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.InDelta(t, 36.5, result.FulfillmentAvgHours, 0.001)
	assert.InDelta(t, 0.094, result.CancellationRate, 0.001)
	assert.InDelta(t, 0.025, result.ReturnRate, 0.001)

	require.Len(t, result.ByStatus, 2)
	assert.Equal(t, "delivered", result.ByStatus[0].Status)
	assert.Equal(t, int64(250), result.ByStatus[0].Count)
	assert.InDelta(t, 78.1, result.ByStatus[0].Percentage, 0.01)
	assert.Equal(t, "cancelled", result.ByStatus[1].Status)

	require.Len(t, result.TimeSeries, 1)
	assert.Equal(t, "2026-01-01", result.TimeSeries[0].Date)
	assert.Equal(t, int64(32), result.TimeSeries[0].Created)
	assert.Equal(t, int64(28), result.TimeSeries[0].Completed)
	assert.Equal(t, int64(3), result.TimeSeries[0].Cancelled)
}

func TestOrdersReport_CacheHit_SkipsUpstream(t *testing.T) {
	mc := &mockSalesReportClient{
		ordersAggErr: errors.New("must not be called"),
	}
	cachedPayload := `{
		"by_status":[{"status":"delivered","count":99,"percentage":99.0}],
		"fulfillment_avg_hours":12.0,"cancellation_rate":0.01,"return_rate":0.005,
		"time_series":[]
	}`
	stub := &stubCache{hit: true, raw: cachedPayload}
	svc := newReportSvc(t, mc, stub)

	result, err := svc.Orders(context.Background(), uuid.New(), dto.ReportQueryRequest{
		From: "2026-01-01", To: "2026-03-31",
	})

	require.NoError(t, err)
	require.Len(t, result.ByStatus, 1)
	assert.Equal(t, int64(99), result.ByStatus[0].Count)
}

func TestOrdersReport_UpstreamError_PropagatesError(t *testing.T) {
	mc := &mockSalesReportClient{ordersAggErr: errors.New("tx-service unavailable")}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	_, err := svc.Orders(context.Background(), uuid.New(), dto.ReportQueryRequest{
		From: "2026-01-01", To: "2026-03-31",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "orders aggregate upstream")
}

func TestOrdersReport_ValidationError_ToBeforeFrom(t *testing.T) {
	mc := &mockSalesReportClient{}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	_, err := svc.Orders(context.Background(), uuid.New(), dto.ReportQueryRequest{
		From: "2026-12-01", To: "2026-01-01",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation:")
}

func TestOrdersReport_EmptyUpstreamResponse_ReturnsEmptySlices(t *testing.T) {
	mc := &mockSalesReportClient{
		ordersAgg: &client.OrdersAggregateResponse{},
	}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	result, err := svc.Orders(context.Background(), uuid.New(), dto.ReportQueryRequest{
		From: "2026-01-01", To: "2026-01-31",
	})

	require.NoError(t, err)
	assert.NotNil(t, result.ByStatus, "by_status must never be nil")
	assert.NotNil(t, result.TimeSeries, "time_series must never be nil")
	assert.Len(t, result.ByStatus, 0)
	assert.Len(t, result.TimeSeries, 0)
}

func TestOrdersReport_VendorIDFilter_DoesNotError(t *testing.T) {
	mc := &mockSalesReportClient{ordersAgg: minimalOrdersAgg()}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := dto.ReportQueryRequest{
		From:     "2026-01-01",
		To:       "2026-03-31",
		VendorID: "vendor-xyz",
	}
	result, err := svc.Orders(context.Background(), uuid.New(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestOrdersReport_ComparePrevious_DoesNotError(t *testing.T) {
	// compare_previous on orders is accepted but currently a no-op; must not error.
	mc := &mockSalesReportClient{ordersAgg: minimalOrdersAgg()}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := dto.ReportQueryRequest{
		From:            "2026-01-01",
		To:              "2026-03-31",
		ComparePrevious: true,
	}
	result, err := svc.Orders(context.Background(), uuid.New(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
}

// -----------------------------------------------------------------------
// Financial report tests
// -----------------------------------------------------------------------

func TestFinancialReport_HappyPath(t *testing.T) {
	mc := &mockSalesReportClient{financialAgg: minimalFinancialAgg()}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := dto.ReportQueryRequest{From: "2026-01-01", To: "2026-03-31"}
	result, err := svc.Financial(context.Background(), uuid.New(), req, false)

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, float64(450_000_000), result.GMV)
	assert.Equal(t, float64(22_500_000), result.PlatformRevenue.CommissionFees)
	assert.Equal(t, float64(900_000), result.PlatformRevenue.PaymentFees)
	assert.Equal(t, float64(4_500_000), result.PlatformRevenue.PromotionCosts)
	assert.Equal(t, int64(12), result.Payouts.Pending.Count)
	assert.Equal(t, float64(8_000_000), result.Payouts.Pending.Amount)
	assert.Equal(t, int64(85), result.Payouts.Completed.Count)
	assert.Equal(t, float64(95_000_000), result.Payouts.Completed.Amount)
	assert.Equal(t, float64(5_000_000), result.Refunds.TotalAmount)
	assert.Equal(t, int64(8), result.Refunds.Count)
	assert.Equal(t, float64(13_000_000), result.NetRevenue)
}

func TestFinancialReport_CacheHit_SkipsUpstream(t *testing.T) {
	mc := &mockSalesReportClient{
		financialAggErr: errors.New("must not be called"),
	}
	cachedPayload := `{
		"gmv":999,"platform_revenue":{"commission_fees":10,"payment_fees":5,"promotion_costs":2},
		"payouts":{"pending":{"count":1,"amount":100},"completed":{"count":2,"amount":200}},
		"refunds":{"total_amount":50,"count":1},"net_revenue":942
	}`
	stub := &stubCache{hit: true, raw: cachedPayload}
	svc := newReportSvc(t, mc, stub)

	result, err := svc.Financial(context.Background(), uuid.New(), dto.ReportQueryRequest{
		From: "2026-01-01", To: "2026-03-31",
	}, false)

	require.NoError(t, err)
	assert.Equal(t, float64(999), result.GMV)
}

func TestFinancialReport_NoCacheFlag_WithPermission_BypassesCache(t *testing.T) {
	mc := &mockSalesReportClient{financialAgg: minimalFinancialAgg()}
	// Even when cache says hit, the live value must be used if nocache+canBypassCache.
	cachedPayload := `{
		"gmv":0,"platform_revenue":{"commission_fees":0,"payment_fees":0,"promotion_costs":0},
		"payouts":{"pending":{"count":0,"amount":0},"completed":{"count":0,"amount":0}},
		"refunds":{"total_amount":0,"count":0},"net_revenue":0
	}`
	stub := &stubCache{hit: true, raw: cachedPayload}
	svc := newReportSvc(t, mc, stub)

	req := dto.ReportQueryRequest{From: "2026-01-01", To: "2026-03-31", NoCache: true}
	result, err := svc.Financial(context.Background(), uuid.New(), req, true /* canBypassCache */)

	require.NoError(t, err)
	assert.Equal(t, float64(450_000_000), result.GMV, "live upstream data must override cache when nocache=true + canBypassCache=true")
}

func TestFinancialReport_NoCacheFlagWithoutPermission_StillUsesCache(t *testing.T) {
	// nocache=true but canBypassCache=false (caller has reports.view only, not reports.financial).
	mc := &mockSalesReportClient{
		financialAggErr: errors.New("must not be called"),
	}
	cachedPayload := `{
		"gmv":777,"platform_revenue":{"commission_fees":1,"payment_fees":1,"promotion_costs":1},
		"payouts":{"pending":{"count":0,"amount":0},"completed":{"count":0,"amount":0}},
		"refunds":{"total_amount":0,"count":0},"net_revenue":774
	}`
	stub := &stubCache{hit: true, raw: cachedPayload}
	svc := newReportSvc(t, mc, stub)

	req := dto.ReportQueryRequest{From: "2026-01-01", To: "2026-03-31", NoCache: true}
	result, err := svc.Financial(context.Background(), uuid.New(), req, false /* canBypassCache=false */)

	require.NoError(t, err)
	assert.Equal(t, float64(777), result.GMV, "cache must be used when canBypassCache=false regardless of nocache param")
}

func TestFinancialReport_UpstreamError_PropagatesError(t *testing.T) {
	mc := &mockSalesReportClient{financialAggErr: errors.New("tx-service error")}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	_, err := svc.Financial(context.Background(), uuid.New(), dto.ReportQueryRequest{
		From: "2026-01-01", To: "2026-03-31",
	}, false)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "financial aggregate upstream")
}

func TestFinancialReport_ValidationError_ToBeforeFrom(t *testing.T) {
	mc := &mockSalesReportClient{}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	_, err := svc.Financial(context.Background(), uuid.New(), dto.ReportQueryRequest{
		From: "2026-12-31", To: "2026-01-01",
	}, false)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation:")
}

func TestFinancialReport_ComparePrevious_DoesNotErrorWhenPreviousFetchFails(t *testing.T) {
	// compare_previous for financial is implemented but the block is currently a TODO.
	// The service must not error even when the second upstream call fails.
	callCount := 0
	altMock := &altFinancialAggMock{
		responses: []*client.FinancialAggregateResponse{minimalFinancialAgg()},
		errOnCall: 1, // second call errors
		callCount: &callCount,
	}
	svc := newReportSvc(t, altMock, cache.NewNoopCache())

	req := dto.ReportQueryRequest{
		From:            "2026-01-01",
		To:              "2026-03-31",
		ComparePrevious: true,
	}
	result, err := svc.Financial(context.Background(), uuid.New(), req, false)

	require.NoError(t, err, "compare_previous upstream failure must not propagate as error")
	require.NotNil(t, result)
	assert.Equal(t, float64(450_000_000), result.GMV)
}

func TestFinancialReport_VendorIDFilter_DoesNotError(t *testing.T) {
	mc := &mockSalesReportClient{financialAgg: minimalFinancialAgg()}
	svc := newReportSvc(t, mc, cache.NewNoopCache())

	req := dto.ReportQueryRequest{
		From:     "2026-01-01",
		To:       "2026-03-31",
		VendorID: "vendor-abc",
	}
	result, err := svc.Financial(context.Background(), uuid.New(), req, false)

	require.NoError(t, err)
	require.NotNil(t, result)
}

// -----------------------------------------------------------------------
// Cache key determinism test (shared across report types)
// -----------------------------------------------------------------------

func TestCacheKey_DeterministicAcrossParamOrders(t *testing.T) {
	k1 := cacheKey("sales", map[string]string{"from": "2026-01-01", "to": "2026-03-31", "granularity": "day"})
	k2 := cacheKey("sales", map[string]string{"to": "2026-03-31", "granularity": "day", "from": "2026-01-01"})
	assert.Equal(t, k1, k2, "cache key must be order-independent")
}

func TestCacheKey_DifferentTypesDifferentKeys(t *testing.T) {
	params := map[string]string{"from": "2026-01-01", "to": "2026-03-31"}
	assert.NotEqual(t, cacheKey("sales", params), cacheKey("orders", params))
	assert.NotEqual(t, cacheKey("sales", params), cacheKey("financial", params))
	assert.NotEqual(t, cacheKey("orders", params), cacheKey("financial", params))
}

// -----------------------------------------------------------------------
// parseWindow / parseDate helpers (unit tests for internal helpers)
// -----------------------------------------------------------------------

func TestParseWindow_ValidYYYYMMDD(t *testing.T) {
	from, to, err := parseWindow("2026-01-01", "2026-01-31")
	require.NoError(t, err)
	assert.Equal(t, 2026, from.Year())
	assert.Equal(t, time.January, from.Month())
	assert.Equal(t, 1, from.Day())
	// to is exclusive end-of-day (from+24h)
	assert.True(t, to.After(from))
}

func TestParseWindow_ValidRFC3339(t *testing.T) {
	from, to, err := parseWindow("2026-01-01T00:00:00Z", "2026-01-31T23:59:59Z")
	require.NoError(t, err)
	assert.True(t, to.After(from))
}

func TestParseWindow_ToEqualsFrom_Errors(t *testing.T) {
	// to == from after +24h is fine, but "to < from" must error.
	_, _, err := parseWindow("2026-03-01", "2026-02-01")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "'to' must be after 'from'")
}

func TestParseWindow_WindowExceedsMax_Errors(t *testing.T) {
	// maxWindowDays is 365; request 366-day window
	_, _, err := parseWindow("2025-01-01", "2026-01-03") // 367 days
	require.Error(t, err)
	assert.Contains(t, err.Error(), "≤")
}

func TestParseWindow_InvalidFromDate_Errors(t *testing.T) {
	_, _, err := parseWindow("not-a-date", "2026-01-31")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid 'from'")
}

func TestParseWindow_InvalidToDate_Errors(t *testing.T) {
	_, _, err := parseWindow("2026-01-01", "not-a-date")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid 'to'")
}

func TestValidateGranularity_Defaults(t *testing.T) {
	g, err := validateGranularity("")
	require.NoError(t, err)
	assert.Equal(t, "day", g)
}

func TestValidateGranularity_ValidValues(t *testing.T) {
	for _, v := range []string{"day", "week", "month"} {
		g, err := validateGranularity(v)
		require.NoError(t, err)
		assert.Equal(t, v, g)
	}
}

func TestValidateGranularity_InvalidValue_Errors(t *testing.T) {
	_, err := validateGranularity("quarter")
	require.Error(t, err)
}

// -----------------------------------------------------------------------
// altSalesAggMock — mock with per-call response sequencing for compare_previous.
// Satisfies client.SalesReportClient.
// -----------------------------------------------------------------------

type altSalesAggMock struct {
	mockSalesReportClient
	responses []*client.SalesAggregateResponse
	errOnCall int // -1 means no error
	callIdx   int
}

func (m *altSalesAggMock) GetSalesAggregate(_ context.Context, _ client.ReportSalesAggregateParams) (*client.SalesAggregateResponse, error) {
	idx := m.callIdx
	m.callIdx++
	if m.errOnCall >= 0 && idx == m.errOnCall {
		return nil, errors.New("simulated upstream error on previous-period call")
	}
	if idx < len(m.responses) {
		return m.responses[idx], nil
	}
	return &client.SalesAggregateResponse{}, nil
}

// compile-time assertion for altSalesAggMock.
var _ client.SalesReportClient = (*altSalesAggMock)(nil)

// -----------------------------------------------------------------------
// altFinancialAggMock — mock with per-call response sequencing for compare_previous.
// -----------------------------------------------------------------------

type altFinancialAggMock struct {
	mockSalesReportClient
	responses []*client.FinancialAggregateResponse
	errOnCall int
	callCount *int
	callIdx   int
}

func (m *altFinancialAggMock) GetFinancialAggregate(_ context.Context, _, _ time.Time, _ string) (*client.FinancialAggregateResponse, error) {
	idx := m.callIdx
	m.callIdx++
	if m.callCount != nil {
		*m.callCount++
	}
	if m.errOnCall >= 0 && idx == m.errOnCall {
		return nil, errors.New("simulated upstream error on previous-period call")
	}
	if idx < len(m.responses) {
		return m.responses[idx], nil
	}
	return &client.FinancialAggregateResponse{}, nil
}

// compile-time assertion for altFinancialAggMock.
var _ client.SalesReportClient = (*altFinancialAggMock)(nil)
