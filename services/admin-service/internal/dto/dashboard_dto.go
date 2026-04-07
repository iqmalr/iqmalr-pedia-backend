package dto

// -----------------------------------------------------------------------
// Dashboard DTO — returned by GET /api/v1/admin/dashboard
// -----------------------------------------------------------------------

// DashboardToday holds key metrics for the current UTC day.
type DashboardToday struct {
	Revenue    string `json:"revenue"`
	Orders     int64  `json:"orders"`
	NewUsers   int64  `json:"new_users"`
	NewVendors int64  `json:"new_vendors"`
}

// TrendPoint is a single data point in a time-series trend array.
type TrendPoint struct {
	Date    string `json:"date"`
	Revenue string `json:"revenue,omitempty"`
	Orders  int64  `json:"orders,omitempty"`
	Users   int64  `json:"users,omitempty"`
}

// DashboardTrends holds 7-day and 30-day trend series.
type DashboardTrends struct {
	Revenue7d  []TrendPoint `json:"revenue_7d"`
	Revenue30d []TrendPoint `json:"revenue_30d"`
	Orders7d   []TrendPoint `json:"orders_7d"`
	Users30d   []TrendPoint `json:"users_30d"`
}

// DashboardAlertsCount holds counts of items requiring admin attention.
type DashboardAlertsCount struct {
	PendingVendorVerifications int64 `json:"pending_vendor_verifications"`
	UnresolvedDisputes         int64 `json:"unresolved_disputes"` // TODO: implement when disputes service is ready
	LowStockProducts           int64 `json:"low_stock_products"`
}

// DashboardDTO is the full dashboard payload.
type DashboardDTO struct {
	Today       DashboardToday       `json:"today"`
	Trends      DashboardTrends      `json:"trends"`
	AlertsCount DashboardAlertsCount `json:"alerts_count"`
}

// -----------------------------------------------------------------------
// Metrics DTO — returned by GET /api/v1/admin/metrics (uncached)
// -----------------------------------------------------------------------

// MetricsDTO mirrors DashboardToday but is fetched on every request.
type MetricsDTO struct {
	Revenue    string `json:"revenue"`
	Orders     int64  `json:"orders"`
	NewUsers   int64  `json:"new_users"`
	NewVendors int64  `json:"new_vendors"`
}

// -----------------------------------------------------------------------
// Alerts DTO — returned by GET /api/v1/admin/alerts (uncached)
// -----------------------------------------------------------------------

// AlertsDTO holds counts only; extended alert payloads are out of scope.
type AlertsDTO struct {
	PendingVendorVerifications int64 `json:"pending_vendor_verifications"`
	UnresolvedDisputes         int64 `json:"unresolved_disputes"` // TODO: implement when disputes service is ready
	LowStockProducts           int64 `json:"low_stock_products"`
}
