# Task 06 — Admin Order Management

## Endpoints
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/orders | orders.view |
| GET | /api/v1/admin/orders/:id | orders.view |
| PUT | /api/v1/admin/orders/:id/status | orders.update |
| POST | /api/v1/admin/orders/:id/refund | orders.refund |
| GET | /api/v1/admin/disputes | disputes.view |
| GET | /api/v1/admin/disputes/:id | disputes.view |
| POST | /api/v1/admin/disputes/:id/resolve | disputes.resolve |

## List filters
status, payment_status, vendor_id, user_id, date range, search by order_number,
min_amount, max_amount

## transaction-service additions
- `GET /internal/orders/admin-list` — full filter set, no user scoping
- `PUT /internal/orders/:id/admin-status-override` { status, reason, admin_id }
  - Bypasses normal status flow guards
  - Inserts order_status_history entry with `changed_by_type=admin`
- `POST /internal/orders/:id/refund` { amount, reason } — Stripe refund + status update
- New table `disputes` (id, order_id, opened_by_user_id, reason, status, resolution_notes, resolved_by_admin_id, resolved_at, created_at)
- `GET /internal/disputes`, `POST /internal/disputes/:id/resolve`

## Note on shipping
The `shipping_method`, `tracking_number`, `shipped_at` fields are exposed
read-only. Admin cannot trigger live shipping actions (shipping-service skipped).
Manual tracking_number entry via `PUT /internal/orders/:id/admin-status-override`
is allowed.

## Acceptance
- Admin can override any order status with reason (audit logged)
- Refund creates Stripe refund AND updates order.payment_status=refunded
- Dispute resolution closes dispute and optionally triggers refund
