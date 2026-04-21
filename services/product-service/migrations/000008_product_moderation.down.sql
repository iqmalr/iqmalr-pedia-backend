-- Reverse M6 Task 05: Product Moderation

DROP TABLE IF EXISTS product_reports;

DROP INDEX IF EXISTS idx_products_moderation_status;

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS chk_products_moderation_status;

ALTER TABLE products
    DROP COLUMN IF EXISTS moderation_status,
    DROP COLUMN IF EXISTS moderation_notes,
    DROP COLUMN IF EXISTS moderated_by_admin_id,
    DROP COLUMN IF EXISTS moderated_at,
    DROP COLUMN IF EXISTS is_featured;
