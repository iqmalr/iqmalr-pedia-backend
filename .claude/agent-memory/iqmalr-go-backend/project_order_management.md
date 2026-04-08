---
name: Order Management Wave (M6 Task 06)
description: Key decisions and patterns from M6 task 06 admin order management and disputes
type: project
---

M6 task 06 implemented admin order management and dispute handling across transaction-service and admin-service.

**Why:** Admin needs full order visibility without user scoping, ability to override order status (bypass state machine), issue Stripe refunds, and manage customer disputes.

**Key decisions:**
- `disputes` table added via golang-migrate. Was originally `000002_disputes.*`; after the AutoMigrate→golang-migrate conversion (chore: 2026-04-08) it was renumbered to `000003_disputes.*`. GORM domain struct `domain.Dispute` created for queries only — NOT registered in any AutoMigrate call.
- Stripe refund: new `pkg/stripe/refund.go` adds `Client.CreateRefund(paymentIntentID, orderID, amountIDR, reason)`. Uses `payment.ProviderPaymentID` (the `pi_xxx`) from `FindLatestByOrderID`.
- `OrderRepository` interface extended with `AdminList`, `AdminUpdateStatus`, `AdminUpdatePaymentStatus` — no user scoping, full filter set.
- New `InternalAdminHandler` in transaction-service handles 8 new /internal endpoints. Registered alongside existing `InternalHandler` in routes.go; both nil-guarded.
- `RegisterRoutes` signature updated (added `internalAdmin *InternalAdminHandler` parameter).
- Admin-service migration `000002_order_dispute_permissions.*` appends `orders.refund`, `disputes.view`, `disputes.resolve` to `admin` role, and `orders.refund` to `finance` role. Support role already had `disputes.*`.
- `ErrOrderStateConflict` and `ErrDisputeAlreadyResolved` sentinels added to `client/internal_client.go` with corresponding `doMutateWithOrderConflict` and `doMutateWithDisputeConflict` helper methods.
- Audit log actions: `order.status_override`, `order.refund`, `dispute.resolve` — before/after diffs included.
- `extractField(v interface{}, field string)` helper added to `order_admin_service.go` for safely pulling string fields from JSON-decoded `interface{}`.
- Route ordering in admin routes.go: `/orders` GET before `/orders/:id`, `/disputes` GET before `/disputes/:id`.
- `isNotFoundError` was intentionally renamed to match existing `isNotFound` helper already defined in `user_admin_handler.go`.
- Interface refactor (2026-04-08): `orderAdminService` and `disputeAdminService` now accept `client.OrderAdminClient` and `client.DisputeAdminClient` interfaces respectively — NOT `*client.InternalClient` directly. Compile-time assertions in `order_admin_iface.go` and `dispute_admin_iface.go`. Service constructors updated accordingly. `main.go` passes `*InternalClient` which satisfies both interfaces.
- Unit tests: `order_admin_service_test.go` (18 cases) and `dispute_admin_service_test.go` (13 cases) in `internal/service` package. Mock pattern: hand-written struct, compile-time assertion, reuse `mockAuditRepo` from `user_admin_service_test.go`.

**Upstream gaps (transaction-service endpoints not yet implemented):**
- GET /internal/orders/admin-list
- GET /internal/orders/:id/admin-detail
- PUT /internal/orders/:id/admin-status-override
- POST /internal/orders/:id/refund
- GET /internal/disputes
- GET /internal/disputes/:id
- POST /internal/disputes/:id/resolve
All stubs/TODO comments are in `client/order_admin_iface.go` and `client/dispute_admin_iface.go`.

**How to apply:** For further order/dispute admin actions, extend `OrderAdminService`/`DisputeAdminService` interfaces and add methods following the OverrideStatus/Resolve pattern. Client methods for new transaction-service endpoints follow `doMutateWithOrderConflict` pattern.
