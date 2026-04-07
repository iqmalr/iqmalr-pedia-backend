# Task 05 — Product Moderation

## Endpoints
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/products | products.view |
| GET | /api/v1/admin/products/moderation-queue | products.moderate |
| GET | /api/v1/admin/products/:id | products.view |
| POST | /api/v1/admin/products/:id/approve | products.moderate |
| POST | /api/v1/admin/products/:id/reject | products.moderate |
| POST | /api/v1/admin/products/:id/request-changes | products.moderate |
| POST | /api/v1/admin/products/:id/takedown | products.moderate |
| POST | /api/v1/admin/products/:id/feature | products.update |

## Queue filters
- type: new_approval | reported | policy_violation
- vendor_id, category_id, date range

## product-service additions
- New columns on `products`: `moderation_status` (pending|approved|rejected|changes_requested|taken_down), `moderation_notes`, `moderated_by_admin_id`, `moderated_at`, `is_featured`
- New table `product_reports` (id, product_id, reporter_user_id, reason, status, created_at)
- `GET /internal/products/moderation?status=...`
- `POST /internal/products/:id/moderate` { action, notes }
- `POST /internal/products/:id/feature` { featured: bool }

## Side effects
- Takedown → set `is_active=false`, emit `product.taken_down` event
- Approve → set `is_active=true`, reindex in search-service via existing event

## Acceptance
- Moderation queue returns oldest-first by default
- Takedown removes product from public listing immediately
- All actions audit-logged
