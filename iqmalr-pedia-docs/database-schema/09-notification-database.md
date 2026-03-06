# IqmalrPedia - Notification Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `notification_db` |
| Service | Notification Service |
| Port | 5440 |
| Purpose | Notifications, templates, device tokens, email logs |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `notifications` | In-app notifications untuk user |
| `notification_templates` | Template untuk berbagai jenis notifikasi |
| `notification_preferences` | Preferensi notifikasi per user |
| `device_tokens` | FCM/APNs device tokens untuk push notification |
| `email_logs` | Log email yang terkirim |
| `push_notification_logs` | Log push notification yang terkirim |
| `sms_logs` | Log SMS yang terkirim |

---

## 📊 Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        notification_db ERD                               │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                     notification_templates                        │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │     code            VARCHAR(100) UNIQUE                           │   │
│  │     name            VARCHAR(255)                                  │   │
│  │     category        VARCHAR(50)                                   │   │
│  │     title_template  TEXT                                          │   │
│  │     body_template   TEXT                                          │   │
│  │     email_subject   VARCHAR(255)                                  │   │
│  │     email_html      TEXT                                          │   │
│  │     email_plain     TEXT                                          │   │
│  │     push_title      TEXT                                          │   │
│  │     push_body       TEXT                                          │   │
│  │     sms_template    TEXT                                          │   │
│  │     variables       JSONB                                         │   │
│  │     is_active       BOOLEAN                                       │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  │     updated_at      TIMESTAMPTZ                                   │   │
│  └───────────────────────┬──────────────────────────────────────────┘   │
│                          │                                               │
│                          │ 1:N (reference)                               │
│                          ▼                                               │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                       notifications                               │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │ FK  template_id     UUID                                          │   │
│  │     user_id         UUID (ref auth_db.users)                      │   │
│  │     type            ENUM (order, payment, shipping, etc.)         │   │
│  │     channel         ENUM (in_app, email, push, sms)               │   │
│  │     title           VARCHAR(255)                                  │   │
│  │     message         TEXT                                          │   │
│  │     data            JSONB                                         │   │
│  │     action_url      VARCHAR(500)                                  │   │
│  │     image_url       VARCHAR(500)                                  │   │
│  │     is_read         BOOLEAN                                       │   │
│  │     read_at         TIMESTAMPTZ                                   │   │
│  │     sent_at         TIMESTAMPTZ                                   │   │
│  │     status          ENUM (pending, sent, failed)                  │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                   notification_preferences                        │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │     user_id         UUID UNIQUE (ref auth_db.users)               │   │
│  │     order_updates   JSONB                                         │   │
│  │     promotions      JSONB                                         │   │
│  │     reviews         JSONB                                         │   │
│  │     system          JSONB                                         │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  │     updated_at      TIMESTAMPTZ                                   │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                        device_tokens                              │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │     user_id         UUID (ref auth_db.users)                      │   │
│  │     token           VARCHAR(500) UNIQUE                           │   │
│  │     platform        ENUM (ios, android, web)                      │   │
│  │     device_name     VARCHAR(255)                                  │   │
│  │     device_id       VARCHAR(255)                                  │   │
│  │     app_version     VARCHAR(20)                                   │   │
│  │     os_version      VARCHAR(50)                                   │   │
│  │     is_active       BOOLEAN                                       │   │
│  │     last_used_at    TIMESTAMPTZ                                   │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  │     updated_at      TIMESTAMPTZ                                   │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
│  ┌──────────────────────┐  ┌──────────────────────┐  ┌───────────────┐ │
│  │      email_logs      │  │ push_notification_   │  │   sms_logs    │ │
│  │                      │  │        logs          │  │               │ │
│  ├──────────────────────┤  ├──────────────────────┤  ├───────────────┤ │
│  │ PK id                │  │ PK id                │  │ PK id         │ │
│  │ notification_id      │  │ notification_id      │  │ notification_ │ │
│  │ user_id              │  │ user_id              │  │    id         │ │
│  │ email                │  │ device_token_id      │  │ user_id      │ │
│  │ subject              │  │ token                │  │ phone        │ │
│  │ status               │  │ title                │  │ message      │ │
│  │ provider             │  │ body                 │  │ status       │ │
│  │ provider_message_id  │  │ status               │  │ provider     │ │
│  │ error_message        │  │ provider_message_id  │  │ provider_msg │ │
│  │ sent_at              │  │ error_message        │  │ error_message│ │
│  │ created_at           │  │ sent_at              │  │ sent_at      │ │
│  └──────────────────────┘  │ created_at           │  │ created_at   │ │
│                            └──────────────────────┘  └───────────────┘ │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. notification_templates

