package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// -----------------------------------------------------------------------
// Report aggregate result types — consumed by InternalReportHandler.
// -----------------------------------------------------------------------

// revenueStatuses are the order statuses that count toward GMV and revenue.
// Defined once here; used by all sales/financial aggregate queries.
var revenueStatuses = []string{"paid", "delivered", "completed"}

// SalesAggregateRow holds one time-bucket row for the sales aggregate endpoint.
type SalesAggregateRow struct {
	Bucket           string  `json:"bucket"`            // truncated date string (day/week/month)
	Revenue          float64 `json:"revenue"`
	Orders           int64   `json:"orders"`
	UniqueCustomers  int64   `json:"unique_customers"`
}

// TopProductRow holds one row from the top-products aggregate.
type TopProductRow struct {
	ProductID string  `json:"product_id"`
	UnitsSold int64   `json:"units_sold"`
	Revenue   float64 `json:"revenue"`
}

// TopVendorRow holds one row from the top-vendors aggregate.
type TopVendorRow struct {
	VendorID string  `json:"vendor_id"`
	Revenue  float64 `json:"revenue"`
	Orders   int64   `json:"orders"`
}

// SalesSummary holds overall summary figures for the sales aggregate.
type SalesSummary struct {
	TotalRevenue       float64 `json:"total_revenue"`
	TotalOrders        int64   `json:"total_orders"`
	AverageOrderValue  float64 `json:"average_order_value"`
	UniqueCustomers    int64   `json:"unique_customers"`
}

// SalesAggregateResult is the full payload returned by GetSalesAggregate.
type SalesAggregateResult struct {
	Summary    SalesSummary        `json:"summary"`
	TimeSeries []SalesAggregateRow `json:"time_series"`
	TopProducts []TopProductRow    `json:"top_products"`
	TopVendors  []TopVendorRow     `json:"top_vendors"`
}

// OrderStatusRow holds a count+percentage for one order status.
type OrderStatusRow struct {
	Status     string  `json:"status"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

// OrderTimeSeriesRow holds one time-bucket row for the orders aggregate.
type OrderTimeSeriesRow struct {
	Bucket    string `json:"bucket"`
	Created   int64  `json:"created"`
	Completed int64  `json:"completed"`
	Cancelled int64  `json:"cancelled"`
}

// OrdersAggregateResult is the full payload returned by GetOrdersAggregate.
type OrdersAggregateResult struct {
	ByStatus         []OrderStatusRow     `json:"by_status"`
	FulfillmentAvgHours float64           `json:"fulfillment_avg_hours"`
	CancellationRate float64              `json:"cancellation_rate"`
	ReturnRate       float64              `json:"return_rate"`
	TimeSeries       []OrderTimeSeriesRow `json:"time_series"`
}

// PayoutBucket holds count and sum for a withdrawal status bucket.
type PayoutBucket struct {
	Count  int64   `json:"count"`
	Amount float64 `json:"amount"`
}

// FinancialAggregateResult is the full payload returned by GetFinancialAggregate.
// Formula for net_revenue (documented here and enforced in the query):
//   net_revenue = commission_fees + payment_fees - promotion_costs - refunds.total_amount
type FinancialAggregateResult struct {
	GMV             float64 `json:"gmv"`
	CommissionFees  float64 `json:"commission_fees"`
	PaymentFees     float64 `json:"payment_fees"`
	PromotionCosts  float64 `json:"promotion_costs"`
	NetRevenue      float64 `json:"net_revenue"`
	PayoutsPending  PayoutBucket `json:"payouts_pending"`
	PayoutsCompleted PayoutBucket `json:"payouts_completed"`
	RefundAmount    float64 `json:"refund_amount"`
	RefundCount     int64   `json:"refund_count"`
}

// ReportFilter holds the optional filter parameters shared by all report queries.
type ReportFilter struct {
	VendorID   string    // optional vendor UUID string
	ProductIDs []string  // optional product UUID strings (used for sales; no category filter at DB layer)
	From       time.Time
	To         time.Time
	Granularity string  // "day" | "week" | "month"
}

// -----------------------------------------------------------------------
// Coupon usage aggregate result types (task 08).
// -----------------------------------------------------------------------

// CouponUsageRow holds the aggregate metrics for one coupon (task 08).
// roi_pct is NOT computed here — admin-service computes it as
// (attributed_revenue - discount_total) / discount_total * 100.
type CouponUsageRow struct {
	CouponID          string  `json:"coupon_id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Redemptions       int64   `json:"redemptions"`
	DiscountTotal     float64 `json:"discount_total"`
	AttributedRevenue float64 `json:"attributed_revenue"`
}

