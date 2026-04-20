-- ============================================================
-- 000003_add_missing_columns.down.sql
-- Reverses 000003_add_missing_columns.up.sql cleanly.
-- ============================================================

-- ============================================================
-- shipping_methods — drop indexes, then columns
-- ============================================================

DROP INDEX IF EXISTS idx_shipping_methods_featured;
DROP INDEX IF EXISTS idx_shipping_methods_is_active;
DROP INDEX IF EXISTS idx_shipping_methods_service_type;
DROP INDEX IF EXISTS idx_shipping_methods_code;

ALTER TABLE shipping_methods
    DROP COLUMN IF EXISTS deleted_at,
    DROP COLUMN IF EXISTS provider_service_code,
    DROP COLUMN IF EXISTS is_featured,
    DROP COLUMN IF EXISTS max_height_cm,
    DROP COLUMN IF EXISTS max_width_cm,
    DROP COLUMN IF EXISTS max_length_cm,
    DROP COLUMN IF EXISTS fuel_surcharge_percent,
    DROP COLUMN IF EXISTS handling_fee,
    DROP COLUMN IF EXISTS free_shipping_threshold,
    DROP COLUMN IF EXISTS min_order_value,
    DROP COLUMN IF EXISTS max_cod_amount,
    DROP COLUMN IF EXISTS min_cod_fee,
    DROP COLUMN IF EXISTS cod_fee_percent,
    DROP COLUMN IF EXISTS min_insurance_fee,
    DROP COLUMN IF EXISTS insurance_fee_percent,
    DROP COLUMN IF EXISTS volumetric_divisor,
    DROP COLUMN IF EXISTS cutoff_time;

-- ============================================================
-- shipping_providers — drop constraints, indexes, then columns
-- ============================================================

DROP INDEX IF EXISTS idx_shipping_providers_integration_type;
DROP INDEX IF EXISTS idx_shipping_providers_rating;

ALTER TABLE shipping_providers
    DROP CONSTRAINT IF EXISTS chk_shipping_providers_success_rate,
    DROP CONSTRAINT IF EXISTS chk_shipping_providers_rating_count;

ALTER TABLE shipping_providers
    DROP COLUMN IF EXISTS success_rate,
    DROP COLUMN IF EXISTS rating_count,
    DROP COLUMN IF EXISTS config,
    DROP COLUMN IF EXISTS supports_international,
    DROP COLUMN IF EXISTS supports_cargo,
    DROP COLUMN IF EXISTS webhook_url,
    DROP COLUMN IF EXISTS api_timeout_ms,
    DROP COLUMN IF EXISTS api_secret,
    DROP COLUMN IF EXISTS api_key,
    DROP COLUMN IF EXISTS api_endpoint;
