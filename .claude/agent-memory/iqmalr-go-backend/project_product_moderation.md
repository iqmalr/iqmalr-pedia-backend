---
name: Product Moderation Wave (M6 Task 05)
description: Key decisions and patterns from M6 task 05 product moderation implementation
type: project
---

M6 task 05 implemented product moderation across product-service and admin-service.

**Why:** Admin needs to approve/reject/takedown vendor products; moderation lifecycle is separate from product `status` column (draft/active/inactive), mirroring vendor verification_status pattern from task 04.

**Key decisions:**
- Migration 000008 (product-service): adds moderation_status, moderation_notes, moderated_by_admin_id, moderated_at, is_featured columns to products. product_reports table created empty (no public endpoint yet).
- Backfill: `is_active=true` products → moderation_status='approved'. Inactive → stay 'pending' (default).
- `is_featured` is a plain boolean on products table — no featured table, no ordering.
- RabbitMQ event emission (`product.taken_down`, search reindex on approve) deferred to last milestone; TODO comments added at the exact call sites in `product_admin_service.go` `Approve()` and `Takedown()`.
- `ProductAdminClient` interface lives in `internal/client/product_admin_iface.go` with compile-time assertion `var _ ProductAdminClient = (*InternalClient)(nil)`. The service struct field uses this interface, not the concrete `*InternalClient` — enables mocking.
- `ProductEventPublisher` interface + `NoopProductEventPublisher` are defined in `product_admin_service.go` (same file as `VendorEventPublisher`/`NoopVendorEventPublisher` pattern in `vendor_admin_service.go`).
- `NewProductAdminService` signature: `(ic ProductAdminClient, auditRepo, publisher ProductEventPublisher, log)`.
- `cmd/main.go` wires `service.NoopProductEventPublisher{}` with TODO comment for RabbitMQ.
- `doMutateWithAdminIDAndDest` added to internal_client.go — variant used by ModerateProduct/FeatureProduct which return the updated product struct.
- `ErrProductStateConflict` sentinel lives in `internal/client/internal_client.go` (mirrors ErrVendorStateConflict).
- `ErrProductStateConflict` (service-layer) lives in `product_admin_service.go`.
- Admin-service `max()` and `clampLimit()` helpers in `product_admin_service.go`.
- Routes: `/products/moderation-queue` registered BEFORE `/:id` in routes.go to prevent Gin routing ambiguity.
- Unit tests in `product_admin_service_test.go`: 29 tests covering happy path, upstream conflict, publisher failure tolerance, audit log skip-when-no-change, and clampLimit edge cases.

**How to apply:** When adding further product admin actions, extend `ProductAdminClient` interface in `product_admin_iface.go`, implement on `InternalClient`, and add methods to `product_admin_service.go` following the approve/reject/takedown pattern.
