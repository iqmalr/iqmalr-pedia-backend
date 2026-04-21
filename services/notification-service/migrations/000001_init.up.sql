-- Enable uuid-ossp for uuid_generate_v4 fallback; uuid_generate_v7 is custom.
-- We use gen_random_uuid() as a portable default for UUID PKs since
-- uuid_generate_v7 is not universally available in stock PostgreSQL.
-- Services that have uuid_generate_v7 wired in can swap the default later.

-- ============================================================
-- ENUM TYPES
-- ============================================================

CREATE TYPE notification_category AS ENUM (
    'order',
    'payment',
    'shipping',
    'promotion',
    'review',
    'system',
    'account',
    'vendor'
);

CREATE TYPE notification_type AS ENUM (
    'order.created',
    'order.confirmed',
    'order.shipped',
    'order.delivered',
    'order.cancelled',
    'payment.pending',
    'payment.success',
    'payment.failed',
    'payment.refunded',
    'shipping.processing',
    'shipping.shipped',
    'shipping.delivered',
    'promotion.new',
    'promotion.ending',
    'review.request',
    'review.replied',
    'system.maintenance',
    'system.announcement',
    'account.verify',
    'account.password_reset',
    'vendor.approved',
    'vendor.rejected',
    'vendor.new_order',
    'vendor.withdrawal'
);

CREATE TYPE notification_channel AS ENUM ('in_app', 'email', 'push', 'sms');

CREATE TYPE notification_status AS ENUM ('pending', 'sent', 'delivered', 'failed', 'bounced');

CREATE TYPE device_platform AS ENUM ('ios', 'android', 'web');

CREATE TYPE email_status AS ENUM ('pending', 'sent', 'delivered', 'opened', 'clicked', 'bounced', 'failed', 'spam');

CREATE TYPE push_status AS ENUM ('pending', 'sent', 'delivered', 'opened', 'failed');

CREATE TYPE sms_status AS ENUM ('pending', 'sent', 'delivered', 'failed');

-- ============================================================
-- SHARED TRIGGER FUNCTION: update_updated_at_column
-- ============================================================

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ============================================================
-- TABLE: notification_templates
-- ============================================================

CREATE TABLE notification_templates (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(100) NOT NULL UNIQUE,
    name            VARCHAR(255) NOT NULL,
    category        notification_category NOT NULL,
    title_template  TEXT NOT NULL,
    body_template   TEXT NOT NULL,
    email_subject   VARCHAR(255),
    email_html      TEXT,
    email_plain     TEXT,
    push_title      TEXT,
    push_body       TEXT,
    sms_template    TEXT,
    variables       JSONB NOT NULL DEFAULT '[]',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_notification_templates_code CHECK (code ~ '^[a-z0-9_\.]+$')
);

COMMENT ON TABLE notification_templates IS 'Template untuk berbagai jenis notifikasi';
COMMENT ON COLUMN notification_templates.code IS 'Unique template code (e.g., order.created, payment.success)';
COMMENT ON COLUMN notification_templates.variables IS 'JSON array of variables: [{"name": "order_id", "type": "string"}]';

CREATE INDEX idx_notification_templates_code     ON notification_templates(code);
CREATE INDEX idx_notification_templates_category ON notification_templates(category);
CREATE INDEX idx_notification_templates_active   ON notification_templates(code) WHERE is_active = TRUE;

CREATE TRIGGER trigger_notification_templates_updated_at
    BEFORE UPDATE ON notification_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- TABLE: notifications
-- ============================================================

CREATE TABLE notifications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id     UUID REFERENCES notification_templates(id) ON DELETE SET NULL,
    user_id         UUID NOT NULL,
    type            notification_type NOT NULL,
    channel         notification_channel NOT NULL DEFAULT 'in_app',
    title           VARCHAR(255) NOT NULL,
    message         TEXT NOT NULL,
    data            JSONB NOT NULL DEFAULT '{}',
    action_url      VARCHAR(500),
    image_url       VARCHAR(500),
    priority        VARCHAR(20) NOT NULL DEFAULT 'normal',
    is_read         BOOLEAN NOT NULL DEFAULT FALSE,
    read_at         TIMESTAMPTZ,
    status          notification_status NOT NULL DEFAULT 'pending',
    sent_at         TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    error_message   TEXT,
    retry_count     INTEGER NOT NULL DEFAULT 0,
    last_retry_at   TIMESTAMPTZ,
    scheduled_at    TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_notifications_retry_count CHECK (retry_count >= 0 AND retry_count <= 5)
);

COMMENT ON TABLE notifications IS 'In-app notifications untuk user';
COMMENT ON COLUMN notifications.type    IS 'Notification type determining content and action';
COMMENT ON COLUMN notifications.channel IS 'Channel: in_app, email, push, sms';
COMMENT ON COLUMN notifications.data    IS 'JSON data for deep linking and additional context';