Template untuk berbagai jenis notifikasi.

```sql
-- Create enum for notification category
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

-- Create notification_templates table
CREATE TABLE notification_templates (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Template Identifier
    code VARCHAR(100) NOT NULL UNIQUE,  -- e.g., 'order.created', 'payment.success'
    name VARCHAR(255) NOT NULL,
    category notification_category NOT NULL,
    
    -- In-App Template
    title_template TEXT NOT NULL,       -- Supports {{variable}} placeholders
    body_template TEXT NOT NULL,
    
    -- Email Template
    email_subject VARCHAR(255),
    email_html TEXT,                    -- HTML template
    email_plain TEXT,                   -- Plain text fallback
    
    -- Push Notification Template
    push_title TEXT,
    push_body TEXT,
    
    -- SMS Template
    sms_template TEXT,                  -- Max 160 chars recommended
    
    -- Variables Definition
    variables JSONB DEFAULT '[]',       -- List of variables used: [{"name": "order_id", "type": "string"}]
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_notification_templates_code CHECK (code ~ '^[a-z0-9_\.]+$')
);

-- Comments
COMMENT ON TABLE notification_templates IS 'Template untuk berbagai jenis notifikasi';
COMMENT ON COLUMN notification_templates.code IS 'Unique template code (e.g., order.created, payment.success)';
COMMENT ON COLUMN notification_templates.variables IS 'JSON array of variables: [{"name": "order_id", "type": "string"}]';

-- Indexes
CREATE INDEX idx_notification_templates_code ON notification_templates(code);
CREATE INDEX idx_notification_templates_category ON notification_templates(category);
CREATE INDEX idx_notification_templates_active ON notification_templates(code) WHERE is_active = TRUE;
```

### 2. notifications

In-app notifications untuk user.

```sql
-- Create enum for notification type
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

-- Create enum for notification channel
CREATE TYPE notification_channel AS ENUM ('in_app', 'email', 'push', 'sms');

-- Create enum for notification status
CREATE TYPE notification_status AS ENUM ('pending', 'sent', 'delivered', 'failed', 'bounced');

-- Create notifications table
CREATE TABLE notifications (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Template reference
    template_id UUID REFERENCES notification_templates(id) ON DELETE SET NULL,
    
    -- User reference (no constraint, cross-service)
    user_id UUID NOT NULL,  -- Reference ke auth_db.users.id
    
    -- Type & Channel
    type notification_type NOT NULL,
    channel notification_channel NOT NULL DEFAULT 'in_app',
    
    -- Content (rendered from template)
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    
    -- Rich Content
    data JSONB DEFAULT '{}',      -- Additional data (order_id, product_id, etc.)
    action_url VARCHAR(500),       -- Deep link URL
    image_url VARCHAR(500),        -- Image for in-app notification
    
    -- Priority
    priority VARCHAR(20) NOT NULL DEFAULT 'normal',  -- low, normal, high, urgent
    
    -- Read Status
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    read_at TIMESTAMPTZ,
    
    -- Send Status
    status notification_status NOT NULL DEFAULT 'pending',
    sent_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    
    -- Error tracking
    error_message TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0,
    last_retry_at TIMESTAMPTZ,
    
    -- Scheduled
    scheduled_at TIMESTAMPTZ,      -- For scheduled notifications
    
    -- Expiry
    expires_at TIMESTAMPTZ,        -- Notification expires after this time
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_notifications_retry_count CHECK (retry_count >= 0 AND retry_count <= 5)
);

-- Comments
COMMENT ON TABLE notifications IS 'In-app notifications untuk user';
COMMENT ON COLUMN notifications.type IS 'Notification type determining content and action';
COMMENT ON COLUMN notifications.channel IS 'Channel: in_app, email, push, sms';
COMMENT ON COLUMN notifications.data IS 'JSON data for deep linking and additional context';

-- Indexes
CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_user_unread ON notifications(user_id, created_at DESC) WHERE is_read = FALSE;
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_status ON notifications(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_notifications_scheduled ON notifications(scheduled_at) WHERE status = 'pending' AND scheduled_at IS NOT NULL;
CREATE INDEX idx_notifications_created_at ON notifications(created_at DESC);
CREATE INDEX idx_notifications_expires ON notifications(expires_at) WHERE expires_at IS NOT NULL;
```

