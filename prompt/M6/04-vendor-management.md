# Task 04 — Vendor Management

## Endpoints
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/vendors | vendors.view |
| GET | /api/v1/admin/vendors/:id | vendors.view |
| GET | /api/v1/admin/vendors/pending | vendors.verify |
| PUT | /api/v1/admin/vendors/:id | vendors.update |
| POST | /api/v1/admin/vendors/:id/approve | vendors.verify |
| POST | /api/v1/admin/vendors/:id/reject | vendors.verify |
| POST | /api/v1/admin/vendors/:id/suspend | vendors.suspend |
| POST | /api/v1/admin/vendors/:id/activate | vendors.suspend |
| PUT | /api/v1/admin/vendors/:id/commission | vendors.update |

## List response
id, name, slug, owner_email, verification_status, status, rating, review_count,
product_count, total_sales, commission_rate, created_at

joined columns from product-service (`product_count`) and transaction-service
(`total_sales`) via `/internal/*` aggregations.

## vendor-service additions
- `GET /internal/vendors?status=pending&...`
- `GET /internal/vendors/:id/documents` — return uploaded NPWP / bank docs URLs
- `POST /internal/vendors/:id/approve` { notes }
- `POST /internal/vendors/:id/reject` { reason }
- `POST /internal/vendors/:id/suspend` { reason }
- `PUT /internal/vendors/:id/commission` { rate }

## Side effects
- Approve → publish event `vendor.approved` (RabbitMQ) → notification-service emails vendor
- Reject/suspend → same pattern with reason in payload

## Audit
All mutating actions logged with before/after snapshot.

## Acceptance
- Pending queue returns only verification_status=pending
- Approve flips status, sets approved_at, approved_by_admin_id
- Suspended vendor cannot create products (product-service must check)
