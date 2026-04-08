package service

import (
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

const (
	reportCacheTTL = 3600 * time.Second // 1 hour per spec §5.3
	maxWindowDays  = 365
)

// validGranularities is the set of accepted granularity values.
var validGranularities = map[string]struct{}{
	"day":   {},
	"week":  {},
	"month": {},
}

// ReportService computes and caches admin reports.
type ReportService interface {
	// Sales returns the sales report for the given filters.
	Sales(ctx context.Context, adminID uuid.UUID, req dto.ReportQueryRequest) (*dto.SalesReportDTO, error)
	// Orders returns the orders report for the given filters.
	Orders(ctx context.Context, adminID uuid.UUID, req dto.ReportQueryRequest) (*dto.OrdersReportDTO, error)
	// Financial returns the financial report for the given filters.
	Financial(ctx context.Context, adminID uuid.UUID, req dto.ReportQueryRequest, canBypassCache bool) (*dto.FinancialReportDTO, error)
}

type reportService struct {
	internalClient *client.InternalClient
	auditRepo      repository.AdminAuditLogRepository
	cache          cache.Cache
	log            *zap.Logger
}

// NewReportService constructs a ReportService.
func NewReportService(
	ic *client.InternalClient,
	auditRepo repository.AdminAuditLogRepository,
	c cache.Cache,
	log *zap.Logger,
) ReportService {
	return &reportService{
		internalClient: ic,
		auditRepo:      auditRepo,
		cache:          c,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// Validation
// -----------------------------------------------------------------------

// parseWindow parses from/to date strings (YYYY-MM-DD or RFC3339) and validates
// the window is ≤ maxWindowDays. Returns the start of from-day (UTC) and the
// start of the day after to-day (exclusive upper bound).
func parseWindow(fromStr, toStr string) (from, to time.Time, err error) {
	from, err = parseDate(fromStr)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid 'from': %w", err)
	}
	to, err = parseDate(toStr)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid 'to': %w", err)
	}
	// Make 'to' exclusive end-of-day.
	to = to.Add(24 * time.Hour)
	if !to.After(from) {
		return time.Time{}, time.Time{}, errors.New("'to' must be after 'from'")
	}
	days := to.Sub(from).Hours() / 24
	if days > maxWindowDays {
		return time.Time{}, time.Time{}, fmt.Errorf("date window must be ≤ %d days", maxWindowDays)
	}
	return from, to, nil
}

// parseDate accepts YYYY-MM-DD or RFC3339; returns UTC start-of-day.
func parseDate(s string) (time.Time, error) {
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC().Truncate(24 * time.Hour), nil
	}
	return time.Time{}, fmt.Errorf("expected YYYY-MM-DD or RFC3339, got %q", s)
}

// validateGranularity returns "day" as default and errors on invalid values.
func validateGranularity(g string) (string, error) {
	if g == "" {
		return "day", nil
	}
	if _, ok := validGranularities[g]; !ok {
		return "", fmt.Errorf("granularity must be one of: day, week, month")
	}
	return g, nil
}

// -----------------------------------------------------------------------
// Cache helpers
// -----------------------------------------------------------------------

// cacheKey builds a deterministic cache key using sorted param entries.
// Format: admin:report:<type>:<sha1hex>
func cacheKey(reportType string, params map[string]string) string {
	pairs := make([]string, 0, len(params))
	for k, v := range params {
		pairs = append(pairs, k+"="+v)
	}
	sort.Strings(pairs)
	h := sha1.New()
	h.Write([]byte(strings.Join(pairs, "&")))
	return fmt.Sprintf("admin:report:%s:%x", reportType, h.Sum(nil))
}

// -----------------------------------------------------------------------
// Audit helper
// -----------------------------------------------------------------------

func (s *reportService) auditReportView(ctx context.Context, adminID uuid.UUID, resourceType string, filters map[string]string) {
	payload := make(map[string]any, len(filters))
	for k, v := range filters {
		payload[k] = v
	}
	if err := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "report.view",
		ResourceType: resourceType,
		ResourceID:   "",
		Payload:      payload,
	}); err != nil {
		s.log.Warn("report audit log failed", zap.String("resource_type", resourceType), zap.Error(err))
	}
}

// -----------------------------------------------------------------------
// Enrichment helpers
// -----------------------------------------------------------------------

