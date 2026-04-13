-- Drop triggers first to avoid dependency errors.
DROP TRIGGER IF EXISTS trigger_shipping_methods_updated_at  ON shipping_methods;
DROP TRIGGER IF EXISTS trigger_shipping_providers_updated_at ON shipping_providers;

DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables in reverse FK order.
DROP TABLE IF EXISTS shipping_methods;
DROP TABLE IF EXISTS shipping_providers;

-- Drop enum types.
DROP TYPE IF EXISTS shipping_service_type;
DROP TYPE IF EXISTS provider_integration_type;

DROP FUNCTION IF EXISTS uuid_generate_v7();
