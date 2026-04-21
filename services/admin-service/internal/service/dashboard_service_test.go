package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
)

// -----------------------------------------------------------------------
// mockDashboardClient — hand-written mock of client.DashboardClient.
// -----------------------------------------------------------------------

type mockDashboardClient struct {
	orderStats             *client.OrderStats
	orderStatsErr          error
	revenueSeries          []client.RevenuePoint
	revenueSeriesErr       error
	userStats              *client.UserStats
	userStatsErr           error
	vendorStats            *client.VendorStats
	vendorStatsErr         error
	vendorPendingCount     int64
	vendorPendingCountErr  error
	lowStockCount          int64
	lowStockCountErr       error
	disputePendingCount    int64
	disputePendingCountErr error
}

func (m *mockDashboardClient) GetOrderStats(_ context.Context, _, _ time.Time) (*client.OrderStats, error) {
	return m.orderStats, m.orderStatsErr
}
func (m *mockDashboardClient) GetOrderRevenueSeries(_ context.Context, _, _ time.Time) ([]client.RevenuePoint, error) {
	return m.revenueSeries, m.revenueSeriesErr
}
func (m *mockDashboardClient) GetUserStats(_ context.Context, _, _ time.Time) (*client.UserStats, error) {
	return m.userStats, m.userStatsErr
}
func (m *mockDashboardClient) GetVendorStats(_ context.Context, _, _ time.Time) (*client.VendorStats, error) {
	return m.vendorStats, m.vendorStatsErr
}
func (m *mockDashboardClient) GetVendorPendingCount(_ context.Context) (int64, error) {
	return m.vendorPendingCount, m.vendorPendingCountErr
}
func (m *mockDashboardClient) GetLowStockCount(_ context.Context, _ int) (int64, error) {
	return m.lowStockCount, m.lowStockCountErr
}
func (m *mockDashboardClient) GetDisputePendingCount(_ context.Context) (int64, error) {
	return m.disputePendingCount, m.disputePendingCountErr
}

// compile-time check
var _ client.DashboardClient = (*mockDashboardClient)(nil)

// -----------------------------------------------------------------------
// stubCache — minimal cache.Cache for hit/miss simulation.
// -----------------------------------------------------------------------

type stubCache struct {
	hit bool
	raw string // JSON to decode on Get
}

func (s *stubCache) Get(_ context.Context, _ string, dest any) (bool, error) {
	if !s.hit {
		return false, nil
	}
	if err := json.Unmarshal([]byte(s.raw), dest); err != nil {
		return false, err
	}
	return true, nil
}
func (s *stubCache) Set(_ context.Context, _ string, _ any, _ time.Duration) error { return nil }
func (s *stubCache) Delete(_ context.Context, _ string) error                       { return nil }
func (s *stubCache) DeleteByPrefix(_ context.Context, _ string) error               { return nil }

// compile-time check
var _ cache.Cache = (*stubCache)(nil)

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

func newSvc(t *testing.T, mc *mockDashboardClient, c cache.Cache) DashboardService {
	t.Helper()
	log := zaptest.NewLogger(t)
	return NewDashboardService(mc, c, log)
}

// -----------------------------------------------------------------------
// GetDashboard
// -----------------------------------------------------------------------

func TestGetDashboard_HappyPath(t *testing.T) {
	mc := &mockDashboardClient{
		orderStats:          &client.OrderStats{TotalOrders: 42, TotalRevenue: "4500000.00"},
		revenueSeries:       []client.RevenuePoint{{Date: "2026-04-01", Revenue: "3200000.00", Orders: 38}},
		userStats:           &client.UserStats{NewUsers: 15},
		vendorStats:         &client.VendorStats{NewVendors: 2},
		vendorPendingCount:  5,
		lowStockCount:       3,
		disputePendingCount: 1,
	}
	dashboard, err := newSvc(t, mc, cache.NewNoopCache()).GetDashboard(context.Background(), false)

	require.NoError(t, err)
	require.NotNil(t, dashboard)

	assert.Equal(t, "4500000.00", dashboard.Today.Revenue)
	assert.Equal(t, int64(42), dashboard.Today.Orders)
	assert.Equal(t, int64(15), dashboard.Today.NewUsers)
	assert.Equal(t, int64(2), dashboard.Today.NewVendors)

	// Trend arrays should be non-nil and non-empty (series was provided).
	assert.Len(t, dashboard.Trends.Revenue7d, 1)
	assert.Len(t, dashboard.Trends.Orders7d, 1)

	assert.Equal(t, int64(5), dashboard.AlertsCount.PendingVendorVerifications)
	assert.Equal(t, int64(1), dashboard.AlertsCount.UnresolvedDisputes)
	assert.Equal(t, int64(3), dashboard.AlertsCount.LowStockProducts)
}

