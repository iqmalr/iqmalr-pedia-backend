---
name: Vendor Management Wave 1 (M6 Task 04)
description: Key decisions and schema facts from the vendor-service vendor management implementation
type: project
---

Migration 000006_vendor_management added `verification_status`, `commission_rate`, `verification_notes`, `verified_by_admin_id` to `vendor_stores`. The existing `status` (vendor_status enum: pending/active/suspended/rejected) is kept untouched — it governs the lifecycle/soft-delete state. `verification_status` (VARCHAR(20)) governs the admin approval workflow independently.

**Why:** The original `status` column conflated activation state with verification state. Separating them allows independent lifecycle management without breaking existing queries.

**How to apply:** When writing queries for "is vendor active for selling", check `verification_status='approved' AND deleted_at IS NULL`. Do NOT use `status='active'` as the approval proxy anymore — task 02 stats queries were updated to use `verification_status='approved'` and `verification_status='pending'` respectively.

Key gotchas:
- `vendor_stores` had `verified_at` and `verified_by` already (from 000001). The new column is `verified_by_admin_id` (UUID, nullable) — distinct from legacy `verified_by`.
- State-transition guards use `WHERE id=? AND verification_status=?` UPDATE + RowsAffected check. Sentinel: `repository.ErrVendorStateConflict` → handler maps to HTTP 409.
- `repository.ErrVendorNotFound` is used by `UpdateCommission` when vendor not found (RowsAffected=0).
- The `vendorStatsProvider` interface in `internal_handler.go` was replaced by `vendorManagementRepo` (superset interface).
- `*VendorRepository` satisfies `vendorManagementRepo` — no DI wiring change needed because `NewVendorInternalHandler` accepts the interface, and the concrete `*VendorRepository` is passed at startup.
- Documents endpoints return empty array with TODO comment — not yet implemented.
- commission_rate uses `float64` (matches existing money fields in vendor-service — no shopspring/decimal dependency).
- `X-Admin-Id` header (UUID) required for approve/reject/suspend/activate; parsed by `requireAdminID()` helper.

Wave 3 additions (admin-service):
- `client.ErrVendorStateConflict` sentinel wraps upstream 409 via `fmt.Errorf("%w", ...)` in `doMutateWithAdminID`.
- `service.ErrStateConflict` is the service-layer sentinel; handler maps it to HTTP 409 `VENDOR_STATE_CONFLICT`.
- All vendor mutations use `doMutateWithAdminID` (sets both `X-Internal-Token` and `X-Admin-Id`).
- `GetProductCountByVendor` wraps product-service `{"success":true,"data":{"counts":{...}}}` — double-wrapped.
- `GetSalesByVendor` hits transaction-service raw `{"sales":{...}}` — NOT wrapped in successWrapper.
- Errgroup fan-out for product+sales enrichment is non-fatal in both ListVendors and GetVendor (same pattern as dashboard).
- `PUT /vendors/:id` (generic update) is intentionally skipped in routes.go — requires future vendor-service upstream endpoint.
- `RegisterRoutes` signature now includes `*VendorAdminHandler` as 4th arg (after userAdminHandler).
