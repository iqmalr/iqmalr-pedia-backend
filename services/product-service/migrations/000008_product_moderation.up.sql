-- M6 Task 05: Product Moderation — add moderation lifecycle columns and product_reports table.

-- -----------------------------------------------------------------------
-- 1. Extend products table
-- -----------------------------------------------------------------------

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS moderation_status     VARCHAR(20) NOT NULL DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS moderation_notes      TEXT,
    ADD COLUMN IF NOT EXISTS moderated_by_admin_id UUID,
    ADD COLUMN IF NOT EXISTS moderated_at          TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS is_featured           BOOLEAN NOT NULL DEFAULT FALSE;

-- CHECK constraint: allowed moderation_status values.
ALTER TABLE products
    ADD CONSTRAINT chk_products_moderation_status
        CHECK (moderation_status IN ('pending', 'approved', 'rejected', 'changes_requested', 'taken_down'));

-- -----------------------------------------------------------------------
-- 2. Backfill existing products
-- -----------------------------------------------------------------------

-- Active products are considered already approved (they were live before M6).
UPDATE products
SET moderation_status = 'approved'
WHERE status = 'active'
  AND deleted_at IS NULL;

-- Inactive products that have never been through the new moderation flow stay
-- 'pending' (the DEFAULT already covers newly inserted rows; this makes the
-- existing inactive rows explicit).
-- No UPDATE needed — DEFAULT 'pending' is already applied on the ALTER above
-- and remaining rows are already 'pending'.

-- -----------------------------------------------------------------------
-- 3. Indexes
-- -----------------------------------------------------------------------

-- Partial index: admin moderation queue only queries non-approved products.
CREATE INDEX IF NOT EXISTS idx_products_moderation_status
    ON products (moderation_status, created_at)
    WHERE moderation_status != 'approved';

-- -----------------------------------------------------------------------
-- 4. product_reports table (created but no public report endpoint yet — future task)
-- -----------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS product_reports (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id       UUID        NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    reporter_user_id UUID,
    reason           TEXT,
    status           VARCHAR(20) NOT NULL DEFAULT 'open',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_product_reports_product_id
    ON product_reports (product_id);

CREATE INDEX IF NOT EXISTS idx_product_reports_status
    ON product_reports (status);
