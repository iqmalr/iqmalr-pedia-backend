# Task 08 — Vendor & Customer Reports

## Endpoints
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/reports/vendors | reports.view |
| GET | /api/v1/admin/reports/customers | reports.view |
| GET | /api/v1/admin/reports/promotions | reports.view |

## Vendor report (per vendor row)
vendor_id, name, total_sales, order_count, cancellation_rate, return_rate,
avg_rating, avg_response_time_hours, avg_fulfillment_time_hours,
commission_earned, total_payouts, current_balance

Sortable on every numeric column. Pagination 50/page.

## Customer report payload
- new_registrations_series: [{ date, count }]
- active_users: { dau, wau, mau }
- segments: [{ name: new|returning|vip, count, revenue_share }]
- repeat_purchase_rate
- clv_avg (avg customer lifetime value, computed = total_revenue / unique_customers)
- cohort_retention: matrix [signup_month][month_offset] = retention_pct (last 6 months)
- acquisition_channels: [{ channel, count }] — derive from `users.referrer` if available, else stub

## Promotion report payload
- per coupon: code, name, redemptions, discount_total, attributed_revenue, roi_pct
- where roi_pct = (attributed_revenue - discount_total) / discount_total * 100

## Data sources
- vendor-service `/internal/vendors/performance?from&to`
- transaction-service order aggregates (already added in task 07)
- user-service `/internal/users/cohort?from&to`
- transaction-service `/internal/coupons/usage-aggregate?from&to`

## Skipped (shipping out of scope)
- ❌ Shipping report (courier performance, delivery times) — not implemented
- Document this skip in admin-service `README.md`

## Acceptance
- Vendor report renders 100 vendors < 5s
- Cohort matrix matches manual SQL spot-check for one cohort
- Promotion ROI matches `(sum(orders.total) - sum(coupon_usages.discount_amount)) / sum(discount_amount)`
