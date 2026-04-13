-- Enable uuid-ossp extension (needed for uuid_generate_v7 polyfill).
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================
-- uuid_generate_v7 polyfill (time-ordered UUIDs)
-- ============================================================
CREATE OR REPLACE FUNCTION uuid_generate_v7()
RETURNS UUID AS $$
DECLARE
    unix_ts_ms BIGINT;
    uuid_bytes BYTEA;
BEGIN
    unix_ts_ms = (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::BIGINT;
    uuid_bytes = SET_BYTE(
        SET_BYTE(
            overlay(
                gen_random_uuid()::TEXT::BYTEA
                PLACING substring(int8send(unix_ts_ms) FROM 3)
                FROM 1 FOR 6
            ),
            6, (GET_BYTE(gen_random_uuid()::TEXT::BYTEA, 6) & 15) | 112
        ),
        8, (GET_BYTE(gen_random_uuid()::TEXT::BYTEA, 8) & 63) | 128
    );
    RETURN encode(uuid_bytes, 'hex')::UUID;
END;
$$ LANGUAGE plpgsql VOLATILE;

-- ============================================================
-- Enum types
-- ============================================================
CREATE TYPE provider_integration_type AS ENUM ('api', 'manual', 'hybrid');
CREATE TYPE shipping_service_type    AS ENUM ('regular', 'express', 'same_day', 'next_day', 'cargo', 'international');

-- ============================================================
-- 1. shipping_providers
-- ============================================================
CREATE TABLE shipping_providers (
    id               UUID         PRIMARY KEY DEFAULT uuid_generate_v7(),
    code             VARCHAR(50)  NOT NULL UNIQUE,
    name             VARCHAR(255) NOT NULL,
    logo_url         VARCHAR(500),
    description      TEXT,
    integration_type provider_integration_type NOT NULL DEFAULT 'api',
    supports_tracking   BOOLEAN NOT NULL DEFAULT TRUE,
    supports_cod        BOOLEAN NOT NULL DEFAULT FALSE,
    supports_same_day   BOOLEAN NOT NULL DEFAULT FALSE,
    supports_next_day   BOOLEAN NOT NULL DEFAULT FALSE,
    supports_regular    BOOLEAN NOT NULL DEFAULT TRUE,
    tracking_url_template VARCHAR(500),
    rating_avg       DECIMAL(3,2) NOT NULL DEFAULT 0,
    total_shipments  INTEGER      NOT NULL DEFAULT 0,
    is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX idx_shipping_providers_code     ON shipping_providers(code)      WHERE deleted_at IS NULL;
CREATE INDEX idx_shipping_providers_active   ON shipping_providers(is_active) WHERE deleted_at IS NULL;

-- ============================================================
-- 2. shipping_methods
-- ============================================================
CREATE TABLE shipping_methods (
    id                 UUID        PRIMARY KEY DEFAULT uuid_generate_v7(),
    provider_id        UUID        NOT NULL REFERENCES shipping_providers(id) ON DELETE CASCADE,
    code               VARCHAR(50) NOT NULL UNIQUE,
    name               VARCHAR(255) NOT NULL,
    description        TEXT,
    service_type       shipping_service_type NOT NULL DEFAULT 'regular',
    estimated_min_days INTEGER     NOT NULL DEFAULT 1,
    estimated_max_days INTEGER     NOT NULL DEFAULT 7,
    base_weight_kg     DECIMAL(10,3) NOT NULL DEFAULT 1,
    max_weight_kg      DECIMAL(10,3) NOT NULL DEFAULT 30,
    is_insurance_available BOOLEAN NOT NULL DEFAULT FALSE,
    is_cod_available       BOOLEAN NOT NULL DEFAULT FALSE,
    is_active              BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order             INTEGER NOT NULL DEFAULT 0,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_shipping_methods_days     CHECK (estimated_max_days >= estimated_min_days),
    CONSTRAINT chk_shipping_methods_weight   CHECK (max_weight_kg > base_weight_kg)
);

CREATE INDEX idx_shipping_methods_provider_id ON shipping_methods(provider_id);
CREATE INDEX idx_shipping_methods_active      ON shipping_methods(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_shipping_methods_sort        ON shipping_methods(provider_id, sort_order);

-- ============================================================
-- Trigger: auto-update updated_at
-- ============================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_shipping_providers_updated_at
    BEFORE UPDATE ON shipping_providers FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_shipping_methods_updated_at
    BEFORE UPDATE ON shipping_methods FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
