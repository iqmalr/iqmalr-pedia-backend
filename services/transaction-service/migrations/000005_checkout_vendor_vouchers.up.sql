-- Add vendor_vouchers JSONB column to checkout_sessions for storing applied vendor vouchers.
ALTER TABLE checkout_sessions
    ADD COLUMN IF NOT EXISTS vendor_vouchers JSONB DEFAULT '[]';
