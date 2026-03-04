# IqmalrPedia - Auth Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `auth_db` |
| Service | Auth Service |
| Port | 5433 |
| Purpose | Authentication, Authorization, Token Management |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `users` | User accounts dengan credentials |
| `refresh_tokens` | JWT refresh tokens |
| `password_reset_tokens` | Token untuk reset password |
| `email_verification_tokens` | Token untuk verifikasi email |
| `login_attempts` | Tracking login attempts untuk brute force protection |
| `user_sessions` | Active user sessions |

---

## 📊 Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                        auth_db ERD                               │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                         users                             │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                  │   │
│  │     email           VARCHAR(255) UNIQUE                   │   │
│  │     password        VARCHAR(255)                          │   │
│  │     role            ENUM (user, vendor, admin)            │   │
│  │     is_verified     BOOLEAN                               │   │
│  │     is_active       BOOLEAN                               │   │
│  │     last_login_at   TIMESTAMPTZ                           │   │
│  │     created_at      TIMESTAMPTZ                           │   │
│  │     updated_at      TIMESTAMPTZ                           │   │
│  │     deleted_at      TIMESTAMPTZ                           │   │
│  └───────────────────────┬──────────────────────────────────┘   │
│                          │                                       │
│          ┌───────────────┼───────────────┬───────────────┐      │
│          │ 1:N           │ 1:N           │ 1:N           │      │
│          ▼               ▼               ▼               ▼      │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌────────────┐│
│  │   refresh_  │ │  password_  │ │   email_    │ │   login_   ││
│  │   tokens    │ │reset_tokens │ │verification_│ │  attempts  ││
│  ├─────────────┤ ├─────────────┤ │   tokens    │ ├────────────┤│
│  │ PK id       │ │ PK id       │ ├─────────────┤ │ PK id      ││
│  │ FK user_id  │ │ FK user_id  │ │ PK id       │ │ FK user_id ││
│  │ token_hash  │ │ token_hash  │ │ FK user_id  │ │ ip_address ││
│  │ expires_at  │ │ expires_at  │ │ token_hash  │ │ user_agent ││
│  │ created_at  │ │ used_at     │ │ expires_at  │ │ attempts   ││
│  │ revoked_at  │ │ created_at  │ │ used_at     │ │ locked_unt ││
│  └─────────────┘ └─────────────┘ │ created_at  │ │ created_at ││
│                                  └─────────────┘ └────────────┘│
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                      user_sessions                        │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                  │   │
│  │ FK  user_id         UUID                                  │   │
│  │     session_token   VARCHAR(255) UNIQUE                   │   │
│  │     ip_address      VARCHAR(45)                           │   │
│  │     user_agent      TEXT                                  │   │
│  │     device_info     JSONB                                 │   │
│  │     last_activity   TIMESTAMPTZ                           │   │
│  │     expires_at      TIMESTAMPTZ                           │   │
│  │     created_at      TIMESTAMPTZ                           │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. users

Tabel utama untuk menyimpan informasi user account.

```sql
-- Create enum type for user role
CREATE TYPE user_role AS ENUM ('customer', 'vendor', 'admin');

-- Create users table
CREATE TABLE users (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Authentication
    email VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,  -- bcrypt hash, cost 12
    
    -- Authorization
    role user_role NOT NULL DEFAULT 'customer',
    
    -- Status
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Profile (minimal, detail di user_db.user_profiles)
    full_name VARCHAR(255),
    
    -- Tracking
    last_login_at TIMESTAMPTZ,
    login_count INTEGER NOT NULL DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT uq_users_email UNIQUE (email),
    CONSTRAINT chk_users_email CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

-- Comments
COMMENT ON TABLE users IS 'User accounts untuk autentikasi';
COMMENT ON COLUMN users.id IS 'Unique identifier (UUID)';
COMMENT ON COLUMN users.email IS 'Email address (unique, used for login)';
COMMENT ON COLUMN users.password IS 'Bcrypt password hash dengan cost 12';
COMMENT ON COLUMN users.role IS 'User role: customer, vendor, atau admin';
COMMENT ON COLUMN users.is_verified IS 'Apakah email sudah diverifikasi';
COMMENT ON COLUMN users.is_active IS 'Apakah akun aktif (soft delete flag)';
COMMENT ON COLUMN users.deleted_at IS 'Soft delete timestamp';

-- Indexes
CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_role ON users(role) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_created_at ON users(created_at DESC);

-- Partial unique index untuk email yang belum di-delete
CREATE UNIQUE INDEX uq_users_email_active ON users(email) WHERE deleted_at IS NULL;
```

