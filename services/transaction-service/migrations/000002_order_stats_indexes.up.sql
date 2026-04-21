-- Add indexes to support internal stats queries on orders.
-- idx_orders_created_at: supports date-range filtering for revenue/order stats.
-- idx_orders_status_created_at: supports status+date-range aggregation.

CREATE INDEX IF NOT EXISTS idx_orders_created_at
    ON orders (created_at);

CREATE INDEX IF NOT EXISTS idx_orders_status_created_at
    ON orders (status, created_at);
