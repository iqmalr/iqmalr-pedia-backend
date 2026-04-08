package service

import (
	"context"
	"time"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
)

const (
	dashboardCacheKey = "admin:dashboard:v1"
	dashboardCacheTTL = 60 * time.Second
	lowStockThreshold = 10
)

// DashboardService fetches and aggregates data from upstream services.
type DashboardService interface {
	// GetDashboard returns the full dashboard payload. When bypassCache is true
	// the Redis cache is skipped entirely (equivalent to ?nocache=1).
	GetDashboard(ctx context.Context, bypassCache bool) (*dto.DashboardDTO, error)
	GetMetrics(ctx context.Context) (*dto.MetricsDTO, error)
	GetAlerts(ctx context.Context) (*dto.AlertsDTO, error)
}

// dashboardService is the concrete implementation.
type dashboardService struct {
	internalClient client.DashboardClient
	cache          cache.Cache
	log            *zap.Logger
}

// NewDashboardService creates a DashboardService.
func NewDashboardService(ic client.DashboardClient, c cache.Cache, log *zap.Logger) DashboardService {
	return &dashboardService{
		internalClient: ic,
		cache:          c,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// GetDashboard — fan-out to all upstreams; result cached for 60s.
// If a single upstream fails, that field is zeroed and a warning is logged.
// -----------------------------------------------------------------------

func (s *dashboardService) GetDashboard(ctx context.Context, bypassCache bool) (*dto.DashboardDTO, error) {
	// Cache check — skipped when bypassCache is true (e.g. ?nocache=1).
	if !bypassCache {
		var cached dto.DashboardDTO
		hit, err := s.cache.Get(ctx, dashboardCacheKey, &cached)
		if err != nil {
			s.log.Warn("dashboard cache get error", zap.Error(err))
		}
		if hit {
			s.log.Debug("dashboard cache hit")
			return &cached, nil
		}
		s.log.Debug("dashboard cache miss")
	} else {
		s.log.Debug("dashboard cache bypassed via nocache flag")
	}

	dashboard, err := s.fetchDashboard(ctx)
	if err != nil {
		return nil, err
	}

	// Cache the result; failure is non-fatal.
	if err := s.cache.Set(ctx, dashboardCacheKey, dashboard, dashboardCacheTTL); err != nil {
		s.log.Warn("dashboard cache set failed", zap.Error(err))
	}
	return dashboard, nil
}

// fetchDashboard fans out to all upstream services in parallel.
// Each upstream error is tolerated: the field is zeroed and a warn is logged.
func (s *dashboardService) fetchDashboard(ctx context.Context) (*dto.DashboardDTO, error) {
	now := time.Now().UTC()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	ago7 := now.AddDate(0, 0, -7)
	ago30 := now.AddDate(0, 0, -30)

	var (
		todayOrderStats   *client.OrderStats
		series7d          []client.RevenuePoint
		series30d         []client.RevenuePoint
		userStatsToday    *client.UserStats
		userStats30d      *client.UserStats
		vendorStatsToday  *client.VendorStats
		pendingVendors    int64
		lowStockProducts  int64
		unresolvedDisputes int64
	)

	g, gctx := errgroup.WithContext(ctx)

	// Today's order stats
	g.Go(func() error {
		stats, err := s.internalClient.GetOrderStats(gctx, todayStart, now)
		if err != nil {
			s.log.Warn("GetOrderStats (today) failed", zap.Error(err))
			return nil // partial: zeroed
		}
		todayOrderStats = stats
		return nil
	})

	// 7-day revenue series
	g.Go(func() error {
		pts, err := s.internalClient.GetOrderRevenueSeries(gctx, ago7, now)
		if err != nil {
			s.log.Warn("GetOrderRevenueSeries (7d) failed", zap.Error(err))
			return nil
		}
		series7d = pts
		return nil
	})

	// 30-day revenue + orders series
	g.Go(func() error {
		pts, err := s.internalClient.GetOrderRevenueSeries(gctx, ago30, now)
		if err != nil {
			s.log.Warn("GetOrderRevenueSeries (30d) failed", zap.Error(err))
			return nil
		}
		series30d = pts
		return nil
	})

	// Today's user stats
	g.Go(func() error {
		stats, err := s.internalClient.GetUserStats(gctx, todayStart, now)
		if err != nil {
			s.log.Warn("GetUserStats (today) failed", zap.Error(err))
			return nil
		}
		userStatsToday = stats
		return nil
	})

	// 30-day user stats (for users_30d trend)
	g.Go(func() error {
		stats, err := s.internalClient.GetUserStats(gctx, ago30, now)
		if err != nil {
			s.log.Warn("GetUserStats (30d) failed", zap.Error(err))
			return nil
		}
		userStats30d = stats
		return nil
	})

	// Today's vendor stats
	g.Go(func() error {
		stats, err := s.internalClient.GetVendorStats(gctx, todayStart, now)
		if err != nil {
			s.log.Warn("GetVendorStats (today) failed", zap.Error(err))
			return nil
		}
		vendorStatsToday = stats
		return nil
	})

	// Pending vendor count
	g.Go(func() error {
		count, err := s.internalClient.GetVendorPendingCount(gctx)
		if err != nil {
			s.log.Warn("GetVendorPendingCount failed", zap.Error(err))
			return nil
		}
		pendingVendors = count
		return nil
	})

	// Low-stock product count
	g.Go(func() error {
		count, err := s.internalClient.GetLowStockCount(gctx, lowStockThreshold)
		if err != nil {
			s.log.Warn("GetLowStockCount failed", zap.Error(err))
			return nil
		}
		lowStockProducts = count
		return nil
	})

	// Unresolved dispute count
	// TODO(task-02): returns 0 until transaction-service exposes
	// GET /internal/disputes/pending-count (see client.GetDisputePendingCount stub).
	g.Go(func() error {
		count, err := s.internalClient.GetDisputePendingCount(gctx)
		if err != nil {
			s.log.Warn("GetDisputePendingCount failed", zap.Error(err))
			return nil
		}
		unresolvedDisputes = count
		return nil
	})

	// errgroup never returns an error (we swallow upstream errors above), but
	// we still call Wait to ensure all goroutines finish.
	if err := g.Wait(); err != nil {
		return nil, err
	}

	// -----------------------------------------------------------------------
	// Assemble "today" block
	// -----------------------------------------------------------------------
	today := dto.DashboardToday{}
	if todayOrderStats != nil {
		today.Revenue = todayOrderStats.TotalRevenue
		today.Orders = todayOrderStats.TotalOrders
	}
	if userStatsToday != nil {
		today.NewUsers = userStatsToday.NewUsers
	}
	if vendorStatsToday != nil {
		today.NewVendors = vendorStatsToday.NewVendors
	}

	// -----------------------------------------------------------------------
	// Assemble trends
	// -----------------------------------------------------------------------
	revenue7d := revenuePointsToTrend(series7d)
	revenue30d := revenuePointsToTrend(series30d)
	orders7d := ordersPointsToTrend(series7d)

	// users_30d: the user-service stats endpoint returns aggregate counts, not
	// a per-day series. We synthesise a single "bucket" for the 30d window.
	// When user-service exposes a per-day series endpoint this can be improved.
	var users30d []dto.TrendPoint
	if userStats30d != nil {
		users30d = []dto.TrendPoint{
			{Date: ago30.Format("2006-01-02"), Users: userStats30d.NewUsers},
		}
	}

	trends := dto.DashboardTrends{
		Revenue7d:  nilToEmpty(revenue7d),
		Revenue30d: nilToEmpty(revenue30d),
		Orders7d:   nilToEmpty(orders7d),
		Users30d:   nilToEmpty(users30d),
	}

	// -----------------------------------------------------------------------
	// Assemble alerts_count
	// -----------------------------------------------------------------------
	alertsCount := dto.DashboardAlertsCount{
		PendingVendorVerifications: pendingVendors,
		UnresolvedDisputes:         unresolvedDisputes,
		LowStockProducts:           lowStockProducts,
	}

	return &dto.DashboardDTO{
		Today:       today,
		Trends:      trends,
		AlertsCount: alertsCount,
	}, nil
}

// -----------------------------------------------------------------------
// GetMetrics — today-only block, never cached.
// -----------------------------------------------------------------------

func (s *dashboardService) GetMetrics(ctx context.Context) (*dto.MetricsDTO, error) {
	now := time.Now().UTC()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	g, gctx := errgroup.WithContext(ctx)

	var (
		orderStats   *client.OrderStats
		userStats    *client.UserStats
		vendorStats  *client.VendorStats
	)

	g.Go(func() error {
		stats, err := s.internalClient.GetOrderStats(gctx, todayStart, now)
		if err != nil {
			s.log.Warn("GetMetrics: GetOrderStats failed", zap.Error(err))
			return nil
		}
		orderStats = stats
		return nil
	})

	g.Go(func() error {
		stats, err := s.internalClient.GetUserStats(gctx, todayStart, now)
		if err != nil {
			s.log.Warn("GetMetrics: GetUserStats failed", zap.Error(err))
			return nil
		}
		userStats = stats
		return nil
	})

	g.Go(func() error {
		stats, err := s.internalClient.GetVendorStats(gctx, todayStart, now)
		if err != nil {
			s.log.Warn("GetMetrics: GetVendorStats failed", zap.Error(err))
			return nil
		}
		vendorStats = stats
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	metrics := &dto.MetricsDTO{}
	if orderStats != nil {
		metrics.Revenue = orderStats.TotalRevenue
		metrics.Orders = orderStats.TotalOrders
	}
	if userStats != nil {
		metrics.NewUsers = userStats.NewUsers
	}
	if vendorStats != nil {
		metrics.NewVendors = vendorStats.NewVendors
	}
	return metrics, nil
}

// -----------------------------------------------------------------------
// GetAlerts — alert counts, never cached.
// -----------------------------------------------------------------------

func (s *dashboardService) GetAlerts(ctx context.Context) (*dto.AlertsDTO, error) {
	g, gctx := errgroup.WithContext(ctx)

	var (
		pendingVendors     int64
		lowStockProducts   int64
		unresolvedDisputes int64
	)

	g.Go(func() error {
		count, err := s.internalClient.GetVendorPendingCount(gctx)
		if err != nil {
			s.log.Warn("GetAlerts: GetVendorPendingCount failed", zap.Error(err))
			return nil
		}
		pendingVendors = count
		return nil
	})

	g.Go(func() error {
		count, err := s.internalClient.GetLowStockCount(gctx, lowStockThreshold)
		if err != nil {
			s.log.Warn("GetAlerts: GetLowStockCount failed", zap.Error(err))
			return nil
		}
		lowStockProducts = count
		return nil
	})

	// TODO(task-02): stub — returns 0 until transaction-service exposes
	// GET /internal/disputes/pending-count.
	g.Go(func() error {
		count, err := s.internalClient.GetDisputePendingCount(gctx)
		if err != nil {
			s.log.Warn("GetAlerts: GetDisputePendingCount failed", zap.Error(err))
			return nil
		}
		unresolvedDisputes = count
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return &dto.AlertsDTO{
		PendingVendorVerifications: pendingVendors,
		UnresolvedDisputes:         unresolvedDisputes,
		LowStockProducts:           lowStockProducts,
	}, nil
}

// -----------------------------------------------------------------------
// Conversion helpers
// -----------------------------------------------------------------------

func revenuePointsToTrend(pts []client.RevenuePoint) []dto.TrendPoint {
	out := make([]dto.TrendPoint, len(pts))
	for i, p := range pts {
		out[i] = dto.TrendPoint{Date: p.Date, Revenue: p.Revenue, Orders: p.Orders}
	}
	return out
}

func ordersPointsToTrend(pts []client.RevenuePoint) []dto.TrendPoint {
	out := make([]dto.TrendPoint, len(pts))
	for i, p := range pts {
		out[i] = dto.TrendPoint{Date: p.Date, Orders: p.Orders}
	}
	return out
}

// nilToEmpty returns an empty (non-nil) slice when the argument is nil.
// This prevents JSON marshalling from emitting "null" instead of [].
func nilToEmpty(pts []dto.TrendPoint) []dto.TrendPoint {
	if pts == nil {
		return []dto.TrendPoint{}
	}
	return pts
}
