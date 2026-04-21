-- M6: Vendor management — add verification workflow and commission columns.

-- verification_status tracks the admin approval lifecycle independently from
-- the existing `status` column (which governs soft-delete / active state).
ALTER TABLE vendor_stores
    ADD COLUMN IF NOT EXISTS verification_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS commission_rate      DECIMAL(5,2) NOT NULL DEFAULT 5.00,
    ADD COLUMN IF NOT EXISTS verification_notes   TEXT,
    ADD COLUMN IF NOT EXISTS verified_by_admin_id UUID;

-- CHECK constraint enforcing allowed verification_status values.
ALTER TABLE vendor_stores
    ADD CONSTRAINT chk_vendor_stores_verification_status
        CHECK (verification_status IN ('pending', 'approved', 'rejected', 'suspended'));

-- CHECK constraint: commission_rate must be between 0 and 100.
ALTER TABLE vendor_stores
    ADD CONSTRAINT chk_vendor_stores_commission_rate
        CHECK (commission_rate >= 0 AND commission_rate <= 100);

-- Backfill: vendors that are already active are considered approved.
UPDATE vendor_stores
SET verification_status = 'approved'
WHERE status = 'active';

-- Partial index to support admin listing / filtering by verification_status.
CREATE INDEX IF NOT EXISTS idx_vendor_stores_verification_status
    ON vendor_stores (verification_status)
    WHERE deleted_at IS NULL;