### 3. notification_preferences

Preferensi notifikasi per user.

```sql
CREATE TABLE notification_preferences (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- User reference (no constraint, cross-service)
    user_id UUID NOT NULL UNIQUE,  -- Reference ke auth_db.users.id
    
    -- Order notifications
    order_updates JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": true,
        "sms": false
    }',
    
    -- Payment notifications
    payment_updates JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": true,
        "sms": true
    }',
    
    -- Shipping notifications
    shipping_updates JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": true,
        "sms": true
    }',
    
    -- Promotion notifications
    promotions JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": false,
        "sms": false
    }',
    
    -- Review notifications
    reviews JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": true,
        "sms": false
    }',
    
    -- System notifications (always on for in_app)
    system JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": true,
        "sms": false
    }',
    
    -- Account notifications
    account JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": true,
        "sms": true
    }',
    
    -- Vendor notifications (for vendor users)
    vendor JSONB NOT NULL DEFAULT '{
        "in_app": true,
        "email": true,
        "push": true,
        "sms": false
    }',
    
    -- Quiet hours
    quiet_hours_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    quiet_hours_start TIME,         -- e.g., '22:00:00'
    quiet_hours_end TIME,           -- e.g., '07:00:00'
    quiet_hours_timezone VARCHAR(50) DEFAULT 'Asia/Jakarta',
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE notification_preferences IS 'Preferensi notifikasi per user per kategori';
COMMENT ON COLUMN notification_preferences.order_updates IS 'JSON dengan keys: in_app, email, push, sms';

-- Indexes
CREATE INDEX idx_notification_preferences_user_id ON notification_preferences(user_id);
```

### 4. device_tokens

FCM/APNs device tokens untuk push notification.

```sql
-- Create enum for platform
CREATE TYPE device_platform AS ENUM ('ios', 'android', 'web');

-- Create device_tokens table
CREATE TABLE device_tokens (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- User reference (no constraint, cross-service)
    user_id UUID NOT NULL,  -- Reference ke auth_db.users.id
    
    -- Token
    token VARCHAR(500) NOT NULL UNIQUE,  -- FCM token or APNs token
    
    -- Platform
    platform device_platform NOT NULL,
    
    -- Device Info
    device_name VARCHAR(255),           -- e.g., "John's iPhone"
    device_id VARCHAR(255),             -- Unique device identifier
    device_model VARCHAR(100),          -- e.g., "iPhone 14 Pro"
    
    -- App Info
    app_version VARCHAR(20),            -- e.g., "1.0.0"
    app_build VARCHAR(20),              -- e.g., "100"
    
    -- OS Info
    os_version VARCHAR(50),             -- e.g., "iOS 17.0"
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Tracking
    last_used_at TIMESTAMPTZ,
    registration_count INTEGER NOT NULL DEFAULT 1,  -- How many times registered
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_device_tokens_token CHECK (LENGTH(token) >= 50)
);

-- Comments
COMMENT ON TABLE device_tokens IS 'FCM/APNs device tokens untuk push notification';
COMMENT ON COLUMN device_tokens.token IS 'FCM registration token or APNs device token';
COMMENT ON COLUMN device_tokens.is_active IS 'Token is valid and can receive notifications';

-- Indexes
CREATE INDEX idx_device_tokens_user_id ON device_tokens(user_id);
CREATE INDEX idx_device_tokens_token ON device_tokens(token);
CREATE INDEX idx_device_tokens_platform ON device_tokens(platform);
CREATE INDEX idx_device_tokens_active ON device_tokens(user_id) WHERE is_active = TRUE;
```

### 5. email_logs

Log email yang terkirim.

