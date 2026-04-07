DROP INDEX IF EXISTS idx_user_profiles_created_at;
DROP INDEX IF EXISTS idx_user_profiles_last_login_at;

ALTER TABLE user_profiles
    DROP COLUMN IF EXISTS last_login_at;
