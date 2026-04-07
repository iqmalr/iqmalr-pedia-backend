-- Extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ─── admin_roles ─────────────────────────────────────────────────────────────
CREATE TABLE admin_roles (
    id          UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(100) NOT NULL,
    permissions JSONB       NOT NULL DEFAULT '[]',
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_admin_roles_name
    ON admin_roles (name)
    WHERE deleted_at IS NULL;

-- ─── admin_users ─────────────────────────────────────────────────────────────
CREATE TABLE admin_users (
    id              UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    email           VARCHAR(255) NOT NULL,
    password_hash   VARCHAR(255),
    name            VARCHAR(255),
    role_id         UUID        NOT NULL REFERENCES admin_roles (id) ON DELETE RESTRICT,
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_admin_users_email
    ON admin_users (email)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_admin_users_role_id
    ON admin_users (role_id);

-- ─── admin_audit_logs ────────────────────────────────────────────────────────
CREATE TABLE admin_audit_logs (
    id            UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    admin_id      UUID        REFERENCES admin_users (id) ON DELETE SET NULL,
    action        VARCHAR(255),
    resource_type VARCHAR(100),
    resource_id   VARCHAR(100),
    payload       JSONB,
    ip            VARCHAR(45),
    user_agent    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_admin_audit_logs_admin_id_created_at
    ON admin_audit_logs (admin_id, created_at DESC);

CREATE INDEX idx_admin_audit_logs_resource
    ON admin_audit_logs (resource_type, resource_id);

-- ─── updated_at trigger ──────────────────────────────────────────────────────
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_admin_roles_updated_at
    BEFORE UPDATE ON admin_roles
    FOR EACH ROW
    EXECUTE PROCEDURE fn_set_updated_at();

CREATE TRIGGER trg_admin_users_updated_at
    BEFORE UPDATE ON admin_users
    FOR EACH ROW
    EXECUTE PROCEDURE fn_set_updated_at();

-- ─── seed built-in roles (fixed UUIDs — stable across environments) ──────────
INSERT INTO admin_roles (id, name, permissions, description)
VALUES
    ('00000000-0000-0000-0000-000000000001', 'super_admin',
     '["*"]',
     'Full system access'),

    ('00000000-0000-0000-0000-000000000002', 'admin',
     '["users.*","vendors.*","products.*","orders.*","promotions.*","reports.view","settings.view","dashboard.view"]',
     'General administrator'),

    ('00000000-0000-0000-0000-000000000003', 'moderator',
     '["vendors.view","vendors.verify","products.view","products.moderate","orders.view","reports.view","dashboard.view"]',
     'Content and vendor moderation'),

    ('00000000-0000-0000-0000-000000000004', 'finance',
     '["orders.view","reports.*","payouts.*","dashboard.view"]',
     'Financial reporting and payout management'),

    ('00000000-0000-0000-0000-000000000005', 'support',
     '["users.view","orders.view","orders.update","disputes.*","reports.view","dashboard.view"]',
     'Customer support')
ON CONFLICT (id) DO NOTHING;

-- NOTE: the super_admin USER row is NOT seeded here.
-- It is created by SeedService.SeedSuperAdmin() on startup so bcrypt hashing stays in Go.
