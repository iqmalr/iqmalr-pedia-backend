-- 000004_report_indexes (down)
-- Drops the composite indexes added for M6 task 07 report queries.

DROP INDEX IF EXISTS idx_withdrawals_status_created_at;
DROP INDEX IF EXISTS idx_payments_type_status;
DROP INDEX IF EXISTS idx_order_items_product_id_vendor;
DROP INDEX IF EXISTS idx_orders_status_vendor_created;
DROP INDEX IF EXISTS idx_orders_vendor_id_created_at;
