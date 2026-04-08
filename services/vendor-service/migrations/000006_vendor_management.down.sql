-- Reverse of 000006_vendor_management.up.sql

DROP INDEX IF EXISTS idx_vendor_stores_verification_status;

ALTER TABLE vendor_stores
    DROP CONSTRAINT IF EXISTS chk_vendor_stores_commission_rate,
    DROP CONSTRAINT IF EXISTS chk_vendor_stores_verification_status,
    DROP COLUMN IF EXISTS verified_by_admin_id,
    DROP COLUMN IF EXISTS verification_notes,
    DROP COLUMN IF EXISTS commission_rate,
    DROP COLUMN IF EXISTS verification_status;
