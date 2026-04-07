# Task 07 — Sales & Financial Reports

## Endpoints
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/reports/sales | reports.view |
| GET | /api/v1/admin/reports/orders | reports.view |
| GET | /api/v1/admin/reports/financial | reports.financial |

## Query params (all reports)
- from (date, required), to (date, required)
- granularity: day | week | month
- vendor_id, category_id (optional filters)
- compare_previous: bool (returns previous-period delta)

## Sales report payload
- summary: total_revenue, total_orders, average_order_value, unique_customers
- comparison: { previous_revenue, revenue_delta_pct, ... }
- by_category: [{ category_id, name, revenue, orders }]
- by_vendor_tier: [{ tier, revenue, orders }]
- top_products: [{ product_id, name, units_sold, revenue }] limit 10
- top_vendors: [{ vendor_id, name, revenue, orders }] limit 10
- time_series: [{ date, revenue, orders }]

## Order report payload
- by_status: [{ status, count, percentage }]
- fulfillment_avg_hours, cancellation_rate, return_rate
- time_series: [{ date, created, completed, cancelled }]

## Financial report payload
- gmv (gross merchandise value)
- platform_revenue: { commission_fees, payment_fees, promotion_costs }
- payouts: { pending, completed }
- refunds: { total_amount, count }
- net_revenue

## Implementation
- Reports computed in admin-service via SQL queries against transaction-service
  read replica DB (or via batch internal endpoints)
- Add `GET /internal/reports/sales-aggregate` etc. on transaction-service
- All queries must use indexes on `orders(created_at, status, vendor_id)`

## Caching
- Cache key `admin:report:<type>:<from>:<to>:<filters_hash>`
- TTL 1 hour (3600s) per PRD §5.3
- Cache bypassed if `?nocache=1` and user has reports.financial permission

## Performance
- Each report must complete < 30s for 90-day window (PRD §2.2)
- Use batch SQL aggregation, never per-row loops

## Acceptance
- Sales totals match raw SQL `SUM(total_amount) WHERE status IN (paid,delivered,completed)`
- Cached response served < 200ms
- Cold report < 30s on 90-day window