### 2. refresh_tokens

Menyimpan refresh token untuk JWT authentication.

```sql
CREATE TABLE refresh_tokens (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Token (hashed untuk security)
    token_hash VARCHAR(255) NOT NULL,  -- SHA256 hash dari token
    
    -- Device/Session info
    device_name VARCHAR(255),
    device_type VARCHAR(50),  -- mobile, desktop, tablet
    ip_address VARCHAR(45),
    user_agent TEXT,
    
    -- Validity
    expires_at TIMESTAMPTZ NOT NULL,
    
    -- Status
    is_revoked BOOLEAN NOT NULL DEFAULT FALSE,
    revoked_at TIMESTAMPTZ,
    revoked_reason VARCHAR(100),  -- logout, security, expired, admin
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_refresh_tokens_token_hash UNIQUE (token_hash),
    CONSTRAINT chk_refresh_tokens_expires CHECK (expires_at > created_at)
);

-- Comments
COMMENT ON TABLE refresh_tokens IS 'JWT refresh tokens (hashed untuk security)';
COMMENT ON COLUMN refresh_tokens.token_hash IS 'SHA256 hash dari token asli';
COMMENT ON COLUMN refresh_tokens.is_revoked IS 'Apakah token sudah di-revoke';
COMMENT ON COLUMN refresh_tokens.revoked_reason IS 'Alasan revoke: logout, security, expired, admin';

-- Indexes
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at) WHERE is_revoked = FALSE;
CREATE INDEX idx_refresh_tokens_created_at ON refresh_tokens(created_at DESC);
```

### 3. password_reset_tokens

Token untuk reset password via email.

```sql
CREATE TABLE password_reset_tokens (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Token
    token_hash VARCHAR(255) NOT NULL,  -- SHA256 hash
    
    -- Validity
    expires_at TIMESTAMPTZ NOT NULL,
    
    -- Usage tracking
    used_at TIMESTAMPTZ,
    used_ip_address VARCHAR(45),
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_password_reset_tokens_token_hash UNIQUE (token_hash),
    CONSTRAINT chk_password_reset_expires CHECK (expires_at > created_at)
);

-- Comments
COMMENT ON TABLE password_reset_tokens IS 'Token untuk reset password via email';

-- Indexes
CREATE INDEX idx_password_reset_tokens_user_id ON password_reset_tokens(user_id);
CREATE INDEX idx_password_reset_tokens_expires_at ON password_reset_tokens(expires_at) WHERE used_at IS NULL;
```

### 4. email_verification_tokens

Token untuk verifikasi email.

```sql
CREATE TABLE email_verification_tokens (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Token
    token_hash VARCHAR(255) NOT NULL,  -- SHA256 hash
    
    -- Email yang diverifikasi (untuk case change email)
    email VARCHAR(255) NOT NULL,
    
    -- Validity
    expires_at TIMESTAMPTZ NOT NULL,
    
    -- Usage tracking
    used_at TIMESTAMPTZ,
    used_ip_address VARCHAR(45),
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_email_verification_tokens_token_hash UNIQUE (token_hash),
    CONSTRAINT chk_email_verification_expires CHECK (expires_at > created_at)
);

-- Comments
COMMENT ON TABLE email_verification_tokens IS 'Token untuk verifikasi email';

-- Indexes
CREATE INDEX idx_email_verification_tokens_user_id ON email_verification_tokens(user_id);
CREATE INDEX idx_email_verification_tokens_expires_at ON email_verification_tokens(expires_at) WHERE used_at IS NULL;
```

### 5. login_attempts

Tracking login attempts untuk brute force protection.

