package dto

// -----------------------------------------------------------------------
// Report request DTO — shared by all three report endpoints.
// -----------------------------------------------------------------------

// ReportQueryRequest holds the validated query parameters for report endpoints.
// from and to are required; granularity defaults to "day".
type ReportQueryRequest struct {
	From            string `form:"from"             binding:"required"`
	To              string `form:"to"               binding:"required"`
	Granularity     string `form:"granularity"`      // day | week | month; defaults to "day"
	VendorID        string `form:"vendor_id"`
	CategoryID      string `form:"category_id"`      // resolved to ProductIDs in service layer
	ProductIDs      string `form:"product_ids"`      // comma-separated UUIDs; optional
	ComparePrevious bool   `form:"compare_previous"` // attach delta against prior equivalent window
	NoCache         bool   `form:"nocache"`          // bypass cache; only honoured for reports.financial admins
}

// -----------------------------------------------------------------------
// Sales report response shape
// -----------------------------------------------------------------------

type SalesReportSummary struct {
	TotalRevenue      float64 `json:"total_revenue"`
	TotalOrders       int64   `json:"total_orders"`
	AverageOrderValue float64 `json:"average_order_value"`
	UniqueCustomers   int64   `json:"unique_customers"`
}

type SalesComparison struct {
	PreviousRevenue   float64 `json:"previous_revenue"`
	RevenueDeltaPct   float64 `json:"revenue_delta_pct"`
	PreviousOrders    int64   `json:"previous_orders"`
	OrdersDeltaPct    float64 `json:"orders_delta_pct"`
}

type CategoryRevenue struct {
	CategoryID string  `json:"category_id"`
	Name       string  `json:"name"`
	Revenue    float64 `json:"revenue"`
	Orders     int64   `json:"orders"`
}

type VendorTierRevenue struct {
	Tier    string  `json:"tier"`
	Revenue float64 `json:"revenue"`
	Orders  int64   `json:"orders"`
}

type TopProduct struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	UnitsSold int64   `json:"units_sold"`
	Revenue   float64 `json:"revenue"`
}

type TopVendor struct {
	VendorID string  `json:"vendor_id"`
	Name     string  `json:"name"`
	Revenue  float64 `json:"revenue"`
	Orders   int64   `json:"orders"`
}

type SalesTimePoint struct {
	Date    string  `json:"date"`
	Revenue float64 `json:"revenue"`
	Orders  int64   `json:"orders"`
}

type SalesReportDTO struct {
	Summary       SalesReportSummary  `json:"summary"`
	Comparison    *SalesComparison    `json:"comparison,omitempty"` // set when compare_previous=true
	ByCategory    []CategoryRevenue   `json:"by_category"`
	ByVendorTier  []VendorTierRevenue `json:"by_vendor_tier"`
	TopProducts   []TopProduct        `json:"top_products"`
	TopVendors    []TopVendor         `json:"top_vendors"`
	TimeSeries    []SalesTimePoint    `json:"time_series"`
}

// -----------------------------------------------------------------------
// Orders report response shape
// -----------------------------------------------------------------------

type OrderStatusBucket struct {
	Status     string  `json:"status"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

type OrderTimePoint struct {
	Date      string `json:"date"`
	Created   int64  `json:"created"`
	Completed int64  `json:"completed"`
	Cancelled int64  `json:"cancelled"`
}

type OrdersReportDTO struct {
	ByStatus            []OrderStatusBucket `json:"by_status"`
	FulfillmentAvgHours float64             `json:"fulfillment_avg_hours"`
	CancellationRate    float64             `json:"cancellation_rate"`
	ReturnRate          float64             `json:"return_rate"`
	TimeSeries          []OrderTimePoint    `json:"time_series"`
}

// -----------------------------------------------------------------------
// Financial report response shape
// -----------------------------------------------------------------------

type PlatformRevenue struct {
	CommissionFees float64 `json:"commission_fees"`
	PaymentFees    float64 `json:"payment_fees"`
	PromotionCosts float64 `json:"promotion_costs"`
}

type PayoutSummary struct {
	Count  int64   `json:"count"`
	Amount float64 `json:"amount"`
}

type RefundSummary struct {
	TotalAmount float64 `json:"total_amount"`
	Count       int64   `json:"count"`
}

type PayoutsDTO struct {
	Pending   PayoutSummary `json:"pending"`
	Completed PayoutSummary `json:"completed"`
}

type FinancialReportDTO struct {
	GMV            float64         `json:"gmv"`
	PlatformRevenue PlatformRevenue `json:"platform_revenue"`
	Payouts        PayoutsDTO      `json:"payouts"`
	Refunds        RefundSummary   `json:"refunds"`
	NetRevenue     float64         `json:"net_revenue"`
}
