-- Migrate legacy vendor_bank_accounts (plain account_number) to tokenized payout fields.
-- Idempotent: skips column changes when account_number no longer exists (fresh installs using updated 000001).

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'vendor_bank_accounts' AND column_name = 'account_number'
    ) THEN
        ALTER TABLE vendor_bank_accounts DROP CONSTRAINT IF EXISTS chk_vendor_bank_accounts_account_number;

        ALTER TABLE vendor_bank_accounts ADD COLUMN IF NOT EXISTS payout_account_token VARCHAR(512);
        ALTER TABLE vendor_bank_accounts ADD COLUMN IF NOT EXISTS last_4_digits VARCHAR(4);

        UPDATE vendor_bank_accounts SET
            last_4_digits = RIGHT(LPAD(REGEXP_REPLACE(account_number, '[^0-9]', '', 'g'), 4, '0'), 4),
            payout_account_token = COALESCE(NULLIF(TRIM(payout_account_token), ''), 'legacy-migrated:' || id::text)
        WHERE payout_account_token IS NULL OR TRIM(payout_account_token) = '';

        UPDATE vendor_bank_accounts SET last_4_digits = '0000'
        WHERE last_4_digits IS NULL OR length(last_4_digits) <> 4;

        IF EXISTS (
            SELECT 1 FROM information_schema.columns
            WHERE table_schema = 'public' AND table_name = 'vendor_bank_accounts' AND column_name = 'account_holder'
        ) THEN
            ALTER TABLE vendor_bank_accounts RENAME COLUMN account_holder TO account_holder_name;
        END IF;

        ALTER TABLE vendor_bank_accounts ALTER COLUMN payout_account_token SET NOT NULL;
        ALTER TABLE vendor_bank_accounts ALTER COLUMN last_4_digits SET NOT NULL;

        ALTER TABLE vendor_bank_accounts DROP COLUMN account_number;

        IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_vendor_bank_accounts_last_4') THEN
            ALTER TABLE vendor_bank_accounts ADD CONSTRAINT chk_vendor_bank_accounts_last_4 CHECK (last_4_digits ~ '^[0-9]{4}$');
        END IF;
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS uq_vendor_bank_accounts_vendor_token ON vendor_bank_accounts (vendor_id, payout_account_token) WHERE deleted_at IS NULL;