// CouponUsageAggregateResult is the payload for GET /internal/coupons/usage-aggregate.
type CouponUsageAggregateResult struct {
	Coupons []CouponUsageRow `json:"coupons"`
}

// -----------------------------------------------------------------------
// Retention cohort result types (task 08).
// -----------------------------------------------------------------------

// UserOrderMonths holds the distinct order months for one user within the window.
// order_months contains YYYY-MM strings for each month the user placed at least one order.
type UserOrderMonths struct {
	UserID      string   `json:"user_id"`
	OrderMonths []string `json:"order_months"`
}

// RetentionCohortResult is the payload for GET /internal/orders/retention-cohort.
type RetentionCohortResult struct {
	Users []UserOrderMonths `json:"users"`
}

// ReportRepository provides batch SQL aggregate queries for admin reporting.
type ReportRepository interface {
	GetSalesAggregate(ctx context.Context, f ReportFilter) (*SalesAggregateResult, error)
	GetOrdersAggregate(ctx context.Context, f ReportFilter) (*OrdersAggregateResult, error)
	GetFinancialAggregate(ctx context.Context, f ReportFilter) (*FinancialAggregateResult, error)

	// Task 08 endpoints:
	// GetCouponUsageAggregate returns per-coupon redemption metrics for the window.
	GetCouponUsageAggregate(ctx context.Context, from, to time.Time) (*CouponUsageAggregateResult, error)
	// GetRetentionCohort returns per-user distinct order months within the 6-month window.
	GetRetentionCohort(ctx context.Context, from, to time.Time) (*RetentionCohortResult, error)
}

type reportGormRepo struct {
	db *gorm.DB
}

// NewReportRepository constructs a ReportRepository backed by GORM raw SQL.
func NewReportRepository(db *gorm.DB) ReportRepository {
	return &reportGormRepo{db: db}
}

// dateTruncExpr returns the SQL DATE_TRUNC expression for the given granularity.
func dateTruncExpr(granularity string) string {
	switch granularity {
	case "week":
		return "week"
	case "month":
		return "month"
	default:
		return "day"
	}
}

// -----------------------------------------------------------------------
// GetSalesAggregate
// Single GROUP BY query for the time-series; separate queries for top-10.
// Uses idx_orders_status_created_at and idx_orders_vendor_id_created_at.
// -----------------------------------------------------------------------

