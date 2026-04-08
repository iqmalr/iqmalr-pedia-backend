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
- RabbitMQ event emission (`product.taken_down`, search reindex on approve) deferred to last milestone; TODO comments added at the exact call sites in `repository/product_repository.go` `Moderate()`.
- `productInternalProvider` interface in internal_handler.go extended to include the 4 new moderation repo methods — keeps handler testable without depending on concrete repo.
- `doMutateWithAdminIDAndDest` added to internal_client.go — variant of `doMutateWithAdminID` that always decodes the response body (used by ModerateProduct/FeatureProduct which return the updated product).
- `ErrProductStateConflict` sentinel added to client package (mirrors ErrVendorStateConflict pattern).
- product-service `Moderate()` method validates action in-repo and returns the updated product struct directly (avoids second round-trip in handler).
- Admin-service `max()` and `clampLimit()` helpers added to product_admin_service.go (Go 1.21+ has built-in max but module is go 1.26 so safe).
- Routes: `/products/moderation-queue` registered BEFORE `/:id` in routes.go to prevent Gin routing ambiguity.

**How to apply:** When adding further product admin actions, extend `productInternalProvider` interface and add methods to `product_admin_service.go` following the approve/reject/takedown pattern.
