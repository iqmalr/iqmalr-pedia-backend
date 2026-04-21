// Package client provides HTTP client wrappers for calling internal endpoints
// exposed by other IqmalrPedia services.
package client

import (
	"context"
	"time"
)

// DashboardClient is the subset of InternalClient methods consumed by
// DashboardService. Declaring it as an interface allows the service to be
// unit-tested with a mock without spinning up real upstream services.
type DashboardClient interface {
	// GetOrderStats fetches aggregate order stats for the given time window.
	GetOrderStats(ctx context.Context, from, to time.Time) (*OrderStats, error)

	// GetOrderRevenueSeries fetches the daily revenue/order series.
	GetOrderRevenueSeries(ctx context.Context, from, to time.Time) ([]RevenuePoint, error)

	// GetUserStats fetches aggregate user stats for the given time window.
	GetUserStats(ctx context.Context, from, to time.Time) (*UserStats, error)

	// GetVendorStats fetches aggregate vendor stats for the given time window.
	GetVendorStats(ctx context.Context, from, to time.Time) (*VendorStats, error)

	// GetVendorPendingCount fetches the number of vendors awaiting verification.
	GetVendorPendingCount(ctx context.Context) (int64, error)

	// GetLowStockCount fetches the number of products below the given threshold.
	GetLowStockCount(ctx context.Context, threshold int) (int64, error)

	// GetDisputePendingCount fetches the number of open/unresolved disputes.
	// TODO(task-02): transaction-service does not yet expose
	// GET /internal/disputes/pending-count. This method currently returns (0, nil)
	// as a stub. Once that endpoint is implemented, remove the stub and wire the
	// real HTTP call here.
	GetDisputePendingCount(ctx context.Context) (int64, error)
}

// compile-time assertion that *InternalClient satisfies DashboardClient.
var _ DashboardClient = (*InternalClient)(nil)
