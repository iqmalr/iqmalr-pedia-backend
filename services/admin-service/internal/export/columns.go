package export

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
)

// -----------------------------------------------------------------------
// Sales
// -----------------------------------------------------------------------

// SalesRows converts a SalesReportDTO into a flat [][]string suitable for
// CSV/XLSX streaming.
// Layout:
//
//	Header row: date, revenue, orders, avg_order_value, unique_customers
//	Data rows:  one per TimeSeries entry
//	Blank row
//	Summary header: metric, value
//	Summary data:   total_revenue, total_orders, average_order_value, unique_customers
func SalesRows(r *dto.SalesReportDTO) [][]string {
	rows := make([][]string, 0, len(r.TimeSeries)+6)

	// Time-series section
	rows = append(rows, []string{"date", "revenue", "orders", "avg_order_value", "unique_customers"})
	for _, p := range r.TimeSeries {
		// avg_order_value per point: revenue / orders (guard zero-div)
		avgOV := 0.0
		if p.Orders > 0 {
			avgOV = p.Revenue / float64(p.Orders)
		}
		rows = append(rows, []string{
			p.Date,
			formatFloat(p.Revenue),
			strconv.FormatInt(p.Orders, 10),
			formatFloat(avgOV),
			"", // unique_customers not available at time-series granularity
		})
	}

	// Blank separator
	rows = append(rows, []string{})

	// Summary block
	rows = append(rows, []string{"metric", "value"})
	rows = append(rows, []string{"total_revenue", formatFloat(r.Summary.TotalRevenue)})
	rows = append(rows, []string{"total_orders", strconv.FormatInt(r.Summary.TotalOrders, 10)})
	rows = append(rows, []string{"average_order_value", formatFloat(r.Summary.AverageOrderValue)})
	rows = append(rows, []string{"unique_customers", strconv.FormatInt(r.Summary.UniqueCustomers, 10)})

	return rows
}

// -----------------------------------------------------------------------
// Orders
// -----------------------------------------------------------------------

// OrdersRows converts an OrdersReportDTO into a flat [][]string.
// Layout:
//
//	Header: date, created, completed, cancelled
//	Data:   one per TimeSeries entry
//	Blank row
//	by_status header: status, count, percentage
//	by_status data:   one per OrderStatusBucket
func OrdersRows(r *dto.OrdersReportDTO) [][]string {
	rows := make([][]string, 0, len(r.TimeSeries)+len(r.ByStatus)+4)

	rows = append(rows, []string{"date", "created", "completed", "cancelled"})
	for _, p := range r.TimeSeries {
		rows = append(rows, []string{
			p.Date,
			strconv.FormatInt(p.Created, 10),
			strconv.FormatInt(p.Completed, 10),
			strconv.FormatInt(p.Cancelled, 10),
		})
	}

	rows = append(rows, []string{})

	rows = append(rows, []string{"status", "count", "percentage"})
	for _, b := range r.ByStatus {
		rows = append(rows, []string{
			b.Status,
			strconv.FormatInt(b.Count, 10),
			formatFloat(b.Percentage),
		})
	}

	return rows
}

// -----------------------------------------------------------------------
// Financial
// -----------------------------------------------------------------------

// FinancialRows converts a FinancialReportDTO into a two-row [][]string
// (header + single data row).
// Fields: gmv, commission_fees, payment_fees, promotion_costs,
//
//	payouts_pending_count, payouts_pending_amount,
//	payouts_completed_count, payouts_completed_amount,
//	refunds_count, refund_amount, net_revenue
func FinancialRows(r *dto.FinancialReportDTO) [][]string {
	return [][]string{
		{
			"gmv",
			"commission_fees",
			"payment_fees",
			"promotion_costs",
			"payouts_pending_count",
			"payouts_pending_amount",
			"payouts_completed_count",
			"payouts_completed_amount",
			"refunds_count",
			"refund_amount",
			"net_revenue",
		},
		{
			formatFloat(r.GMV),
			formatFloat(r.PlatformRevenue.CommissionFees),
			formatFloat(r.PlatformRevenue.PaymentFees),
			formatFloat(r.PlatformRevenue.PromotionCosts),
			strconv.FormatInt(r.Payouts.Pending.Count, 10),
			formatFloat(r.Payouts.Pending.Amount),
			strconv.FormatInt(r.Payouts.Completed.Count, 10),
			formatFloat(r.Payouts.Completed.Amount),
			strconv.FormatInt(r.Refunds.Count, 10),
			formatFloat(r.Refunds.TotalAmount),
			formatFloat(r.NetRevenue),
		},
	}
}

// -----------------------------------------------------------------------
// Vendors
// -----------------------------------------------------------------------