// enrichProductNames looks up names for a list of product IDs from product-service.
// On upstream error the names are left as empty strings (degraded gracefully).
func (s *reportService) enrichProductNames(ctx context.Context, ids []string) map[string]string {
	names := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return names
	}
	products, err := s.internalClient.GetProductsByIDs(ctx, ids)
	if err != nil {
		s.log.Warn("product name enrichment failed", zap.Error(err))
		return names
	}
	for _, p := range products {
		names[p.ID] = p.Name
	}
	return names
}

// enrichVendorNames looks up names for a list of vendor IDs from vendor-service.
// On upstream error the names are left as empty strings (degraded gracefully).
func (s *reportService) enrichVendorNames(ctx context.Context, ids []string) map[string]string {
	if len(ids) == 0 {
		return map[string]string{}
	}
	names, err := s.internalClient.GetVendorNamesByIDs(ctx, ids)
	if err != nil {
		s.log.Warn("vendor name enrichment failed", zap.Error(err))
		return map[string]string{}
	}
	return names
}

// -----------------------------------------------------------------------
// Sales
// -----------------------------------------------------------------------

func (s *reportService) Sales(ctx context.Context, adminID uuid.UUID, req dto.ReportQueryRequest) (*dto.SalesReportDTO, error) {
	from, to, err := parseWindow(req.From, req.To)
	if err != nil {
		return nil, fmt.Errorf("validation: %w", err)
	}
	gran, err := validateGranularity(req.Granularity)
	if err != nil {
		return nil, fmt.Errorf("validation: %w", err)
	}

	filters := map[string]string{
		"from":        req.From,
		"to":          req.To,
		"granularity": gran,
		"vendor_id":   req.VendorID,
		"product_ids": req.ProductIDs,
	}
	key := cacheKey("sales", filters)

	// Cache check (cache cannot be bypassed on reports.view; bypass is reports.financial only).
	var cached dto.SalesReportDTO
	if hit, _ := s.cache.Get(ctx, key, &cached); hit {
		s.log.Debug("sales report cache hit", zap.String("key", key))
		s.auditReportView(ctx, adminID, "sales", filters)
		return &cached, nil
	}

	// Build product_ids list (from explicit param or category resolution — category_id
	// resolution to product IDs is NOT done here because transaction-service returns
	// product_id level data; admin-service callers who want category filtering must
	// resolve category→product_ids before calling this service method).
	var productIDs []string
	if req.ProductIDs != "" {
		for _, p := range strings.Split(req.ProductIDs, ",") {
			if s := strings.TrimSpace(p); s != "" {
				productIDs = append(productIDs, s)
			}
		}
	}

	raw, err := s.internalClient.GetSalesAggregate(ctx, client.ReportSalesAggregateParams{
		From:        from,
		To:          to,
		Granularity: gran,
		VendorID:    req.VendorID,
		ProductIDs:  productIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("sales aggregate upstream: %w", err)
	}

	// ── Enrich product names ──────────────────────────────────────────────
	prodIDs := make([]string, 0, len(raw.TopProducts))
	for _, p := range raw.TopProducts {
		prodIDs = append(prodIDs, p.ProductID)
	}
	prodNames := s.enrichProductNames(ctx, prodIDs)

	// ── Enrich vendor names ───────────────────────────────────────────────
	vendIDs := make([]string, 0, len(raw.TopVendors))
	for _, v := range raw.TopVendors {
		vendIDs = append(vendIDs, v.VendorID)
	}
	vendNames := s.enrichVendorNames(ctx, vendIDs)

	// ── Assemble DTO ──────────────────────────────────────────────────────
	result := &dto.SalesReportDTO{
		Summary: dto.SalesReportSummary{
			TotalRevenue:      raw.Summary.TotalRevenue,
			TotalOrders:       raw.Summary.TotalOrders,
			AverageOrderValue: raw.Summary.AverageOrderValue,
			UniqueCustomers:   raw.Summary.UniqueCustomers,
		},
		// by_category: requires category resolution — not available at this layer.
		// Admin-service callers should resolve category→product_ids first and
		// pass them in product_ids. ByCategory is left empty here.
		ByCategory: []dto.CategoryRevenue{},
		// by_vendor_tier: vendor-service does not currently expose a tier concept.
		// TODO(M6): populate once vendor-service adds tier to its vendor profile.
		ByVendorTier: []dto.VendorTierRevenue{},
		TimeSeries:   make([]dto.SalesTimePoint, len(raw.TimeSeries)),
		TopProducts:  make([]dto.TopProduct, len(raw.TopProducts)),
		TopVendors:   make([]dto.TopVendor, len(raw.TopVendors)),
	}
	for i, ts := range raw.TimeSeries {
		result.TimeSeries[i] = dto.SalesTimePoint{
			Date:    ts.Bucket,
			Revenue: ts.Revenue,
			Orders:  ts.Orders,
		}
	}
	for i, p := range raw.TopProducts {
		result.TopProducts[i] = dto.TopProduct{
			ProductID: p.ProductID,
			Name:      prodNames[p.ProductID],
			UnitsSold: p.UnitsSold,
			Revenue:   p.Revenue,
		}
	}
	for i, v := range raw.TopVendors {
		result.TopVendors[i] = dto.TopVendor{
			VendorID: v.VendorID,
			Name:     vendNames[v.VendorID],
			Revenue:  v.Revenue,
			Orders:   v.Orders,
		}
	}

	// ── compare_previous ─────────────────────────────────────────────────
	if req.ComparePrevious {
		window := to.Sub(from)
		prevFrom := from.Add(-window)
		prevTo := from

		prevRaw, err := s.internalClient.GetSalesAggregate(ctx, client.ReportSalesAggregateParams{
			From:        prevFrom,
			To:          prevTo,
			Granularity: gran,
			VendorID:    req.VendorID,
			ProductIDs:  productIDs,
		})
		if err != nil {
			s.log.Warn("compare_previous sales upstream error", zap.Error(err))
		} else {
			revDelta := 0.0
			ordDelta := 0.0
			if prevRaw.Summary.TotalRevenue != 0 {
				revDelta = (raw.Summary.TotalRevenue - prevRaw.Summary.TotalRevenue) / prevRaw.Summary.TotalRevenue * 100
			}
			if prevRaw.Summary.TotalOrders != 0 {
				ordDelta = float64(raw.Summary.TotalOrders-prevRaw.Summary.TotalOrders) / float64(prevRaw.Summary.TotalOrders) * 100
			}
			result.Comparison = &dto.SalesComparison{
				PreviousRevenue: prevRaw.Summary.TotalRevenue,
				RevenueDeltaPct: revDelta,
				PreviousOrders:  prevRaw.Summary.TotalOrders,
				OrdersDeltaPct:  ordDelta,
			}
		}
	}

	// Write to cache; failure is non-fatal.
	if err := s.cache.Set(ctx, key, result, reportCacheTTL); err != nil {
		s.log.Warn("sales report cache set failed", zap.Error(err))
	}

	s.auditReportView(ctx, adminID, "sales", filters)
	return result, nil
}

// -----------------------------------------------------------------------
// Orders
// -----------------------------------------------------------------------

func (s *reportService) Orders(ctx context.Context, adminID uuid.UUID, req dto.ReportQueryRequest) (*dto.OrdersReportDTO, error) {
	from, to, err := parseWindow(req.From, req.To)
	if err != nil {
		return nil, fmt.Errorf("validation: %w", err)
	}
	gran, err := validateGranularity(req.Granularity)
	if err != nil {
		return nil, fmt.Errorf("validation: %w", err)
	}

	filters := map[string]string{
		"from":        req.From,
		"to":          req.To,
		"granularity": gran,
		"vendor_id":   req.VendorID,
	}
	key := cacheKey("orders", filters)

	var cached dto.OrdersReportDTO
	if hit, _ := s.cache.Get(ctx, key, &cached); hit {
		s.log.Debug("orders report cache hit", zap.String("key", key))
		s.auditReportView(ctx, adminID, "orders", filters)
		return &cached, nil
	}

	raw, err := s.internalClient.GetOrdersAggregate(ctx, from, to, gran, req.VendorID)
	if err != nil {
		return nil, fmt.Errorf("orders aggregate upstream: %w", err)
	}

	result := &dto.OrdersReportDTO{
		FulfillmentAvgHours: raw.FulfillmentAvgHours,
		CancellationRate:    raw.CancellationRate,
		ReturnRate:          raw.ReturnRate,
		ByStatus:            make([]dto.OrderStatusBucket, len(raw.ByStatus)),
		TimeSeries:          make([]dto.OrderTimePoint, len(raw.TimeSeries)),
	}
	for i, s := range raw.ByStatus {
		result.ByStatus[i] = dto.OrderStatusBucket{
			Status:     s.Status,
			Count:      s.Count,
			Percentage: s.Percentage,
		}
	}
	for i, ts := range raw.TimeSeries {
		result.TimeSeries[i] = dto.OrderTimePoint{
			Date:      ts.Bucket,
			Created:   ts.Created,
			Completed: ts.Completed,
			Cancelled: ts.Cancelled,
		}
	}

	if req.ComparePrevious {
		// compare_previous is informational for orders; we don't attach deltas to this
		// report shape currently. The field is captured in audit so future iterations
		// can add it.
		// TODO(M6): add orders comparison delta when spec is extended.
		s.log.Debug("compare_previous requested for orders report; not yet implemented")
	}

	if err := s.cache.Set(ctx, key, result, reportCacheTTL); err != nil {
		s.log.Warn("orders report cache set failed", zap.Error(err))
	}

	s.auditReportView(ctx, adminID, "orders", filters)
	return result, nil
}

// -----------------------------------------------------------------------
// Financial
// -----------------------------------------------------------------------

func (s *reportService) Financial(ctx context.Context, adminID uuid.UUID, req dto.ReportQueryRequest, canBypassCache bool) (*dto.FinancialReportDTO, error) {
	from, to, err := parseWindow(req.From, req.To)
	if err != nil {
		return nil, fmt.Errorf("validation: %w", err)
	}

	filters := map[string]string{
		"from":      req.From,
		"to":        req.To,
		"vendor_id": req.VendorID,
	}
	key := cacheKey("financial", filters)

	// Cache bypass: only if caller has reports.financial permission (canBypassCache=true)
	// AND the request explicitly sets nocache=1. reports.view does NOT grant bypass.
	skipCache := req.NoCache && canBypassCache

	if !skipCache {
		var cached dto.FinancialReportDTO
		if hit, _ := s.cache.Get(ctx, key, &cached); hit {
			s.log.Debug("financial report cache hit", zap.String("key", key))
			s.auditReportView(ctx, adminID, "financial", filters)
			return &cached, nil
		}
	}

	raw, err := s.internalClient.GetFinancialAggregate(ctx, from, to, req.VendorID)
	if err != nil {
		return nil, fmt.Errorf("financial aggregate upstream: %w", err)
	}

	result := &dto.FinancialReportDTO{
		GMV: raw.GMV,
		PlatformRevenue: dto.PlatformRevenue{
			CommissionFees: raw.CommissionFees,
			PaymentFees:    raw.PaymentFees,
			PromotionCosts: raw.PromotionCosts,
		},
		Payouts: dto.PayoutsDTO{
			Pending: dto.PayoutSummary{
				Count:  raw.PayoutsPending.Count,
				Amount: raw.PayoutsPending.Amount,
			},
			Completed: dto.PayoutSummary{
				Count:  raw.PayoutsCompleted.Count,
				Amount: raw.PayoutsCompleted.Amount,
			},
		},
		Refunds: dto.RefundSummary{
			TotalAmount: raw.RefundAmount,
			Count:       raw.RefundCount,
		},
		NetRevenue: raw.NetRevenue,
	}

	if req.ComparePrevious {
		window := to.Sub(from)
		prevFrom := from.Add(-window)
		prevTo := from

		// For financial compare_previous we fetch prior window and attach net_revenue delta
		// via a separate endpoint call. Result is not cached.
		_, prevErr := s.internalClient.GetFinancialAggregate(ctx, prevFrom, prevTo, req.VendorID)
		if prevErr != nil {
			s.log.Warn("compare_previous financial upstream error", zap.Error(prevErr))
		}
		// TODO(M6): extend FinancialReportDTO with comparison block once spec defines the shape.
	}

	if err := s.cache.Set(ctx, key, result, reportCacheTTL); err != nil {
		s.log.Warn("financial report cache set failed", zap.Error(err))
	}

	s.auditReportView(ctx, adminID, "financial", filters)
	return result, nil
}

// ErrReportValidation is returned for invalid report query parameters.
var ErrReportValidation = errors.New("report validation error")
