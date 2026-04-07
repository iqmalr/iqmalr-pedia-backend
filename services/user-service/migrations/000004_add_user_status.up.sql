-- Add status, banned_at, banned_reason to user_profiles for admin user management.
-- Also add phone and role which are consumed by admin list/filter/full-profile endpoints.
ALTER TABLE user_profiles
    ADD COLUMN IF NOT EXISTS status        VARCHAR(20)  NOT NULL DEFAULT 'active',
    ADD COLUMN IF NOT EXISTS banned_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS banned_reason TEXT,
    ADD COLUMN IF NOT EXISTS phone         VARCHAR(30),
    ADD COLUMN IF NOT EXISTS role          VARCHAR(50)  NOT NULL DEFAULT 'customer';

ALTER TABLE user_profiles
    ADD CONSTRAINT chk_user_profiles_status
        CHECK (status IN ('active', 'banned', 'inactive'));

-- Partial index: only index non-active rows so active-user fast-path uses the smaller index.
CREATE INDEX IF NOT EXISTS idx_user_profiles_status_non_active
    ON user_profiles (status)
    WHERE status != 'active';