func (r *reportGormRepo) GetSalesAggregate(ctx context.Context, f ReportFilter) (*SalesAggregateResult, error) {
	bucket := dateTruncExpr(f.Granularity)

	// ── Summary ──────────────────────────────────────────────────────────
	type summaryRow struct {
		TotalRevenue    float64
		TotalOrders     int64
		UniqueCustomers int64
	}
	var sumRow summaryRow

	sumQ := r.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(SUM(o.total_amount), 0)         AS total_revenue,
			COUNT(*)                                  AS total_orders,
			COUNT(DISTINCT o.user_id)                 AS unique_customers
		FROM orders o
		WHERE o.deleted_at IS NULL
		  AND o.status IN ?
		  AND o.created_at >= ?
		  AND o.created_at < ?
		`+r.vendorFilter(f)+r.productIDOrderFilter(f),
		append([]interface{}{revenueStatuses, f.From, f.To}, r.vendorFilterArgs(f)...)...,
	)
	if err := sumQ.Scan(&sumRow).Error; err != nil {
		return nil, err
	}
	aov := 0.0
	if sumRow.TotalOrders > 0 {
		aov = sumRow.TotalRevenue / float64(sumRow.TotalOrders)
	}

	// ── Time-series ───────────────────────────────────────────────────────
	type tsRow struct {
		Bucket          string
		Revenue         float64
		Orders          int64
		UniqueCustomers int64
	}
	var tsRows []tsRow

	tsQ := r.db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(DATE_TRUNC('`+bucket+`', o.created_at), 'YYYY-MM-DD') AS bucket,
			COALESCE(SUM(o.total_amount), 0)                               AS revenue,
			COUNT(*)                                                        AS orders,
			COUNT(DISTINCT o.user_id)                                       AS unique_customers
		FROM orders o
		WHERE o.deleted_at IS NULL
		  AND o.status IN ?
		  AND o.created_at >= ?
		  AND o.created_at < ?
		`+r.vendorFilter(f)+r.productIDOrderFilter(f)+`
		GROUP BY DATE_TRUNC('`+bucket+`', o.created_at)
		ORDER BY DATE_TRUNC('`+bucket+`', o.created_at)`,
		append([]interface{}{revenueStatuses, f.From, f.To}, r.vendorFilterArgs(f)...)...,
	)
	if err := tsQ.Scan(&tsRows).Error; err != nil {
		return nil, err
	}

	// ── Top products (limit 10) ────────────────────────────────────────────
	type topProd struct {
		ProductID string
		UnitsSold int64
		Revenue   float64
	}
	var topProds []topProd

	tpQ := r.db.WithContext(ctx).Raw(`
		SELECT
			oi.product_id::text                   AS product_id,
			SUM(oi.quantity)                       AS units_sold,
			COALESCE(SUM(oi.subtotal), 0)          AS revenue
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE o.deleted_at IS NULL
		  AND o.status IN ?
		  AND o.created_at >= ?
		  AND o.created_at < ?
		`+r.vendorFilterOI(f)+r.productIDFilter(f)+`
		GROUP BY oi.product_id
		ORDER BY revenue DESC
		LIMIT 10`,
		append([]interface{}{revenueStatuses, f.From, f.To}, r.vendorFilterOIArgs(f)...)...,
	)
	if err := tpQ.Scan(&topProds).Error; err != nil {
		return nil, err
	}

	// ── Top vendors (limit 10) ─────────────────────────────────────────────
	type topVend struct {
		VendorID string
		Revenue  float64
		Orders   int64
	}
	var topVends []topVend

	tvQ := r.db.WithContext(ctx).Raw(`
		SELECT
			oi.vendor_id::text                    AS vendor_id,
			COALESCE(SUM(oi.subtotal), 0)          AS revenue,
			COUNT(DISTINCT o.id)                   AS orders
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE o.deleted_at IS NULL
		  AND o.status IN ?
		  AND o.created_at >= ?
		  AND o.created_at < ?
		`+r.vendorFilterOI(f)+`
		GROUP BY oi.vendor_id
		ORDER BY revenue DESC
		LIMIT 10`,
		append([]interface{}{revenueStatuses, f.From, f.To}, r.vendorFilterOIArgs(f)...)...,
	)
	if err := tvQ.Scan(&topVends).Error; err != nil {
		return nil, err
	}

	// ── Assemble result ───────────────────────────────────────────────────
	result := &SalesAggregateResult{
		Summary: SalesSummary{
			TotalRevenue:      sumRow.TotalRevenue,
			TotalOrders:       sumRow.TotalOrders,
			AverageOrderValue: aov,
			UniqueCustomers:   sumRow.UniqueCustomers,
		},
		TimeSeries:  make([]SalesAggregateRow, len(tsRows)),
		TopProducts: make([]TopProductRow, len(topProds)),
		TopVendors:  make([]TopVendorRow, len(topVends)),
	}
	for i, r := range tsRows {
		result.TimeSeries[i] = SalesAggregateRow{
			Bucket:          r.Bucket,
			Revenue:         r.Revenue,
			Orders:          r.Orders,
			UniqueCustomers: r.UniqueCustomers,
		}
	}
	for i, p := range topProds {
		result.TopProducts[i] = TopProductRow{
			ProductID: p.ProductID,
			UnitsSold: p.UnitsSold,
			Revenue:   p.Revenue,
		}
	}
	for i, v := range topVends {
		result.TopVendors[i] = TopVendorRow{
			VendorID: v.VendorID,
			Revenue:  v.Revenue,
			Orders:   v.Orders,
		}
	}
	return result, nil
}

