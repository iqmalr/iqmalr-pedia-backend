-- Partial index to support low-stock count queries efficiently.
-- Filters only non-deleted active products since inactive/archived products
-- are not relevant for the admin low-stock dashboard widget.

CREATE INDEX IF NOT EXISTS idx_products_stock_active
    ON products (stock_quantity)
    WHERE status = 'active' AND deleted_at IS NULL;