```sql
CREATE TABLE login_attempts (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- User (optional, bisa email yang tidak exist)
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    email VARCHAR(255) NOT NULL,
    
    -- Request info
    ip_address VARCHAR(45) NOT NULL,
    user_agent TEXT,
    
    -- Status
    is_successful BOOLEAN NOT NULL DEFAULT FALSE,
    failure_reason VARCHAR(100),  -- invalid_password, user_not_found, account_locked, etc.
    
    -- Lock tracking
    attempt_number INTEGER NOT NULL DEFAULT 1,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE login_attempts IS 'Tracking login attempts untuk brute force protection';
COMMENT ON COLUMN login_attempts.is_successful IS 'Apakah login berhasil';
COMMENT ON COLUMN login_attempts.failure_reason IS 'Alasan kegagalan: invalid_password, user_not_found, account_locked';

-- Indexes
CREATE INDEX idx_login_attempts_email ON login_attempts(email);
CREATE INDEX idx_login_attempts_ip_address ON login_attempts(ip_address);
CREATE INDEX idx_login_attempts_created_at ON login_attempts(created_at DESC);
CREATE INDEX idx_login_attempts_user_failed ON login_attempts(user_id, created_at) WHERE is_successful = FALSE;
```

### 6. user_sessions

Active user sessions untuk session management.

```sql
CREATE TABLE user_sessions (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Session
    session_token VARCHAR(255) NOT NULL,  -- Hashed session token
    
    -- Device info
    device_name VARCHAR(255),
    device_type VARCHAR(50),  -- mobile, desktop, tablet
    browser VARCHAR(100),
    os VARCHAR(100),
    
    -- Network info
    ip_address VARCHAR(45) NOT NULL,
    user_agent TEXT,
    location VARCHAR(255),  -- City, Country (from IP geolocation)
    
    -- Extended info
    device_info JSONB,  -- Additional device metadata
    
    -- Activity
    last_activity TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Validity
    expires_at TIMESTAMPTZ NOT NULL,
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_user_sessions_session_token UNIQUE (session_token)
);

-- Comments
COMMENT ON TABLE user_sessions IS 'Active user sessions untuk session management';
COMMENT ON COLUMN user_sessions.device_info IS 'JSON metadata tentang device';

-- Indexes
CREATE INDEX idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_expires_at ON user_sessions(expires_at) WHERE is_active = TRUE;
CREATE INDEX idx_user_sessions_last_activity ON user_sessions(last_activity DESC);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
-- Create function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply to tables
CREATE TRIGGER trigger_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_user_sessions_updated_at
    BEFORE UPDATE ON user_sessions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Update last_login_at on successful login

```sql
CREATE OR REPLACE FUNCTION update_user_last_login()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_successful = TRUE AND NEW.user_id IS NOT NULL THEN
        UPDATE users 
        SET last_login_at = NOW(),
            login_count = login_count + 1
        WHERE id = NEW.user_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_last_login
    AFTER INSERT ON login_attempts
    FOR EACH ROW
    EXECUTE FUNCTION update_user_last_login();
```

### 3. Cleanup expired tokens

```sql
CREATE OR REPLACE FUNCTION cleanup_expired_tokens()
RETURNS void AS $$
BEGIN
    -- Delete expired refresh tokens
    DELETE FROM refresh_tokens 
    WHERE expires_at < NOW() - INTERVAL '7 days';
    
    -- Delete expired password reset tokens
    DELETE FROM password_reset_tokens 
    WHERE expires_at < NOW() - INTERVAL '7 days';
    
    -- Delete expired email verification tokens
    DELETE FROM email_verification_tokens 
    WHERE expires_at < NOW() - INTERVAL '7 days';
    
    -- Delete old login attempts (keep 30 days)
    DELETE FROM login_attempts 
    WHERE created_at < NOW() - INTERVAL '30 days';
    
    -- Delete expired sessions
    UPDATE user_sessions 
    SET is_active = FALSE 
    WHERE expires_at < NOW() AND is_active = TRUE;
END;
$$ LANGUAGE plpgsql;

