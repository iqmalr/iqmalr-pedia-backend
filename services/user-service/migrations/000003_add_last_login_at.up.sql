-- Add last_login_at column to user_profiles for active user tracking.
-- Populated by auth-service login events (future). For now returns 0 for active_users.
ALTER TABLE user_profiles
    ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_user_profiles_last_login_at
    ON user_profiles (last_login_at)
    WHERE last_login_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_user_profiles_created_at
    ON user_profiles (created_at);