```sql
-- Create enum for email status
CREATE TYPE email_status AS ENUM ('pending', 'sent', 'delivered', 'opened', 'clicked', 'bounced', 'failed', 'spam');

-- Create email_logs table
CREATE TABLE email_logs (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Notification reference
    notification_id UUID,  -- Reference ke notifications.id
    
    -- User reference (no constraint, cross-service)
    user_id UUID,
    
    -- Email details
    email VARCHAR(255) NOT NULL,
    subject VARCHAR(255) NOT NULL,
    
    -- Status
    status email_status NOT NULL DEFAULT 'pending',
    
    -- Provider info
    provider VARCHAR(50) NOT NULL,           -- e.g., 'sendgrid', 'mailgun', 'ses'
    provider_message_id VARCHAR(255),        -- Message ID from provider
    
    -- Error tracking
    error_message TEXT,
    error_code VARCHAR(50),
    
    -- Tracking
    sent_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    opened_at TIMESTAMPTZ,
    clicked_at TIMESTAMPTZ,
    open_count INTEGER NOT NULL DEFAULT 0,
    click_count INTEGER NOT NULL DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE email_logs IS 'Log email yang terkirim via email providers';
COMMENT ON COLUMN email_logs.provider IS 'Email provider: sendgrid, mailgun, ses, smtp';

-- Indexes
CREATE INDEX idx_email_logs_user_id ON email_logs(user_id);
CREATE INDEX idx_email_logs_email ON email_logs(email);
CREATE INDEX idx_email_logs_notification_id ON email_logs(notification_id);
CREATE INDEX idx_email_logs_status ON email_logs(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_email_logs_created_at ON email_logs(created_at DESC);
```

### 6. push_notification_logs

Log push notification yang terkirim.

```sql
-- Create enum for push status
CREATE TYPE push_status AS ENUM ('pending', 'sent', 'delivered', 'opened', 'failed');

-- Create push_notification_logs table
CREATE TABLE push_notification_logs (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Notification reference
    notification_id UUID,  -- Reference ke notifications.id
    
    -- User reference (no constraint, cross-service)
    user_id UUID NOT NULL,
    
    -- Device reference
    device_token_id UUID,  -- Reference ke device_tokens.id
    token VARCHAR(500),    -- Token at time of send (snapshot)
    
    -- Content
    title VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    
    -- Status
    status push_status NOT NULL DEFAULT 'pending',
    
    -- Provider info
    provider VARCHAR(50) NOT NULL,           -- e.g., 'fcm', 'apns'
    provider_message_id VARCHAR(255),        -- Message ID from provider
    
    -- Error tracking
    error_message TEXT,
    error_code VARCHAR(50),
    
    -- Tracking
    sent_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    opened_at TIMESTAMPTZ,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE push_notification_logs IS 'Log push notification yang terkirim via FCM/APNs';
COMMENT ON COLUMN push_notification_logs.provider IS 'Push provider: fcm, apns';

-- Indexes
CREATE INDEX idx_push_logs_user_id ON push_notification_logs(user_id);
CREATE INDEX idx_push_logs_notification_id ON push_notification_logs(notification_id);
CREATE INDEX idx_push_logs_device_token_id ON push_notification_logs(device_token_id);
CREATE INDEX idx_push_logs_status ON push_notification_logs(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_push_logs_created_at ON push_notification_logs(created_at DESC);
```

### 7. sms_logs

Log SMS yang terkirim.

```sql
-- Create enum for SMS status
CREATE TYPE sms_status AS ENUM ('pending', 'sent', 'delivered', 'failed');

-- Create sms_logs table
CREATE TABLE sms_logs (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Notification reference
    notification_id UUID,  -- Reference ke notifications.id
    
    -- User reference (no constraint, cross-service)
    user_id UUID,
    
    -- SMS details
    phone VARCHAR(20) NOT NULL,
    message TEXT NOT NULL,
    
    -- Status
    status sms_status NOT NULL DEFAULT 'pending',
    
    -- Provider info
    provider VARCHAR(50) NOT NULL,           -- e.g., 'twilio', 'nexmo', 'infobip'
    provider_message_id VARCHAR(255),        -- Message ID from provider
    
    -- Cost
    cost DECIMAL(10, 4),                     -- Cost in selected currency
    currency VARCHAR(3) DEFAULT 'USD',
    segments INTEGER DEFAULT 1,              -- SMS segments used
    
    -- Error tracking
    error_message TEXT,
    error_code VARCHAR(50),
    
    -- Tracking
    sent_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE sms_logs IS 'Log SMS yang terkirim via SMS providers';
COMMENT ON COLUMN sms_logs.segments IS 'Number of SMS segments (160 chars each)';

-- Indexes
CREATE INDEX idx_sms_logs_user_id ON sms_logs(user_id);
CREATE INDEX idx_sms_logs_phone ON sms_logs(phone);
CREATE INDEX idx_sms_logs_notification_id ON sms_logs(notification_id);
CREATE INDEX idx_sms_logs_status ON sms_logs(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_sms_logs_created_at ON sms_logs(created_at DESC);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
CREATE TRIGGER trigger_notification_templates_updated_at
    BEFORE UPDATE ON notification_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_notifications_updated_at
    BEFORE UPDATE ON notifications
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_notification_preferences_updated_at
    BEFORE UPDATE ON notification_preferences
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_device_tokens_updated_at
    BEFORE UPDATE ON device_tokens
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_email_logs_updated_at
    BEFORE UPDATE ON email_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_push_logs_updated_at
    BEFORE UPDATE ON push_notification_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_sms_logs_updated_at
    BEFORE UPDATE ON sms_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Update device token last_used_at on push send

```sql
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
```

### 3. Cleanup old logs

```sql
CREATE OR REPLACE FUNCTION cleanup_notification_logs()
RETURNS void AS $$
BEGIN
    -- Delete old email logs (keep 90 days)
    DELETE FROM email_logs 
    WHERE created_at < NOW() - INTERVAL '90 days';
    
    -- Delete old push notification logs (keep 90 days)
    DELETE FROM push_notification_logs 
    WHERE created_at < NOW() - INTERVAL '90 days';
    
    -- Delete old SMS logs (keep 90 days)
    DELETE FROM sms_logs 
    WHERE created_at < NOW() - INTERVAL '90 days';
    
    -- Delete old read notifications (keep 30 days)
    DELETE FROM notifications 
    WHERE is_read = TRUE 
      AND read_at < NOW() - INTERVAL '30 days';
    
    -- Delete expired notifications
    DELETE FROM notifications 
    WHERE expires_at IS NOT NULL 
      AND expires_at < NOW();
