---
name: transaction-service golang-migrate conversion
description: Key facts from converting transaction-service from GORM AutoMigrate to golang-migrate (completed 2026-04-08)
type: project
---

transaction-service is fully on golang-migrate. AutoMigrate call removed from `cmd/main.go`.

**Why:** The TODO in CLAUDE.md flagged this as a production blocker — AutoMigrate provides no rollback, no sequential history, and no idempotency guarantees.

**Migration numbering state (current):**
- `000001_init` — creates all 13 base tables previously managed by AutoMigrate
- `000002_order_stats_indexes` — adds `idx_orders_created_at` and `idx_orders_status_created_at` (originally 000001; both indexes are also in 000001 with IF NOT EXISTS so 000002 is a safe no-op on fresh DBs)
- `000003_disputes` — disputes table (originally 000002)

**Key judgment calls made:**
- `order_status_histories` table name: GORM default plural of `OrderStatusHistory`. The DB schema doc says `order_status_history` (singular) but no `TableName()` override exists, so GORM AutoMigrate would have created `order_status_histories`. Migration uses GORM-derived name to not break existing data or queries.
- `Order.CouponID` FK: `ON DELETE SET NULL` — coupon records can be deleted without orphaning orders.
- `CheckoutSession.cart_id` FK: `ON DELETE RESTRICT` — prevents dangling checkout sessions.
- `StockReservation.checkout_session_id` FK: `ON DELETE CASCADE` — reservations are meaningless without their session.
- `Transaction.order_item_id` FK: `ON DELETE RESTRICT` — financial audit trail must not lose item references.
- `withdrawals.vendor_id`: no FK (cross-service UUID; vendor-service owns that table).
- Status columns: no CHECK constraints invented where GORM had none, to avoid behavioral change.

**New files created:**
- `services/transaction-service/pkg/migrate/migrate.go` — copied verbatim from admin-service
- `services/transaction-service/migrations/000001_init.up.sql` / `.down.sql`

**Config change:** Added `MigrateDSN()` method to `DatabaseConfig` in `config/config.go` (same pattern as admin-service).

**How to apply:** Next transaction-service migration is `000005_*` (000004 was used by M6 task 07 report indexes). Always use `IF NOT EXISTS` for table/index creation. Down migration must `DROP TABLE IF EXISTS ... CASCADE` in reverse FK order.