func TestGetDashboard_CacheHit_SkipsUpstream(t *testing.T) {
	// Upstream client will error on every call — should never be reached.
	mc := &mockDashboardClient{
		orderStatsErr:    errors.New("must not be called"),
		revenueSeriesErr: errors.New("must not be called"),
	}
	cachedPayload := `{
		"today":{"revenue":"1000.00","orders":5,"new_users":1,"new_vendors":0},
		"trends":{"revenue_7d":[],"revenue_30d":[],"orders_7d":[],"users_30d":[]},
		"alerts_count":{"pending_vendor_verifications":0,"unresolved_disputes":0,"low_stock_products":0}
	}`
	stub := &stubCache{hit: true, raw: cachedPayload}
	svc := newSvc(t, mc, stub)

	dashboard, err := svc.GetDashboard(context.Background(), false)
	require.NoError(t, err)
	assert.Equal(t, "1000.00", dashboard.Today.Revenue)
	assert.Equal(t, int64(5), dashboard.Today.Orders)
}

func TestGetDashboard_NocacheBypassIgnoresCache(t *testing.T) {
	// Even though the stubCache says hit=true, bypassCache=true must fetch live.
	stub := &stubCache{hit: true, raw: `{"today":{"revenue":"STALE","orders":0,"new_users":0,"new_vendors":0},"trends":{"revenue_7d":[],"revenue_30d":[],"orders_7d":[],"users_30d":[]},"alerts_count":{"pending_vendor_verifications":0,"unresolved_disputes":0,"low_stock_products":0}}`}
	mc := &mockDashboardClient{
		orderStats: &client.OrderStats{TotalOrders: 99, TotalRevenue: "9000000.00"},
		userStats:  &client.UserStats{NewUsers: 7},
		vendorStats: &client.VendorStats{NewVendors: 1},
	}
	svc := newSvc(t, mc, stub)

	dashboard, err := svc.GetDashboard(context.Background(), true)
	require.NoError(t, err)
	assert.Equal(t, "9000000.00", dashboard.Today.Revenue, "live data must override cached payload")
}

func TestGetDashboard_PartialUpstreamFailure(t *testing.T) {
	// transaction-service down → revenue/orders zero; other fields still populated.
	mc := &mockDashboardClient{
		orderStatsErr:       errors.New("tx-svc unavailable"),
		revenueSeriesErr:    errors.New("tx-svc unavailable"),
		userStats:           &client.UserStats{NewUsers: 3},
		vendorStats:         &client.VendorStats{NewVendors: 1},
		vendorPendingCount:  2,
		lowStockCount:       1,
		disputePendingCount: 0,
	}
	dashboard, err := newSvc(t, mc, cache.NewNoopCache()).GetDashboard(context.Background(), false)

	require.NoError(t, err, "partial upstream failure must not propagate as error")
	assert.Equal(t, "", dashboard.Today.Revenue)
	assert.Equal(t, int64(0), dashboard.Today.Orders)
	assert.Equal(t, int64(3), dashboard.Today.NewUsers)
	assert.Equal(t, int64(2), dashboard.AlertsCount.PendingVendorVerifications)
}

func TestGetDashboard_TrendArraysNeverNull(t *testing.T) {
	// All calls fail → trend slices must be [] not nil (JSON must emit []).
	mc := &mockDashboardClient{
		orderStatsErr:          errors.New("fail"),
		revenueSeriesErr:       errors.New("fail"),
		userStatsErr:           errors.New("fail"),
		vendorStatsErr:         errors.New("fail"),
		vendorPendingCountErr:  errors.New("fail"),
		lowStockCountErr:       errors.New("fail"),
		disputePendingCountErr: errors.New("fail"),
	}
	dashboard, err := newSvc(t, mc, cache.NewNoopCache()).GetDashboard(context.Background(), false)

	require.NoError(t, err)
	assert.NotNil(t, dashboard.Trends.Revenue7d)
	assert.NotNil(t, dashboard.Trends.Revenue30d)
	assert.NotNil(t, dashboard.Trends.Orders7d)
	assert.NotNil(t, dashboard.Trends.Users30d)
}

