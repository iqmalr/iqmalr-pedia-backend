-- Add indexes to support internal stats queries on vendor_stores.
-- idx_vendor_stores_status_created_at: supports status+date-range aggregation.
-- Partial index on deleted_at IS NULL to limit index size to active rows.

CREATE INDEX IF NOT EXISTS idx_vendor_stores_status_created_at
    ON vendor_stores (status, created_at)
    WHERE deleted_at IS NULL;