// -----------------------------------------------------------------------
// GetOrdersAggregate
// -----------------------------------------------------------------------

func (r *reportGormRepo) GetOrdersAggregate(ctx context.Context, f ReportFilter) (*OrdersAggregateResult, error) {
	bucket := dateTruncExpr(f.Granularity)

	// ── By-status breakdown ───────────────────────────────────────────────
	type statusRow struct {
		Status string
		Count  int64
	}
	var statusRows []statusRow

	stQ := r.db.WithContext(ctx).Raw(`
		SELECT o.status, COUNT(*) AS count
		FROM orders o
		WHERE o.deleted_at IS NULL
		  AND o.created_at >= ?
		  AND o.created_at < ?
		`+r.vendorFilter(f)+`
		GROUP BY o.status`,
		append([]interface{}{f.From, f.To}, r.vendorFilterArgs(f)...)...,
	)
	if err := stQ.Scan(&statusRows).Error; err != nil {
		return nil, err
	}

	var total int64
	for _, s := range statusRows {
		total += s.Count
	}
	byStatus := make([]OrderStatusRow, len(statusRows))
	for i, s := range statusRows {
		pct := 0.0
		if total > 0 {
			pct = float64(s.Count) / float64(total) * 100.0
		}
		byStatus[i] = OrderStatusRow{
			Status:     s.Status,
			Count:      s.Count,
			Percentage: pct,
		}
	}

	// ── Fulfillment avg hours ─────────────────────────────────────────────
	type avgRow struct{ AvgHours float64 }
	var avgR avgRow
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(
			AVG(EXTRACT(EPOCH FROM (o.delivered_at - o.created_at)) / 3600.0),
		0) AS avg_hours
		FROM orders o
		WHERE o.deleted_at IS NULL
		  AND o.delivered_at IS NOT NULL
		  AND o.created_at >= ? AND o.created_at < ?
		`+r.vendorFilter(f),
		append([]interface{}{f.From, f.To}, r.vendorFilterArgs(f)...)...,
	).Scan(&avgR)

	// ── Cancellation rate ─────────────────────────────────────────────────
	type rateRow struct {
		TotalOrders    int64
		CancelledOrders int64
		ReturnedOrders  int64
	}
	var rateR rateRow
	r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*)                                                           AS total_orders,
			COUNT(*) FILTER (WHERE o.status = 'cancelled')                    AS cancelled_orders,
			COUNT(*) FILTER (WHERE o.status IN ('refunded','returned'))        AS returned_orders
		FROM orders o
		WHERE o.deleted_at IS NULL
		  AND o.created_at >= ? AND o.created_at < ?
		`+r.vendorFilter(f),
		append([]interface{}{f.From, f.To}, r.vendorFilterArgs(f)...)...,
	).Scan(&rateR)

	cancelRate := 0.0
	returnRate := 0.0
	if rateR.TotalOrders > 0 {
		cancelRate = float64(rateR.CancelledOrders) / float64(rateR.TotalOrders) * 100.0
		returnRate = float64(rateR.ReturnedOrders) / float64(rateR.TotalOrders) * 100.0
	}

	// ── Time-series ───────────────────────────────────────────────────────
	type otsRow struct {
		Bucket    string
		Created   int64
		Completed int64
		Cancelled int64
	}
	var otsRows []otsRow

	r.db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(DATE_TRUNC('`+bucket+`', o.created_at), 'YYYY-MM-DD')     AS bucket,
			COUNT(*)                                                            AS created,
			COUNT(*) FILTER (WHERE o.status = 'completed')                     AS completed,
			COUNT(*) FILTER (WHERE o.status = 'cancelled')                     AS cancelled
		FROM orders o
		WHERE o.deleted_at IS NULL
		  AND o.created_at >= ? AND o.created_at < ?
		`+r.vendorFilter(f)+`
		GROUP BY DATE_TRUNC('`+bucket+`', o.created_at)
		ORDER BY DATE_TRUNC('`+bucket+`', o.created_at)`,
		append([]interface{}{f.From, f.To}, r.vendorFilterArgs(f)...)...,
	).Scan(&otsRows)

	timeSeries := make([]OrderTimeSeriesRow, len(otsRows))
	for i, row := range otsRows {
		timeSeries[i] = OrderTimeSeriesRow{
			Bucket:    row.Bucket,
			Created:   row.Created,
			Completed: row.Completed,
			Cancelled: row.Cancelled,
		}
	}

	return &OrdersAggregateResult{
		ByStatus:            byStatus,
		FulfillmentAvgHours: avgR.AvgHours,
		CancellationRate:    cancelRate,
		ReturnRate:          returnRate,
		TimeSeries:          timeSeries,
	}, nil
}

// -----------------------------------------------------------------------
// GetFinancialAggregate
// net_revenue = commission_fees + payment_fees - promotion_costs - refunds.total_amount
// -----------------------------------------------------------------------

func (r *reportGormRepo) GetFinancialAggregate(ctx context.Context, f ReportFilter) (*FinancialAggregateResult, error) {
	// ── GMV, commission, promotion costs ─────────────────────────────────
	type gmvRow struct {
		GMV            float64
		CommissionFees float64
		PromotionCosts float64
	}
	var gmvR gmvRow
	r.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(SUM(o.total_amount), 0)                               AS gmv,
			COALESCE(SUM(oi.subtotal - COALESCE(oi.vendor_amount, 0)), 0) AS commission_fees,
			COALESCE(SUM(o.discount_amount), 0)                           AS promotion_costs
		FROM orders o
		JOIN order_items oi ON oi.order_id = o.id
		WHERE o.deleted_at IS NULL
		  AND o.status IN ?
		  AND o.created_at >= ? AND o.created_at < ?
		`+r.vendorFilter(f),
		append([]interface{}{revenueStatuses, f.From, f.To}, r.vendorFilterArgs(f)...)...,
	).Scan(&gmvR)

	// ── Payment fees ──────────────────────────────────────────────────────
	type feeRow struct{ PaymentFees float64 }
	var feeR feeRow
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(p.fee), 0) AS payment_fees
		FROM payments p
		JOIN orders o ON o.id = p.order_id
		WHERE p.status = 'succeeded'
		  AND o.deleted_at IS NULL
		  AND o.created_at >= ? AND o.created_at < ?
		`+r.vendorFilterPayments(f),
		append([]interface{}{f.From, f.To}, r.vendorFilterPaymentsArgs(f)...)...,
	).Scan(&feeR)

	// ── Refunds ───────────────────────────────────────────────────────────
	type refundRow struct {
		Amount float64
		Count  int64
	}
	var refR refundRow
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(p.amount), 0) AS amount, COUNT(*) AS count
		FROM payments p
		JOIN orders o ON o.id = p.order_id
		WHERE p.type = 'refund'
		  AND o.deleted_at IS NULL
		  AND o.created_at >= ? AND o.created_at < ?
		`+r.vendorFilterPayments(f),
		append([]interface{}{f.From, f.To}, r.vendorFilterPaymentsArgs(f)...)...,
	).Scan(&refR)

	// ── Payouts (withdrawals) ─────────────────────────────────────────────
	type payoutRow struct {
		Status string
		Count  int64
		Amount float64
	}
	var payoutRows []payoutRow
	r.db.WithContext(ctx).Raw(`
		SELECT status, COUNT(*) AS count, COALESCE(SUM(net_amount), 0) AS amount
		FROM withdrawals
		WHERE status IN ('pending','completed')
		  AND created_at >= ? AND created_at < ?
		`+r.vendorFilterWithdrawals(f)+`
		GROUP BY status`,
		append([]interface{}{f.From, f.To}, r.vendorFilterWithdrawalsArgs(f)...)...,
	).Scan(&payoutRows)

	var pending, completed PayoutBucket
	for _, p := range payoutRows {
		switch p.Status {
		case "pending":
			pending = PayoutBucket{Count: p.Count, Amount: p.Amount}
		case "completed":
			completed = PayoutBucket{Count: p.Count, Amount: p.Amount}
		}
	}

	// net_revenue = commission_fees + payment_fees - promotion_costs - refunds.total_amount
	netRevenue := gmvR.CommissionFees + feeR.PaymentFees - gmvR.PromotionCosts - refR.Amount

	return &FinancialAggregateResult{
		GMV:              gmvR.GMV,
		CommissionFees:   gmvR.CommissionFees,
		PaymentFees:      feeR.PaymentFees,
		PromotionCosts:   gmvR.PromotionCosts,
		NetRevenue:       netRevenue,
		PayoutsPending:   pending,
		PayoutsCompleted: completed,
		RefundAmount:     refR.Amount,
		RefundCount:      refR.Count,
	}, nil
}