END;
$$ LANGUAGE plpgsql;
```

---

## 📊 Views

### 1. User Notifications View

```sql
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
    EXTRACT(EPOCH FROM (NOW() - n.created_at))/3600 AS hours_ago
FROM notifications n
LEFT JOIN notification_templates nt ON n.template_id = nt.id
ORDER BY n.created_at DESC;
```

### 2. User Unread Count View

```sql
CREATE VIEW v_user_unread_count AS
SELECT 
    user_id,
    COUNT(*) AS total_unread,
    COUNT(*) FILTER (WHERE priority = 'urgent') AS urgent_unread,
    COUNT(*) FILTER (WHERE priority = 'high') AS high_unread,
    MAX(created_at) AS last_notification_at
FROM notifications
WHERE is_read = FALSE
GROUP BY user_id;
```

### 3. Notification Statistics View

```sql
CREATE VIEW v_notification_stats AS
SELECT 
    DATE(created_at) AS date,
    type,
    channel,
    COUNT(*) AS total_sent,
    COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
    COUNT(*) FILTER (WHERE status = 'failed') AS failed,
    COUNT(*) FILTER (WHERE is_read = TRUE) AS read_count,
    ROUND(
        COUNT(*) FILTER (WHERE is_read = TRUE)::NUMERIC / 
        NULLIF(COUNT(*) FILTER (WHERE status = 'delivered'), 0) * 100, 
        2
    ) AS read_rate
FROM notifications
WHERE created_at >= NOW() - INTERVAL '30 days'
GROUP BY DATE(created_at), type, channel
ORDER BY date DESC, type;
```

---

## 📝 Predefined Templates

```sql
-- Order notifications
INSERT INTO notification_templates (code, name, category, title_template, body_template, email_subject, email_html, push_title, push_body, sms_template, variables) VALUES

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
```

---

## 🧪 Sample Data

```sql
-- Insert notification preference for user
INSERT INTO notification_preferences (user_id)
VALUES ('user-uuid-from-auth');

-- Insert device token
INSERT INTO device_tokens (user_id, token, platform, device_name, device_model, app_version, os_version)
VALUES (
    'user-uuid',
    'fCM_token_string_here_very_long_token_value',
    'android',
    'Samsung Galaxy S23',
    'SM-S911B',
    '1.0.0',
    '14'
);

-- Insert notification
INSERT INTO notifications (user_id, type, channel, title, message, data, action_url)
VALUES (
    'user-uuid',
    'order.created',
    'in_app',
    'Pesanan Baru Dibuat',
    'Pesanan #ORD-20250118-0001 telah berhasil dibuat.',
    '{"order_id": "order-uuid", "order_number": "ORD-20250118-0001"}',
    '/orders/order-uuid'
);
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [02-auth-database.md](./02-auth-database.md)
