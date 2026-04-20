# Task 02 — Dashboard & Metrics

## Endpoints
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/dashboard | dashboard.view |
| GET | /api/v1/admin/metrics | dashboard.view |
| GET | /api/v1/admin/alerts | dashboard.view |

## Dashboard payload
- today: { revenue, orders, new_users, new_vendors }
- trends: { revenue_7d[], revenue_30d[], orders_7d[], users_30d[] }
- alerts_count: { pending_vendor_verifications, unresolved_disputes, low_stock_products }

## Data sources (read-only via internal REST)
- transaction-service: `GET /internal/orders/stats?from&to`, `GET /internal/orders/revenue-series?from&to&bucket=day`
- user-service: `GET /internal/users/stats?from&to`
- vendor-service: `GET /internal/vendors/stats?from&to`, `GET /internal/vendors/pending-count`
- product-service: `GET /internal/products/low-stock-count`

These `/internal/*` endpoints must be added to each service in scope —
protected by an `X-Internal-Token` shared secret (env `INTERNAL_API_TOKEN`).

## Caching
- Cache dashboard payload in Redis with key `admin:dashboard:v1` TTL 60s
- `/metrics` is uncached (real-time)

## Acceptance
- Dashboard returns within 2s on cached path
- Each metric verified against direct DB count
- Cache invalidated by TTL only (no manual invalidation needed)
