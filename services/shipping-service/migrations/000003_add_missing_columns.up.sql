-- ============================================================
-- 000003_add_missing_columns.up.sql
-- Adds columns present in the DB spec but absent from 000001.
-- ============================================================

-- ============================================================
-- shipping_providers — missing columns
-- ============================================================

-- API integration fields
ALTER TABLE shipping_providers
    ADD COLUMN IF NOT EXISTS api_endpoint    VARCHAR(500),
    ADD COLUMN IF NOT EXISTS api_key         VARCHAR(255),
    ADD COLUMN IF NOT EXISTS api_secret      VARCHAR(255),
    ADD COLUMN IF NOT EXISTS api_timeout_ms  INTEGER NOT NULL DEFAULT 10000,
    ADD COLUMN IF NOT EXISTS webhook_url     VARCHAR(500);

-- Capability flags
ALTER TABLE shipping_providers
    ADD COLUMN IF NOT EXISTS supports_cargo         BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS supports_international BOOLEAN NOT NULL DEFAULT FALSE;

-- Provider-specific configuration bag
ALTER TABLE shipping_providers
    ADD COLUMN IF NOT EXISTS config JSONB NOT NULL DEFAULT '{}';

-- Statistics
ALTER TABLE shipping_providers
    ADD COLUMN IF NOT EXISTS rating_count  INTEGER      NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS success_rate  DECIMAL(5,2) NOT NULL DEFAULT 0;

-- Constraints for new numeric columns
ALTER TABLE shipping_providers
    ADD CONSTRAINT chk_shipping_providers_rating_count  CHECK (rating_count  >= 0),
    ADD CONSTRAINT chk_shipping_providers_success_rate  CHECK (success_rate  >= 0 AND success_rate <= 100);

-- Additional indexes from spec
CREATE INDEX IF NOT EXISTS idx_shipping_providers_rating
    ON shipping_providers (rating_avg DESC)
    WHERE is_active = TRUE AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_shipping_providers_integration_type
    ON shipping_providers (integration_type)
    WHERE is_active = TRUE AND deleted_at IS NULL;

-- ============================================================
-- shipping_methods — missing columns
-- ============================================================

-- Delivery timing
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS cutoff_time TIME;

-- Weight / volumetric
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS volumetric_divisor DECIMAL(10,2) NOT NULL DEFAULT 6000.00;

-- Insurance pricing
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS insurance_fee_percent DECIMAL(5,2)  NOT NULL DEFAULT 0.20,
    ADD COLUMN IF NOT EXISTS min_insurance_fee     DECIMAL(15,2) NOT NULL DEFAULT 500.00;

-- COD pricing
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS cod_fee_percent DECIMAL(5,2)  NOT NULL DEFAULT 1.00,
    ADD COLUMN IF NOT EXISTS min_cod_fee     DECIMAL(15,2) NOT NULL DEFAULT 1000.00,
    ADD COLUMN IF NOT EXISTS max_cod_amount  DECIMAL(15,2) NOT NULL DEFAULT 50000000.00;

-- Pricing rules (nullable — no minimum enforced at DB level)
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS min_order_value        DECIMAL(15,2),
    ADD COLUMN IF NOT EXISTS free_shipping_threshold DECIMAL(15,2);

-- Additional fees
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS handling_fee           DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    ADD COLUMN IF NOT EXISTS fuel_surcharge_percent DECIMAL(5,2)  NOT NULL DEFAULT 0.00;

-- Dimension limits (nullable — not all methods impose them)
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS max_length_cm DECIMAL(10,2),
    ADD COLUMN IF NOT EXISTS max_width_cm  DECIMAL(10,2),
    ADD COLUMN IF NOT EXISTS max_height_cm DECIMAL(10,2);

-- Display & provider integration
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS is_featured          BOOLEAN      NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS provider_service_code VARCHAR(100);

-- Soft-delete support
ALTER TABLE shipping_methods
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

-- Additional indexes from spec
CREATE INDEX IF NOT EXISTS idx_shipping_methods_code
    ON shipping_methods (code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_shipping_methods_service_type
    ON shipping_methods (service_type)
    WHERE is_active = TRUE AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_shipping_methods_is_active
    ON shipping_methods (is_active, sort_order)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_shipping_methods_featured
    ON shipping_methods (is_featured)
    WHERE is_active = TRUE AND is_featured = TRUE AND deleted_at IS NULL;
