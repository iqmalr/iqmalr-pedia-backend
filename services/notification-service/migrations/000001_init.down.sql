-- Drop in reverse dependency order

-- Views
DROP VIEW IF EXISTS v_notification_stats;
DROP VIEW IF EXISTS v_user_unread_count;
DROP VIEW IF EXISTS v_user_notifications;

-- Utility function
DROP FUNCTION IF EXISTS cleanup_notification_logs();

-- Tables (triggers are dropped automatically with their tables)
DROP TABLE IF EXISTS sms_logs;
DROP TABLE IF EXISTS push_notification_logs;
DROP TABLE IF EXISTS email_logs;
DROP TABLE IF EXISTS device_tokens;
DROP TABLE IF EXISTS notification_preferences;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS notification_templates;

-- Standalone functions
DROP FUNCTION IF EXISTS update_device_token_last_used();
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Enum types
DROP TYPE IF EXISTS sms_status;
DROP TYPE IF EXISTS push_status;
DROP TYPE IF EXISTS email_status;
DROP TYPE IF EXISTS device_platform;
DROP TYPE IF EXISTS notification_status;
DROP TYPE IF EXISTS notification_channel;
DROP TYPE IF EXISTS notification_type;
DROP TYPE IF EXISTS notification_category;