// -----------------------------------------------------------------------
// Filter fragment helpers — return raw SQL snippets and argument slices.
// These are appended to WHERE clauses that already have at least one condition.
// -----------------------------------------------------------------------

func (r *reportGormRepo) vendorFilter(f ReportFilter) string {
	if f.VendorID == "" {
		return ""
	}
	return " AND o.vendor_id = ?"
}

func (r *reportGormRepo) vendorFilterArgs(f ReportFilter) []interface{} {
	if f.VendorID == "" {
		return nil
	}
	return []interface{}{f.VendorID}
}

func (r *reportGormRepo) vendorFilterOI(f ReportFilter) string {
	if f.VendorID == "" {
		return ""
	}
	return " AND oi.vendor_id = ?"
}

func (r *reportGormRepo) vendorFilterOIArgs(f ReportFilter) []interface{} {
	if f.VendorID == "" {
		return nil
	}
	return []interface{}{f.VendorID}
}

func (r *reportGormRepo) productIDFilter(f ReportFilter) string {
	if len(f.ProductIDs) == 0 {
		return ""
	}
	return " AND oi.product_id::text = ANY(?)"
}

// productIDOrderFilter adds a product_id sub-select on the orders query side.
// Because orders don't carry product_id directly, we sub-select from order_items.
func (r *reportGormRepo) productIDOrderFilter(f ReportFilter) string {
	if len(f.ProductIDs) == 0 {
		return ""
	}
	return " AND o.id IN (SELECT order_id FROM order_items WHERE product_id::text = ANY(?))"
}