// VendorRows converts a VendorReportResponse into a flat [][]string.
// Header: vendor_id, name, total_sales, order_count, cancellation_rate,
//
//	return_rate, avg_rating, avg_fulfillment_time_hours,
//	commission_earned, total_payouts, current_balance
func VendorRows(r *dto.VendorReportResponse) [][]string {
	rows := make([][]string, 0, len(r.Data)+1)
	rows = append(rows, []string{
		"vendor_id", "name", "total_sales", "order_count",
		"cancellation_rate", "return_rate", "avg_rating",
		"avg_fulfillment_time_hours", "commission_earned",
		"total_payouts", "current_balance",
	})
	for _, v := range r.Data {
		rows = append(rows, []string{
			v.VendorID,
			v.Name,
			formatFloat(v.TotalSales),
			strconv.FormatInt(v.OrderCount, 10),
			formatFloat(v.CancellationRate),
			formatFloat(v.ReturnRate),
			formatFloat(v.AvgRating),
			formatFloat(v.AvgFulfillmentTimeHours),
			formatFloat(v.CommissionEarned),
			formatFloat(v.TotalPayouts),
			formatFloat(v.CurrentBalance),
		})
	}
	return rows
}

// -----------------------------------------------------------------------
// Customers
// -----------------------------------------------------------------------

// CustomerRows converts a CustomerReportDTO into a flat [][]string with
// three sections separated by blank rows:
//
//  1. Segments: name, count, revenue_share
//  2. Active users: single row with dau, wau, mau
//  3. Cohort retention matrix: cohort_month, offset_0_pct, ..., offset_N_pct
//     where N is the maximum offset observed across all cohort entries.
func CustomerRows(r *dto.CustomerReportDTO) [][]string {
	rows := make([][]string, 0, 32)

	// Section 1: segments
	rows = append(rows, []string{"name", "count", "revenue_share"})
	for _, seg := range r.Segments {
		rows = append(rows, []string{
			seg.Name,
			strconv.FormatInt(seg.Count, 10),
			formatFloat(seg.RevenueShare),
		})
	}

	// Section 2: active users
	rows = append(rows, []string{})
	rows = append(rows, []string{"dau", "wau", "mau"})
	rows = append(rows, []string{
		strconv.FormatInt(r.ActiveUsers.DAU, 10),
		strconv.FormatInt(r.ActiveUsers.WAU, 10),
		strconv.FormatInt(r.ActiveUsers.MAU, 10),
	})

	// Section 3: cohort retention matrix (dynamic columns)
	rows = append(rows, []string{})

	// Find max offset across all cohort entries to build dynamic headers.
	maxOffset := 0
	for _, offsets := range r.CohortRetention {
		if len(offsets) > maxOffset {
			maxOffset = len(offsets)
		}
	}

	if len(r.CohortRetention) > 0 {
		// Build header: cohort_month, offset_0_pct, ..., offset_N_pct
		header := make([]string, 0, maxOffset+1)
		header = append(header, "cohort_month")
		for i := 0; i < maxOffset; i++ {
			header = append(header, fmt.Sprintf("offset_%d_pct", i))
		}
		rows = append(rows, header)

		// Sort cohort keys for deterministic output.
		keys := make([]string, 0, len(r.CohortRetention))
		for k := range r.CohortRetention {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, month := range keys {
			offsets := r.CohortRetention[month]
			row := make([]string, 0, maxOffset+1)
			row = append(row, month)
			for i := 0; i < maxOffset; i++ {
				if i < len(offsets) {
					row = append(row, formatFloat(offsets[i]))
				} else {
					row = append(row, "")
				}
			}
			rows = append(rows, row)
		}
	}

	return rows
}

// -----------------------------------------------------------------------
// Promotions
// -----------------------------------------------------------------------

// PromotionRows converts a PromotionReportDTO into a flat [][]string.
// Header: coupon_id, code, name, redemptions, discount_total,
//
//	attributed_revenue, roi_pct
func PromotionRows(r *dto.PromotionReportDTO) [][]string {
	rows := make([][]string, 0, len(r.Coupons)+1)
	rows = append(rows, []string{
		"coupon_id", "code", "name", "redemptions",
		"discount_total", "attributed_revenue", "roi_pct",
	})
	for _, c := range r.Coupons {
		rows = append(rows, []string{
			c.CouponID,
			c.Code,
			c.Name,
			strconv.FormatInt(c.Redemptions, 10),
			formatFloat(c.DiscountTotal),
			formatFloat(c.AttributedRevenue),
			formatFloat(c.ROIPct),
		})
	}
	return rows
}

// -----------------------------------------------------------------------
// Utility
// -----------------------------------------------------------------------

// formatFloat formats f to at most 6 significant decimal places, stripping
// trailing zeros (e.g. 1.5000 → "1.5", 1.0 → "1").
func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
