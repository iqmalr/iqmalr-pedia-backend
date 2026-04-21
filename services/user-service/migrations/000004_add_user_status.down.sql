-- Reverse: remove status, ban, phone, role columns and related constraint/index.
DROP INDEX IF EXISTS idx_user_profiles_status_non_active;

ALTER TABLE user_profiles
    DROP CONSTRAINT IF EXISTS chk_user_profiles_status;

ALTER TABLE user_profiles
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS banned_at,
    DROP COLUMN IF EXISTS banned_reason,
    DROP COLUMN IF EXISTS phone,
    DROP COLUMN IF EXISTS role;
