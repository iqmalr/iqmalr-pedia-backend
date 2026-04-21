-- Province and city data from RajaOngkir for shipping cost calculation.

CREATE TABLE IF NOT EXISTS shipping_provinces (
    id          INT PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS shipping_cities (
    id          INT PRIMARY KEY,
    province_id INT NOT NULL REFERENCES shipping_provinces(id),
    province    VARCHAR(100) NOT NULL,
    type        VARCHAR(20)  NOT NULL,
    name        VARCHAR(100) NOT NULL,
    postal_code VARCHAR(10)  NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_shipping_cities_province_id ON shipping_cities(province_id);
CREATE INDEX idx_shipping_cities_name ON shipping_cities(name);
CREATE INDEX idx_shipping_cities_postal_code ON shipping_cities(postal_code);

-- Reuse the existing updated_at trigger function.
CREATE TRIGGER set_updated_at_shipping_provinces
    BEFORE UPDATE ON shipping_provinces
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER set_updated_at_shipping_cities
    BEFORE UPDATE ON shipping_cities
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