func (r *reportGormRepo) vendorFilterPayments(f ReportFilter) string {
	if f.VendorID == "" {
		return ""
	}
	// orders table aliased as o above; vendor_id is on order_items
	return " AND o.id IN (SELECT order_id FROM order_items WHERE vendor_id = ?)"
}

func (r *reportGormRepo) vendorFilterPaymentsArgs(f ReportFilter) []interface{} {
	if f.VendorID == "" {
		return nil
	}
	return []interface{}{f.VendorID}
}

func (r *reportGormRepo) vendorFilterWithdrawals(f ReportFilter) string {
	if f.VendorID == "" {
		return ""
	}
	return " AND vendor_id = ?"
}

func (r *reportGormRepo) vendorFilterWithdrawalsArgs(f ReportFilter) []interface{} {
	if f.VendorID == "" {
		return nil
	}
	return []interface{}{f.VendorID}
}

// -----------------------------------------------------------------------
// GetCouponUsageAggregate (task 08)
// SQL spec (from task definition):
//   SELECT c.id, c.code, c.name,
//          COUNT(*) redemptions,
//          SUM(cu.discount_amount) discount_total,
//          SUM(o.total_amount)     attributed_revenue
//   FROM coupon_usages cu
//   JOIN coupons c ON c.id = cu.coupon_id
//   JOIN orders  o ON o.id = cu.order_id
//   WHERE cu.created_at BETWEEN ? AND ?
//   GROUP BY c.id, c.code, c.name
// -----------------------------------------------------------------------