CREATE INDEX idx_notifications_user_id    ON notifications(user_id);
CREATE INDEX idx_notifications_user_unread ON notifications(user_id, created_at DESC) WHERE is_read = FALSE;
CREATE INDEX idx_notifications_type       ON notifications(type);
CREATE INDEX idx_notifications_status     ON notifications(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_notifications_scheduled  ON notifications(scheduled_at) WHERE status = 'pending' AND scheduled_at IS NOT NULL;
CREATE INDEX idx_notifications_created_at ON notifications(created_at DESC);
CREATE INDEX idx_notifications_expires    ON notifications(expires_at) WHERE expires_at IS NOT NULL;

CREATE TRIGGER trigger_notifications_updated_at
    BEFORE UPDATE ON notifications
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- TABLE: notification_preferences
-- ============================================================

CREATE TABLE notification_preferences (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID NOT NULL UNIQUE,
    order_updates           JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": true, "sms": false}',
    payment_updates         JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": true, "sms": true}',
    shipping_updates        JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": true, "sms": true}',
    promotions              JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": false, "sms": false}',
    reviews                 JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": true, "sms": false}',
    system                  JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": true, "sms": false}',
    account                 JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": true, "sms": true}',
    vendor                  JSONB NOT NULL DEFAULT '{"in_app": true, "email": true, "push": true, "sms": false}',
    quiet_hours_enabled     BOOLEAN NOT NULL DEFAULT FALSE,
    quiet_hours_start       TIME,
    quiet_hours_end         TIME,
    quiet_hours_timezone    VARCHAR(50) DEFAULT 'Asia/Jakarta',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE notification_preferences IS 'Preferensi notifikasi per user per kategori';
COMMENT ON COLUMN notification_preferences.order_updates IS 'JSON dengan keys: in_app, email, push, sms';

CREATE INDEX idx_notification_preferences_user_id ON notification_preferences(user_id);

CREATE TRIGGER trigger_notification_preferences_updated_at
    BEFORE UPDATE ON notification_preferences
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- TABLE: device_tokens
-- ============================================================

CREATE TABLE device_tokens (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL,
    token               VARCHAR(500) NOT NULL UNIQUE,
    platform            device_platform NOT NULL,
    device_name         VARCHAR(255),
    device_id           VARCHAR(255),
    device_model        VARCHAR(100),
    app_version         VARCHAR(20),
    app_build           VARCHAR(20),
    os_version          VARCHAR(50),
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    last_used_at        TIMESTAMPTZ,
    registration_count  INTEGER NOT NULL DEFAULT 1,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_device_tokens_token CHECK (LENGTH(token) >= 50)
);

COMMENT ON TABLE device_tokens IS 'FCM/APNs device tokens untuk push notification';
COMMENT ON COLUMN device_tokens.token     IS 'FCM registration token or APNs device token';
COMMENT ON COLUMN device_tokens.is_active IS 'Token is valid and can receive notifications';

CREATE INDEX idx_device_tokens_user_id  ON device_tokens(user_id);
CREATE INDEX idx_device_tokens_token    ON device_tokens(token);
CREATE INDEX idx_device_tokens_platform ON device_tokens(platform);
CREATE INDEX idx_device_tokens_active   ON device_tokens(user_id) WHERE is_active = TRUE;

CREATE TRIGGER trigger_device_tokens_updated_at
    BEFORE UPDATE ON device_tokens
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- TABLE: email_logs
-- ============================================================

CREATE TABLE email_logs (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id       UUID,
    user_id               UUID,
    email                 VARCHAR(255) NOT NULL,
    subject               VARCHAR(255) NOT NULL,
    status                email_status NOT NULL DEFAULT 'pending',
    provider              VARCHAR(50) NOT NULL,
    provider_message_id   VARCHAR(255),
    error_message         TEXT,
    error_code            VARCHAR(50),
    sent_at               TIMESTAMPTZ,
    delivered_at          TIMESTAMPTZ,
    opened_at             TIMESTAMPTZ,
    clicked_at            TIMESTAMPTZ,
    open_count            INTEGER NOT NULL DEFAULT 0,
    click_count           INTEGER NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE email_logs IS 'Log email yang terkirim via email providers';
COMMENT ON COLUMN email_logs.provider IS 'Email provider: sendgrid, mailgun, ses, smtp';

CREATE INDEX idx_email_logs_user_id         ON email_logs(user_id);
CREATE INDEX idx_email_logs_email           ON email_logs(email);
CREATE INDEX idx_email_logs_notification_id ON email_logs(notification_id);
CREATE INDEX idx_email_logs_status          ON email_logs(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_email_logs_created_at      ON email_logs(created_at DESC);

CREATE TRIGGER trigger_email_logs_updated_at
    BEFORE UPDATE ON email_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- TABLE: push_notification_logs
-- ============================================================

CREATE TABLE push_notification_logs (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id       UUID,
    user_id               UUID NOT NULL,
    device_token_id       UUID,
    token                 VARCHAR(500),
    title                 VARCHAR(255) NOT NULL,
    body                  TEXT NOT NULL,
    status                push_status NOT NULL DEFAULT 'pending',
    provider              VARCHAR(50) NOT NULL,
    provider_message_id   VARCHAR(255),
    error_message         TEXT,
    error_code            VARCHAR(50),
    sent_at               TIMESTAMPTZ,
    delivered_at          TIMESTAMPTZ,
    opened_at             TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE push_notification_logs IS 'Log push notification yang terkirim via FCM/APNs';
COMMENT ON COLUMN push_notification_logs.provider IS 'Push provider: fcm, apns';

CREATE INDEX idx_push_logs_user_id         ON push_notification_logs(user_id);
CREATE INDEX idx_push_logs_notification_id ON push_notification_logs(notification_id);
CREATE INDEX idx_push_logs_device_token_id ON push_notification_logs(device_token_id);
CREATE INDEX idx_push_logs_status          ON push_notification_logs(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_push_logs_created_at      ON push_notification_logs(created_at DESC);

-- Trigger: update last_used_at on device_tokens when push is sent
CREATE OR REPLACE FUNCTION update_device_token_last_used()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.device_token_id IS NOT NULL AND NEW.status = 'sent' THEN
        UPDATE device_tokens
        SET last_used_at = NOW()
        WHERE id = NEW.device_token_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_device_token_last_used
    AFTER UPDATE ON push_notification_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_device_token_last_used();

CREATE TRIGGER trigger_push_logs_updated_at
    BEFORE UPDATE ON push_notification_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- TABLE: sms_logs
-- ============================================================

CREATE TABLE sms_logs (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id       UUID,
    user_id               UUID,
    phone                 VARCHAR(20) NOT NULL,
    message               TEXT NOT NULL,
    status                sms_status NOT NULL DEFAULT 'pending',
    provider              VARCHAR(50) NOT NULL,
    provider_message_id   VARCHAR(255),
    cost                  DECIMAL(10, 4),
    currency              VARCHAR(3) DEFAULT 'USD',
    segments              INTEGER DEFAULT 1,
    error_message         TEXT,
    error_code            VARCHAR(50),
    sent_at               TIMESTAMPTZ,
    delivered_at          TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE sms_logs IS 'Log SMS yang terkirim via SMS providers';
COMMENT ON COLUMN sms_logs.segments IS 'Number of SMS segments (160 chars each)';

CREATE INDEX idx_sms_logs_user_id         ON sms_logs(user_id);
CREATE INDEX idx_sms_logs_phone           ON sms_logs(phone);
CREATE INDEX idx_sms_logs_notification_id ON sms_logs(notification_id);
CREATE INDEX idx_sms_logs_status          ON sms_logs(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_sms_logs_created_at      ON sms_logs(created_at DESC);

CREATE TRIGGER trigger_sms_logs_updated_at
    BEFORE UPDATE ON sms_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- VIEWS
-- ============================================================

CREATE VIEW v_user_notifications AS
SELECT
    n.id,
    n.user_id,
    n.type,
    n.channel,
    n.title,
    n.message,
    n.data,
    n.action_url,
    n.image_url,
    n.is_read,
    n.read_at,
    n.created_at,
    nt.category,
    nt.name AS template_name,
    EXTRACT(EPOCH FROM (NOW() - n.created_at)) / 3600 AS hours_ago
FROM notifications n
LEFT JOIN notification_templates nt ON n.template_id = nt.id
ORDER BY n.created_at DESC;

CREATE VIEW v_user_unread_count AS
SELECT
    user_id,
    COUNT(*)                                            AS total_unread,
    COUNT(*) FILTER (WHERE priority = 'urgent')         AS urgent_unread,
    COUNT(*) FILTER (WHERE priority = 'high')           AS high_unread,
    MAX(created_at)                                     AS last_notification_at
FROM notifications
WHERE is_read = FALSE
GROUP BY user_id;

CREATE VIEW v_notification_stats AS
SELECT
    DATE(created_at)                                                                        AS date,
    type,
    channel,
    COUNT(*)                                                                                AS total_sent,
    COUNT(*) FILTER (WHERE status = 'delivered')                                            AS delivered,
    COUNT(*) FILTER (WHERE status = 'failed')                                               AS failed,
    COUNT(*) FILTER (WHERE is_read = TRUE)                                                  AS read_count,
    ROUND(
        COUNT(*) FILTER (WHERE is_read = TRUE)::NUMERIC /
        NULLIF(COUNT(*) FILTER (WHERE status = 'delivered'), 0) * 100,
        2
    )                                                                                       AS read_rate
FROM notifications
WHERE created_at >= NOW() - INTERVAL '30 days'
GROUP BY DATE(created_at), type, channel
ORDER BY date DESC, type;

-- ============================================================
-- UTILITY FUNCTION: cleanup_notification_logs
-- (Called by background job, not a trigger)
-- ============================================================

CREATE OR REPLACE FUNCTION cleanup_notification_logs()
RETURNS void AS $$
BEGIN
    DELETE FROM email_logs
    WHERE created_at < NOW() - INTERVAL '90 days';

    DELETE FROM push_notification_logs
    WHERE created_at < NOW() - INTERVAL '90 days';

    DELETE FROM sms_logs
    WHERE created_at < NOW() - INTERVAL '90 days';

    DELETE FROM notifications
    WHERE is_read = TRUE
      AND read_at < NOW() - INTERVAL '30 days';

    DELETE FROM notifications
    WHERE expires_at IS NOT NULL
      AND expires_at < NOW();
END;
$$ LANGUAGE plpgsql;

-- ============================================================
-- SEED DATA: predefined notification templates
-- ============================================================

INSERT INTO notification_templates
    (code, name, category, title_template, body_template, email_subject, email_html, push_title, push_body, sms_template, variables)
VALUES
-- Order Created
('order.created', 'Order Created', 'order',
 'Pesanan Baru Dibuat',
 'Pesanan #{{order_number}} telah berhasil dibuat.',
 'Konfirmasi Pesanan #{{order_number}} - IqmalrPedia',
 '<h1>Terima kasih telah berbelanja!</h1><p>Pesanan Anda #{{order_number}} telah berhasil dibuat.</p>',
 'Pesanan Dibuat',
 'Pesanan #{{order_number}} telah berhasil dibuat.',
 'IqmalrPedia: Pesanan #{{order_number}} berhasil dibuat. Total: Rp{{total}}',
 '[{"name": "order_number", "type": "string"}, {"name": "total", "type": "string"}]'),

-- Order Shipped
('order.shipped', 'Order Shipped', 'shipping',
 'Pesanan Sedang Dikirim',
 'Pesanan #{{order_number}} sedang dalam perjalanan. No. Resi: {{tracking_number}}',
 'Pesanan #{{order_number}} Sedang Dikirim',
 '<h1>Pesanan Anda Sedang Dikirim!</h1><p>No. Resi: {{tracking_number}}</p>',
 'Pesanan Dikirim',
 'Pesanan #{{order_number}} dikirim via {{courier}}. Resi: {{tracking_number}}',
 'IqmalrPedia: Pesanan #{{order_number}} dikirim. Resi: {{tracking_number}}',
 '[{"name": "order_number", "type": "string"}, {"name": "tracking_number", "type": "string"}, {"name": "courier", "type": "string"}]'),

-- Payment Success
('payment.success', 'Payment Success', 'payment',
 'Pembayaran Berhasil',
 'Pembayaran untuk pesanan #{{order_number}} telah berhasil.',
 'Pembayaran Berhasil - Pesanan #{{order_number}}',
 '<h1>Pembayaran Berhasil!</h1><p>Terima kasih, pembayaran Anda telah kami terima.</p>',
 'Pembayaran Berhasil',
 'Pembayaran Rp{{amount}} untuk pesanan #{{order_number}} berhasil.',
 'IqmalrPedia: Pembayaran berhasil untuk pesanan #{{order_number}}.',
 '[{"name": "order_number", "type": "string"}, {"name": "amount", "type": "string"}]'),

-- Review Request
('review.request', 'Review Request', 'review',
 'Bagikan Pengalaman Anda',
 'Bagaimana pengalaman Anda dengan {{product_name}}? Berikan review Anda!',
 'Bagaimana Pengalaman Belanja Anda?',
 '<h1>Review Produk Anda</h1><p>Bantu customer lain dengan memberikan review.</p>',
 'Review Produk',
 'Bagaimana pengalaman dengan {{product_name}}?',
 NULL,
 '[{"name": "product_name", "type": "string"}, {"name": "product_id", "type": "string"}]'),

-- Vendor New Order
('vendor.new_order', 'Vendor New Order', 'vendor',
 'Pesanan Baru',
 'Anda mendapat pesanan baru #{{order_number}} senilai Rp{{total}}.',
 'Pesanan Baru #{{order_number}}',
 '<h1>Pesanan Baru!</h1><p>Anda mendapat pesanan baru.</p>',
 'Pesanan Baru',
 'Pesanan baru #{{order_number}} senilai Rp{{total}}',
 'IqmalrPedia: Pesanan baru #{{order_number}}. Proses segera!',
 '[{"name": "order_number", "type": "string"}, {"name": "total", "type": "string"}]');
