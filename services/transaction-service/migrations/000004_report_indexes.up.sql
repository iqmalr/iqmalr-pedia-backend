-- 000004_report_indexes
-- Adds composite indexes to support the report aggregate queries introduced in M6 task 07.
-- Uses IF NOT EXISTS throughout; safe to apply on fresh databases.

-- Composite index for sales/orders aggregate queries filtered by vendor_id and time window.
CREATE INDEX IF NOT EXISTS idx_orders_vendor_id_created_at
    ON orders (vendor_id, created_at)
    WHERE deleted_at IS NULL;

-- Composite index for sales aggregate filtered to revenue-producing statuses + time window.
CREATE INDEX IF NOT EXISTS idx_orders_status_vendor_created
    ON orders (status, vendor_id, created_at)
    WHERE deleted_at IS NULL;

-- Index on order_items.product_id to speed up product-level aggregation joins.
-- Already exists as idx_order_items_product_id in 000001; this is a no-op guard.
CREATE INDEX IF NOT EXISTS idx_order_items_product_id_vendor
    ON order_items (product_id, vendor_id);

-- Index on payments.type and payments.status to support financial refund aggregation.
CREATE INDEX IF NOT EXISTS idx_payments_type_status
    ON payments (type, status);

-- Index on withdrawals.status and created_at for payout aggregation.
CREATE INDEX IF NOT EXISTS idx_withdrawals_status_created_at
    ON withdrawals (status, created_at);