func (r *reportGormRepo) GetCouponUsageAggregate(ctx context.Context, from, to time.Time) (*CouponUsageAggregateResult, error) {
	type rawRow struct {
		CouponID          string
		Code              string
		Name              string
		Redemptions       int64
		DiscountTotal     float64
		AttributedRevenue float64
	}
	var rows []rawRow

	err := r.db.WithContext(ctx).Raw(`
		SELECT
			c.id::text                              AS coupon_id,
			c.code                                  AS code,
			c.name                                  AS name,
			COUNT(*)                                AS redemptions,
			COALESCE(SUM(cu.discount_amount), 0)   AS discount_total,
			COALESCE(SUM(o.total_amount), 0)        AS attributed_revenue
		FROM coupon_usages cu
		JOIN coupons c ON c.id = cu.coupon_id
		JOIN orders  o ON o.id = cu.order_id
		WHERE cu.created_at >= ? AND cu.created_at < ?
		  AND o.deleted_at IS NULL
		GROUP BY c.id, c.code, c.name
		ORDER BY redemptions DESC
	`, from, to).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]CouponUsageRow, 0, len(rows))
	for _, rw := range rows {
		result = append(result, CouponUsageRow{
			CouponID:          rw.CouponID,
			Code:              rw.Code,
			Name:              rw.Name,
			Redemptions:       rw.Redemptions,
			DiscountTotal:     rw.DiscountTotal,
			AttributedRevenue: rw.AttributedRevenue,
		})
	}
	return &CouponUsageAggregateResult{Coupons: result}, nil
}

// -----------------------------------------------------------------------
// GetRetentionCohort (task 08)
// Returns per-user distinct order months within the 6-month window.
// Admin-service joins this with signup_months from user-service to
// compute the cohort × month-offset retention matrix.
// -----------------------------------------------------------------------

func (r *reportGormRepo) GetRetentionCohort(ctx context.Context, from, to time.Time) (*RetentionCohortResult, error) {
	// Fetch all (user_id, order_month) pairs in the window.
	// We only count orders in terminal/revenue statuses.
	type rawRow struct {
		UserID     string
		OrderMonth string
	}
	var rows []rawRow

	err := r.db.WithContext(ctx).Raw(`
		SELECT
			o.user_id::text                                             AS user_id,
			TO_CHAR(DATE_TRUNC('month', o.created_at), 'YYYY-MM')       AS order_month
		FROM orders o
		WHERE o.deleted_at IS NULL
		  AND o.status IN ?
		  AND o.created_at >= ? AND o.created_at < ?
		GROUP BY o.user_id, DATE_TRUNC('month', o.created_at)
		ORDER BY o.user_id, DATE_TRUNC('month', o.created_at)
	`, revenueStatuses, from, to).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	// Group months by user_id.
	userMonths := make(map[string][]string)
	userOrder := make([]string, 0) // preserve insertion order
	for _, rw := range rows {
		if _, seen := userMonths[rw.UserID]; !seen {
			userOrder = append(userOrder, rw.UserID)
			userMonths[rw.UserID] = []string{}
		}
		userMonths[rw.UserID] = append(userMonths[rw.UserID], rw.OrderMonth)
	}

	users := make([]UserOrderMonths, 0, len(userOrder))
	for _, uid := range userOrder {
		users = append(users, UserOrderMonths{
			UserID:      uid,
			OrderMonths: userMonths[uid],
		})
	}
	return &RetentionCohortResult{Users: users}, nil
}