-- Create cron job atau manual call
-- SELECT cleanup_expired_tokens();
```

---

## 📊 Views

### 1. Active Sessions View

```sql
CREATE VIEW v_active_sessions AS
SELECT 
    us.id,
    us.user_id,
    u.email,
    u.role,
    us.device_name,
    us.device_type,
    us.browser,
    us.os,
    us.ip_address,
    us.location,
    us.last_activity,
    us.expires_at,
    us.created_at,
    EXTRACT(EPOCH FROM (NOW() - us.last_activity))/60 AS minutes_since_activity
FROM user_sessions us
JOIN users u ON us.user_id = u.id
WHERE us.is_active = TRUE 
  AND us.expires_at > NOW()
  AND u.deleted_at IS NULL;
```

### 2. User Login Statistics

```sql
CREATE VIEW v_user_login_stats AS
SELECT 
    u.id AS user_id,
    u.email,
    u.role,
    u.last_login_at,
    u.login_count,
    COUNT(DISTINCT CASE WHEN la.is_successful THEN la.id END) AS successful_logins,
    COUNT(DISTINCT CASE WHEN NOT la.is_successful THEN la.id END) AS failed_logins,
    COUNT(DISTINCT CASE WHEN NOT la.is_successful AND la.created_at > NOW() - INTERVAL '24 hours' THEN la.id END) AS failed_logins_24h,
    MAX(la.created_at) AS last_login_attempt
FROM users u
LEFT JOIN login_attempts la ON u.id = la.user_id
WHERE u.deleted_at IS NULL
GROUP BY u.id, u.email, u.role, u.last_login_at, u.login_count;
```

---

## 🔒 Security Considerations

### 1. Password Hashing

```go
// Di application layer (Go)
import "golang.org/x/crypto/bcrypt"

// Hash password dengan cost 12
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
    return string(bytes), err
}

// Verify password
func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

### 2. Token Hashing

```go
// Hash token dengan SHA256
import "crypto/sha256"

func HashToken(token string) string {
    hash := sha256.Sum256([]byte(token))
    return hex.EncodeToString(hash[:])
}
```

### 3. Data Encryption

```sql
-- Jika perlu encrypt data sensitif di DB
-- Gunakan pgcrypto extension
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Example: Encrypt sensitive data
-- INSERT INTO sensitive_data (data) VALUES (pgp_sym_encrypt('secret', 'encryption_key'));

-- Decrypt
-- SELECT pgp_sym_decrypt(data, 'encryption_key') FROM sensitive_data;
```

---

## 📈 Index Analysis

### Query Patterns & Index Recommendations

| Query Pattern | Recommended Index | Reason |
|--------------|-------------------|--------|
| Login by email | `idx_users_email` | Fast email lookup |
| List by role | `idx_users_role` | Filter by role |
| Token validation | `uq_refresh_tokens_token_hash` | Unique lookup |
| Active sessions | `idx_user_sessions_expires_at` | Partial index for active |
| Login attempts tracking | `idx_login_attempts_user_failed` | Failed attempts tracking |

---

## 🧪 Sample Data

```sql
-- Insert admin user
INSERT INTO users (email, password, role, is_verified, full_name)
VALUES (
    'admin@iqmalrpedia.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYIBwtk4dca',  -- password: admin123
    'admin',
    TRUE,
    'System Admin'
);

-- Insert test customer
INSERT INTO users (email, password, role, is_verified, full_name)
VALUES (
    'customer@example.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYIBwtk4dca',
    'customer',
    TRUE,
    'Test Customer'
);

-- Insert test vendor
INSERT INTO users (email, password, role, is_verified, full_name)
VALUES (
    'vendor@example.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYIBwtk4dca',
    'vendor',
    TRUE,
    'Test Vendor'
);
```

---

## 📊 Database Statistics Queries

```sql
-- Table sizes
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS total_size,
    pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)) AS table_size,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)) AS indexes_size
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Row counts
SELECT 
    tablename,
    n_live_tup AS row_count
FROM pg_stat_user_tables
ORDER BY n_live_tup DESC;

-- Index usage
SELECT 
    indexrelname AS index_name,
    idx_scan AS times_used,
    idx_tup_read AS tuples_read,
    idx_tup_fetch AS tuples_fetched
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [03-user-database.md](./03-user-database.md)