// -----------------------------------------------------------------------
// GetMetrics
// -----------------------------------------------------------------------

func TestGetMetrics_HappyPath(t *testing.T) {
	mc := &mockDashboardClient{
		orderStats:  &client.OrderStats{TotalOrders: 10, TotalRevenue: "999.99"},
		userStats:   &client.UserStats{NewUsers: 4},
		vendorStats: &client.VendorStats{NewVendors: 1},
	}
	metrics, err := newSvc(t, mc, cache.NewNoopCache()).GetMetrics(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "999.99", metrics.Revenue)
	assert.Equal(t, int64(10), metrics.Orders)
	assert.Equal(t, int64(4), metrics.NewUsers)
	assert.Equal(t, int64(1), metrics.NewVendors)
}

func TestGetMetrics_PartialFailure_ZerosOnly(t *testing.T) {
	mc := &mockDashboardClient{
		orderStatsErr: errors.New("tx down"),
		userStats:     &client.UserStats{NewUsers: 2},
		vendorStats:   &client.VendorStats{NewVendors: 0},
	}
	metrics, err := newSvc(t, mc, cache.NewNoopCache()).GetMetrics(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "", metrics.Revenue)
	assert.Equal(t, int64(0), metrics.Orders)
	assert.Equal(t, int64(2), metrics.NewUsers)
}

func TestGetMetrics_AllFail_ReturnsEmpty(t *testing.T) {
	mc := &mockDashboardClient{
		orderStatsErr:  errors.New("fail"),
		userStatsErr:   errors.New("fail"),
		vendorStatsErr: errors.New("fail"),
	}
	metrics, err := newSvc(t, mc, cache.NewNoopCache()).GetMetrics(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "", metrics.Revenue)
	assert.Equal(t, int64(0), metrics.Orders)
	assert.Equal(t, int64(0), metrics.NewUsers)
	assert.Equal(t, int64(0), metrics.NewVendors)
}

// -----------------------------------------------------------------------
// GetAlerts
// -----------------------------------------------------------------------

func TestGetAlerts_HappyPath(t *testing.T) {
	mc := &mockDashboardClient{
		vendorPendingCount:  7,
		lowStockCount:       3,
		disputePendingCount: 2,
	}
	alerts, err := newSvc(t, mc, cache.NewNoopCache()).GetAlerts(context.Background())

	require.NoError(t, err)
	assert.Equal(t, int64(7), alerts.PendingVendorVerifications)
	assert.Equal(t, int64(2), alerts.UnresolvedDisputes)
	assert.Equal(t, int64(3), alerts.LowStockProducts)
}

func TestGetAlerts_AllUpstreamFail_ReturnsZero(t *testing.T) {
	mc := &mockDashboardClient{
		vendorPendingCountErr:  errors.New("fail"),
		lowStockCountErr:       errors.New("fail"),
		disputePendingCountErr: errors.New("fail"),
	}
	alerts, err := newSvc(t, mc, cache.NewNoopCache()).GetAlerts(context.Background())

	require.NoError(t, err)
	assert.Equal(t, int64(0), alerts.PendingVendorVerifications)
	assert.Equal(t, int64(0), alerts.UnresolvedDisputes)
	assert.Equal(t, int64(0), alerts.LowStockProducts)
}

func TestGetAlerts_DisputeStub_AlwaysZero(t *testing.T) {
	// Until the real endpoint exists, GetDisputePendingCount returns 0.
	// This test documents that expectation explicitly.
	mc := &mockDashboardClient{disputePendingCount: 0}
	alerts, err := newSvc(t, mc, cache.NewNoopCache()).GetAlerts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(0), alerts.UnresolvedDisputes,
		"disputes count must be 0 until transaction-service exposes the endpoint")
}
