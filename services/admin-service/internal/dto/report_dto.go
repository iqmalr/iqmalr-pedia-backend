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

// -----------------------------------------------------------------------
// Vendor report (task 08)
// -----------------------------------------------------------------------

// VendorReportFilter holds the query parameters for the vendor report endpoint.
type VendorReportFilter struct {
	From  string `form:"from"  binding:"required"`
	To    string `form:"to"    binding:"required"`
	Page  int    `form:"page"`
	Limit int    `form:"limit"`
	Sort  string `form:"sort"`
	Order string `form:"order"`
}

// VendorReportRowDTO holds per-vendor aggregate metrics.
type VendorReportRowDTO struct {
	VendorID               string  `json:"vendor_id"`
	Name                   string  `json:"name"`
	TotalSales             float64 `json:"total_sales"`
	OrderCount             int64   `json:"order_count"`
	CancellationRate       float64 `json:"cancellation_rate"`
	ReturnRate             float64 `json:"return_rate"`
	AvgRating              float64 `json:"avg_rating"`
	AvgResponseTimeHours   float64 `json:"avg_response_time_hours"` // always 0.0; no backing column
	AvgFulfillmentTimeHours float64 `json:"avg_fulfillment_time_hours"`
	CommissionEarned       float64 `json:"commission_earned"`
	TotalPayouts           float64 `json:"total_payouts"`
	CurrentBalance         float64 `json:"current_balance"` // TODO: commission_earned - total_payouts stub
}

// VendorReportResponse wraps vendor report rows with pagination.
type VendorReportResponse struct {
	Data       []VendorReportRowDTO `json:"data"`
	Pagination struct {
		Page       int   `json:"page"`
		Limit      int   `json:"limit"`
		Total      int64 `json:"total"`
		TotalPages int   `json:"total_pages"`
	} `json:"pagination"`
}

// -----------------------------------------------------------------------
// Customer report (task 08)
// -----------------------------------------------------------------------

// CustomerReportFilter holds query parameters for the customer report endpoint.
type CustomerReportFilter struct {
	From string `form:"from" binding:"required"`
	To   string `form:"to"   binding:"required"`
}

// CustomerSegmentDTO holds a named customer segment with count and revenue share.
type CustomerSegmentDTO struct {
	Name         string  `json:"name"`          // new | returning | vip
	Count        int64   `json:"count"`
	RevenueShare float64 `json:"revenue_share"` // fraction 0.0–1.0
}

// CustomerActiveUsersDTO holds DAU/WAU/MAU counts.
type CustomerActiveUsersDTO struct {
	// DAU: users with last_login_at within the last 7 days at query time.
	// NOTE: window is 7 days (not 1 day) — most platforms do not log every daily login;
	// 7d gives a more meaningful "daily active" proxy. wau uses the same 7-day window.
	DAU int64 `json:"dau"`
	WAU int64 `json:"wau"`
	MAU int64 `json:"mau"`
}

// CohortRetentionMatrix is the retention matrix: signup_month → [pct for offset 0,1,2,...]
// Keys are YYYY-MM signup months; values are slices where index = month_offset.
type CohortRetentionMatrix map[string][]float64

// CustomerReportDTO is the full customer report payload.
type CustomerReportDTO struct {
	NewRegistrationsSeries []CustomerRegPoint      `json:"new_registrations_series"`
	ActiveUsers            CustomerActiveUsersDTO  `json:"active_users"`
	Segments               []CustomerSegmentDTO    `json:"segments"`
	RepeatPurchaseRate     float64                 `json:"repeat_purchase_rate"`
	CLVAvg                 float64                 `json:"clv_avg"`
	CohortRetention        CohortRetentionMatrix   `json:"cohort_retention"`
	AcquisitionChannels    []CustomerChannelDTO    `json:"acquisition_channels"`
}

// CustomerRegPoint mirrors one registration_series entry.
type CustomerRegPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// CustomerChannelDTO mirrors one acquisition_channels entry.
type CustomerChannelDTO struct {
	Channel string `json:"channel"`
	Count   int64  `json:"count"`
}

// -----------------------------------------------------------------------
// Promotion report (task 08)
// -----------------------------------------------------------------------

// PromotionReportFilter holds query parameters for the promotion report endpoint.
type PromotionReportFilter struct {
	From string `form:"from" binding:"required"`
	To   string `form:"to"   binding:"required"`
}

// PromotionCouponRowDTO holds per-coupon metrics including computed ROI.
type PromotionCouponRowDTO struct {
	CouponID          string  `json:"coupon_id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Redemptions       int64   `json:"redemptions"`
	DiscountTotal     float64 `json:"discount_total"`
	AttributedRevenue float64 `json:"attributed_revenue"`
	// roi_pct = (attributed_revenue - discount_total) / discount_total * 100
	// Returns 0.0 when discount_total == 0 to guard against divide-by-zero.
	ROIPct float64 `json:"roi_pct"`
}

// PromotionReportDTO is the full promotion report payload.
type PromotionReportDTO struct {
	Coupons []PromotionCouponRowDTO `json:"coupons"`
}
