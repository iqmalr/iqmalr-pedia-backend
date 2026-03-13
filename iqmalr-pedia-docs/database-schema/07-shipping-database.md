# IqmalrPedia - Shipping Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `shipping_db` |
| Service | Shipping Service |
| Port | 5432 |
| Purpose | Shipping methods, zones, rates, tracking |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `shipping_providers` | Courier provider companies (JNE, J&T, SiCepat, etc.) |
| `shipping_methods` | Shipping methods (Reguler, Express, Same Day, etc.) |
| `shipping_zones` | Shipping zones (area coverage) |
| `shipping_rates` | Shipping rates per zone and weight |
| `shipments` | Shipment records per order |
| `shipment_trackings` | Shipment tracking history |

---

## 📊 Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              shipping_db ERD                                          │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                      │
│  ┌────────────────────────────────────────────┐                                      │
│  │            shipping_providers               │                                      │
│  ├────────────────────────────────────────────┤                                      │
│  │ PK  id                   UUID               │                                      │
│  │     code                 VARCHAR(50) UNIQUE │                                      │
│  │     name                 VARCHAR(255)        │                                      │
│  │     logo_url             VARCHAR(500)        │                                      │
│  │     description          TEXT                │                                      │
│  │     api_endpoint         VARCHAR(500)        │                                      │
│  │     api_key              VARCHAR(255)        │                                      │
│  │     api_secret           VARCHAR(255)        │                                      │
│  │     webhook_url          VARCHAR(500)        │                                      │
│  │     is_active            BOOLEAN             │                                      │
│  │     supports_cod         BOOLEAN             │                                      │
│  │     supports_tracking     BOOLEAN            │                                      │
│  │     tracking_url_template VARCHAR(500)       │                                      │
│  │     rating_avg           DECIMAL(3,2)        │                                      │
│  │     total_shipments      INTEGER             │                                      │
│  │     created_at           TIMESTAMPTZ         │                                      │
│  │     updated_at           TIMESTAMPTZ         │                                      │
│  └─────────────────┬──────────────────────────┘                                      │
│                    │                                                                 │
│                    │ 1:N                                                             │
│                    ▼                                                                 │
│  ┌────────────────────────────────────────────┐     ┌──────────────────────────────┐ │
│  │            shipping_methods                 │     │       shipping_zones         │ │
│  ├────────────────────────────────────────────┤     ├──────────────────────────────┤ │
│  │ PK  id                   UUID               │     │ PK  id              UUID      │ │
│  │ FK  provider_id          UUID               │     │     code            VARCHAR() │ │
│  │     code                 VARCHAR(50) UNIQUE │     │     name            VARCHAR() │ │
│  │     name                 VARCHAR(255)        │     │     description     TEXT      │ │
│  │     description          TEXT                │     │     countries      JSONB      │ │
│  │     service_type         ENUM                │     │     provinces      JSONB      │ │
│  │     estimated_min_days    INTEGER            │     │     cities         JSONB      │ │
│  │     estimated_max_days    INTEGER            │     │     districts      JSONB      │ │
│  │     base_weight_kg       DECIMAL(10,3)      │     │     postal_codes   JSONB      │ │
│  │     max_weight_kg        DECIMAL(10,3)      │     │     is_active       BOOLEAN   │ │
│  │     is_insurance_available BOOLEAN           │     │     created_at      TIMESTAMPTZ│ │
│  │     is_cod_available      BOOLEAN            │     │     updated_at      TIMESTAMPTZ│ │
│  │     min_order_value      DECIMAL(15,2)      │     └──────────────┬───────────────┘ │
│  │     is_active            BOOLEAN             │                    │               │
│  │     sort_order           INTEGER             │                    │               │
│  │     created_at           TIMESTAMPTZ         │                    │               │
│  │     updated_at           TIMESTAMPTZ         │                    │               │
│  └─────────────────┬──────────────────────────┘                    │               │
│                    │                                              │               │
│                    │ 1:N                                          │               │
│                    ▼                                              │               │
│  ┌────────────────────────────────────────────────────────────────┴─────────────┐ │
│  │                              shipping_rates                                    │ │
│  ├────────────────────────────────────────────────────────────────────────────────┤ │
│  │ PK  id                  UUID                                                   │ │
│  │ FK  method_id           UUID                                                   │ │
│  │ FK  zone_id             UUID                                                   │ │
│  │     min_weight_kg       DECIMAL(10,3)                                          │ │
│  │     max_weight_kg       DECIMAL(10,3)                                          │ │
│  │     base_rate           DECIMAL(15,2)                                          │ │
│  │     per_kg_rate         DECIMAL(15,2)                                          │ │
│  │     min_rate            DECIMAL(15,2)                                          │ │
│  │     max_rate            DECIMAL(15,2)                                          │ │
│  │     estimated_days_min   INTEGER                                                │ │
│  │     estimated_days_max   INTEGER                                                │ │
│  │     is_active           BOOLEAN                                                │ │
│  │     created_at          TIMESTAMPTZ                                            │ │
│  │     updated_at          TIMESTAMPTZ                                            │ │
│  └────────────────────────────────────────────────────────────────────────────────┘ │
│                                                                                      │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │                                 shipments                                    │    │
│  ├─────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                               │    │
│  │ FK  order_id              UUID (ref transaction_db.orders)                   │    │
│  │ FK  method_id             UUID                                               │    │
│  │ FK  provider_id           UUID                                               │    │
│  │     tracking_number       VARCHAR(100) UNIQUE                                │    │
│  │     awb_number            VARCHAR(100)                                       │    │
│  │     status                ENUM                                               │    │
│  │     sender_name           VARCHAR(255)                                       │    │
│  │     sender_phone          VARCHAR(20)                                        │    │
│  │     sender_address        TEXT                                               │    │
│  │     sender_city           VARCHAR(100)                                       │    │
│  │     sender_province       VARCHAR(100)                                       │    │
│  │     sender_postal_code    VARCHAR(10)                                        │    │
│  │     recipient_name        VARCHAR(255)                                       │    │
│  │     recipient_phone       VARCHAR(20)                                        │    │
│  │     recipient_address     TEXT                                               │    │
│  │     recipient_city        VARCHAR(100)                                       │    │
│  │     recipient_province    VARCHAR(100)                                       │    │
│  │     recipient_postal_code VARCHAR(10)                                        │    │
│  │     weight_kg             DECIMAL(10,3)                                      │    │
│  │     volumetric_weight_kg  DECIMAL(10,3)                                      │    │
│  │     length_cm             DECIMAL(10,2)                                      │    │
│  │     width_cm              DECIMAL(10,2)                                      │    │
│  │     height_cm             DECIMAL(10,2)                                      │    │
│  │     shipping_cost         DECIMAL(15,2)                                      │    │
│  │     insurance_cost        DECIMAL(15,2)                                      │    │
│  │     insurance_value       DECIMAL(15,2)                                      │    │
│  │     cod_amount            DECIMAL(15,2)                                      │    │
│  │     notes                 TEXT                                               │    │
│  │     estimated_delivery    DATE                                               │    │
│  │     shipped_at            TIMESTAMPTZ                                        │    │
│  │     delivered_at          TIMESTAMPTZ                                        │    │
│  │     created_at            TIMESTAMPTZ                                        │    │
│  │     updated_at            TIMESTAMPTZ                                        │    │
│  └───────────────────────────────────┬───────────────────────────────────────────┘    │
│                                      │                                               │
│                                      │ 1:N                                           │
│                                      ▼                                               │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │                            shipment_trackings                                │    │
│  ├─────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                 UUID                                                  │    │
│  │ FK  shipment_id        UUID                                                  │    │
│  │     tracking_status    ENUM                                                  │    │
│  │     status_code        VARCHAR(50)                                           │    │
│  │     description        TEXT                                                  │    │
│  │     location           VARCHAR(255)                                          │    │
│  │     city               VARCHAR(100)                                          │    │
│  │     province           VARCHAR(100)                                          │    │
│  │     tracked_at         TIMESTAMPTZ                                           │    │
│  │     created_at         TIMESTAMPTZ                                           │    │
│  └─────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                      │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. shipping_providers

Courier provider companies (JNE, J&T, SiCepat, etc.).

```sql
-- Create enum for provider integration type
CREATE TYPE provider_integration_type AS ENUM ('api', 'manual', 'hybrid');

-- Create shipping_providers table
CREATE TABLE shipping_providers (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Provider Info
    code VARCHAR(50) NOT NULL UNIQUE,           -- jne, jnt, sicepat, pos, tiki, anteraja, ninja, etc.
    name VARCHAR(255) NOT NULL,                 -- JNE Express, J&T Express, SiCepat Express
    logo_url VARCHAR(500),
    description TEXT,
    
    -- API Integration
    integration_type provider_integration_type NOT NULL DEFAULT 'api',
    api_endpoint VARCHAR(500),                   -- API base URL
    api_key VARCHAR(255),                        -- Encrypted API key
    api_secret VARCHAR(255),                     -- Encrypted API secret
    api_timeout_ms INTEGER NOT NULL DEFAULT 10000,
    webhook_url VARCHAR(500),                    -- For receiving updates from provider
    
    -- Tracking
    tracking_url_template VARCHAR(500),          -- https://track.jne.co.id/{tracking_number}
    supports_tracking BOOLEAN NOT NULL DEFAULT TRUE,
    supports_cod BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Capabilities
    supports_same_day BOOLEAN NOT NULL DEFAULT FALSE,
    supports_next_day BOOLEAN NOT NULL DEFAULT FALSE,
    supports_regular BOOLEAN NOT NULL DEFAULT TRUE,
    supports_cargo BOOLEAN NOT NULL DEFAULT FALSE,
    supports_international BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Additional Config
    config JSONB DEFAULT '{}',                   -- Provider-specific configuration
    
    -- Statistics
    rating_avg DECIMAL(3, 2) NOT NULL DEFAULT 0,
    rating_count INTEGER NOT NULL DEFAULT 0,
    total_shipments INTEGER NOT NULL DEFAULT 0,
    success_rate DECIMAL(5, 2) NOT NULL DEFAULT 0,  -- Percentage
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_shipping_providers_code CHECK (code ~ '^[a-z0-9_]+$'),
    CONSTRAINT chk_shipping_providers_rating CHECK (rating_avg >= 0 AND rating_avg <= 5),
    CONSTRAINT chk_shipping_providers_success_rate CHECK (success_rate >= 0 AND success_rate <= 100)
);

-- Comments
COMMENT ON TABLE shipping_providers IS 'Courier provider companies (JNE, J&T, SiCepat, etc.)';
COMMENT ON COLUMN shipping_providers.code IS 'Unique provider code (jne, jnt, sicepat, pos, tiki)';
COMMENT ON COLUMN shipping_providers.integration_type IS 'Integration type: api (full integration), manual (no integration), hybrid';
COMMENT ON COLUMN shipping_providers.tracking_url_template IS 'URL template with {tracking_number} placeholder';
COMMENT ON COLUMN shipping_providers.config IS 'JSON object with provider-specific configuration (pickup schedules, etc.)';
COMMENT ON COLUMN shipping_providers.supports_cod IS 'Whether provider supports Cash on Delivery';

-- Indexes
CREATE INDEX idx_shipping_providers_code ON shipping_providers(code) WHERE deleted_at IS NULL;
CREATE INDEX idx_shipping_providers_is_active ON shipping_providers(is_active) WHERE deleted_at IS NULL;
CREATE INDEX idx_shipping_providers_rating ON shipping_providers(rating_avg DESC) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_shipping_providers_integration_type ON shipping_providers(integration_type) WHERE is_active = TRUE AND deleted_at IS NULL;
```

### 2. shipping_methods

Shipping methods (Reguler, Express, Same Day, etc.).

```sql
-- Create enum for service type
CREATE TYPE shipping_service_type AS ENUM (
    'regular',       -- Regular shipping (2-7 days)
    'express',       -- Express shipping (1-3 days)
    'same_day',      -- Same day delivery
    'next_day',      -- Next day delivery
    'cargo',         -- Cargo for heavy items
    'international'  -- International shipping
);

-- Create shipping_methods table
CREATE TABLE shipping_methods (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    provider_id UUID NOT NULL,  -- Reference ke shipping_providers.id
    
    -- Method Info
    code VARCHAR(50) NOT NULL UNIQUE,           -- jne-reg, jne-yes, jnt-ez, sicepat-reg, sicepat-best
    name VARCHAR(255) NOT NULL,                 -- JNE Reguler, JNE YES, J&T EZ
    description TEXT,
    
    -- Service Type
    service_type shipping_service_type NOT NULL DEFAULT 'regular',
    
    -- Delivery Estimates
    estimated_min_days INTEGER NOT NULL DEFAULT 1,
    estimated_max_days INTEGER NOT NULL DEFAULT 7,
    cutoff_time TIME,                           -- Order before this time for same-day pickup
    
    -- Weight Configuration
    base_weight_kg DECIMAL(10, 3) NOT NULL DEFAULT 1.000,
    max_weight_kg DECIMAL(10, 3) NOT NULL DEFAULT 30.000,
    volumetric_divisor DECIMAL(10, 2) NOT NULL DEFAULT 6000.00,  -- For volumetric weight calculation
    
    -- Insurance
    is_insurance_available BOOLEAN NOT NULL DEFAULT TRUE,
    insurance_fee_percent DECIMAL(5, 2) NOT NULL DEFAULT 0.20,  -- 0.2% of item value
    min_insurance_fee DECIMAL(15, 2) NOT NULL DEFAULT 500.00,
    
    -- COD
    is_cod_available BOOLEAN NOT NULL DEFAULT FALSE,
    cod_fee_percent DECIMAL(5, 2) NOT NULL DEFAULT 1.00,  -- 1% of COD amount
    min_cod_fee DECIMAL(15, 2) NOT NULL DEFAULT 1000.00,
    max_cod_amount DECIMAL(15, 2) NOT NULL DEFAULT 50000000.00,  -- 50 million
    
    -- Pricing Rules
    min_order_value DECIMAL(15, 2),             -- Minimum order value for this method
    free_shipping_threshold DECIMAL(15, 2),     -- Free shipping if order >= this value
    
    -- Additional Fees
    handling_fee DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    fuel_surcharge_percent DECIMAL(5, 2) NOT NULL DEFAULT 0.00,
    
    -- Dimensions
    max_length_cm DECIMAL(10, 2),
    max_width_cm DECIMAL(10, 2),
    max_height_cm DECIMAL(10, 2),
    
    -- Status & Display
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    
    -- Provider's Internal Code (for API integration)
    provider_service_code VARCHAR(100),         -- Code used by provider's API
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_shipping_methods_code CHECK (code ~ '^[a-z0-9_-]+$'),
    CONSTRAINT chk_shipping_methods_estimated_days CHECK (estimated_min_days <= estimated_max_days),
    CONSTRAINT chk_shipping_methods_weight CHECK (base_weight_kg > 0 AND max_weight_kg > base_weight_kg)
);

-- Comments
COMMENT ON TABLE shipping_methods IS 'Shipping methods (Reguler, Express, Same Day, etc.)';
COMMENT ON COLUMN shipping_methods.code IS 'Unique method code (jne-reg, jne-yes, jnt-ez)';
COMMENT ON COLUMN shipping_methods.service_type IS 'Service type: regular, express, same_day, next_day, cargo, international';
COMMENT ON COLUMN shipping_methods.volumetric_divisor IS 'Divisor for volumetric weight calculation (L x W x H) / divisor';
COMMENT ON COLUMN shipping_methods.cutoff_time IS 'Order before this time for same-day pickup (e.g., 14:00:00)';
COMMENT ON COLUMN shipping_methods.provider_service_code IS 'Internal code used by provider API for this service';

-- Indexes
CREATE INDEX idx_shipping_methods_provider_id ON shipping_methods(provider_id);
CREATE INDEX idx_shipping_methods_code ON shipping_methods(code) WHERE deleted_at IS NULL;
CREATE INDEX idx_shipping_methods_service_type ON shipping_methods(service_type) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_shipping_methods_is_active ON shipping_methods(is_active, sort_order) WHERE deleted_at IS NULL;
CREATE INDEX idx_shipping_methods_featured ON shipping_methods(is_featured) WHERE is_active = TRUE AND is_featured = TRUE AND deleted_at IS NULL;
```

### 3. shipping_zones

Shipping zones (area coverage).

```sql
-- Create enum for zone type
CREATE TYPE shipping_zone_type AS ENUM (
    'domestic',      -- Domestic zones
    'international', -- International zones
    'special'        -- Special zones (remote areas, etc.)
);

-- Create shipping_zones table
CREATE TABLE shipping_zones (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Zone Info
    code VARCHAR(50) NOT NULL UNIQUE,           -- JABODETABEK, SUMATERA, KALIMANTAN, etc.
    name VARCHAR(255) NOT NULL,                 -- Jabodetabek, Sumatera, Kalimantan
    description TEXT,
    
    -- Zone Type
    zone_type shipping_zone_type NOT NULL DEFAULT 'domestic',
    
    -- Coverage - Geographic Areas
    countries JSONB DEFAULT '[]',               -- ["ID"]
    provinces JSONB DEFAULT '[]',               -- ["DKI Jakarta", "Jawa Barat"]
    cities JSONB DEFAULT '[]',                  -- ["Jakarta Selatan", "Bogor"]
    districts JSONB DEFAULT '[]',               -- ["Kebayoran Baru", "Bogor Selatan"]
    postal_codes JSONB DEFAULT '[]',            -- ["12190", "16115"] or ranges ["12xxx", "16xxx"]
    
    -- Exclusions
    excluded_postal_codes JSONB DEFAULT '[]',   -- Postal codes to exclude from this zone
    
    -- Country Code (for international zones)
    country_code VARCHAR(3),                    -- ISO 3166-1 alpha-3 code (IDN, SGP, MYS)
    
    -- Zone Grouping
    parent_zone_id UUID,                        -- For hierarchical zones
    zone_group VARCHAR(100),                    -- For grouping zones (e.g., "Jawa", "Luar Jawa")
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_remote BOOLEAN NOT NULL DEFAULT FALSE,   -- Remote area flag (may have additional surcharge)
    remote_surcharge DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_shipping_zones_code CHECK (code ~ '^[A-Z0-9_]+$'),
    CONSTRAINT chk_shipping_zones_remote_surcharge CHECK (remote_surcharge >= 0),
    CONSTRAINT fk_shipping_zones_parent FOREIGN KEY (parent_zone_id) REFERENCES shipping_zones(id) ON DELETE SET NULL
);

-- Comments
COMMENT ON TABLE shipping_zones IS 'Shipping zones (area coverage)';
COMMENT ON COLUMN shipping_zones.code IS 'Unique zone code (JABODETABEK, SUMATERA, KALIMANTAN)';
COMMENT ON COLUMN shipping_zones.zone_type IS 'Zone type: domestic, international, special';
COMMENT ON COLUMN shipping_zones.provinces IS 'JSON array of province names covered by this zone';
COMMENT ON COLUMN shipping_zones.cities IS 'JSON array of city names covered by this zone';
COMMENT ON COLUMN shipping_zones.districts IS 'JSON array of district names covered by this zone';
COMMENT ON COLUMN shipping_zones.postal_codes IS 'JSON array of postal codes or patterns covered by this zone';
COMMENT ON COLUMN shipping_zones.is_remote IS 'Flag for remote areas that may have additional surcharge';

-- Indexes
CREATE INDEX idx_shipping_zones_code ON shipping_zones(code) WHERE deleted_at IS NULL;
CREATE INDEX idx_shipping_zones_zone_type ON shipping_zones(zone_type) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_shipping_zones_zone_group ON shipping_zones(zone_group) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_shipping_zones_parent_zone_id ON shipping_zones(parent_zone_id);
CREATE INDEX idx_shipping_zones_is_remote ON shipping_zones(is_remote) WHERE is_remote = TRUE AND is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_shipping_zones_provinces ON shipping_zones USING gin(provinces);
CREATE INDEX idx_shipping_zones_cities ON shipping_zones USING gin(cities);
CREATE INDEX idx_shipping_zones_postal_codes ON shipping_zones USING gin(postal_codes);
```

### 4. shipping_rates

Shipping rates per zone and weight.

```sql
-- Create shipping_rates table
CREATE TABLE shipping_rates (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys
    method_id UUID NOT NULL,  -- Reference ke shipping_methods.id
    zone_id UUID NOT NULL,    -- Reference ke shipping_zones.id
    
    -- Weight Range
    min_weight_kg DECIMAL(10, 3) NOT NULL DEFAULT 0.000,
    max_weight_kg DECIMAL(10, 3) NOT NULL DEFAULT 1.000,
    
    -- Pricing
    base_rate DECIMAL(15, 2) NOT NULL,          -- Rate for base weight
    per_kg_rate DECIMAL(15, 2) NOT NULL DEFAULT 0.00,  -- Additional rate per kg over base
    
    -- Rate Limits
    min_rate DECIMAL(15, 2),                    -- Minimum rate
    max_rate DECIMAL(15, 2),                    -- Maximum rate
    
    -- Delivery Estimates Override
    estimated_days_min INTEGER,                 -- Override from method
    estimated_days_max INTEGER,                 -- Override from method
    
    -- COD Configuration Override
    cod_fee DECIMAL(15, 2) DEFAULT 0.00,       -- Fixed COD fee for this rate
    
    -- Remote Area Surcharge
    remote_surcharge DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    
    -- Validity Period
    valid_from DATE,
    valid_until DATE,
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Priority (for overlapping rates)
    priority INTEGER NOT NULL DEFAULT 0,        -- Higher priority wins
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_shipping_rates_weight CHECK (min_weight_kg >= 0 AND max_weight_kg > min_weight_kg),
    CONSTRAINT chk_shipping_rates_rate CHECK (base_rate >= 0 AND per_kg_rate >= 0),
    CONSTRAINT chk_shipping_rates_validity CHECK (valid_from IS NULL OR valid_until IS NULL OR valid_from <= valid_until),
    CONSTRAINT uq_shipping_rates_method_zone_weight UNIQUE (method_id, zone_id, min_weight_kg, max_weight_kg)
);

-- Comments
COMMENT ON TABLE shipping_rates IS 'Shipping rates per zone and weight';
COMMENT ON COLUMN shipping_rates.base_rate IS 'Rate for base weight range';
COMMENT ON COLUMN shipping_rates.per_kg_rate IS 'Additional rate per kg over base weight';
COMMENT ON COLUMN shipping_rates.min_rate IS 'Minimum rate (if applicable)';
COMMENT ON COLUMN shipping_rates.max_rate IS 'Maximum rate (if applicable)';
COMMENT ON COLUMN shipping_rates.estimated_days_min IS 'Override delivery estimate from method';
COMMENT ON COLUMN shipping_rates.priority IS 'Higher priority wins when rates overlap';

-- Indexes
CREATE INDEX idx_shipping_rates_method_id ON shipping_rates(method_id);
CREATE INDEX idx_shipping_rates_zone_id ON shipping_rates(zone_id);
CREATE INDEX idx_shipping_rates_method_zone ON shipping_rates(method_id, zone_id) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_shipping_rates_weight ON shipping_rates(min_weight_kg, max_weight_kg) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_shipping_rates_validity ON shipping_rates(valid_from, valid_until) WHERE is_active = TRUE AND deleted_at IS NULL;
```

### 5. shipments

Shipment records per order.

```sql
-- Create enum for shipment status
CREATE TYPE shipment_status AS ENUM (
    'pending',           -- Shipment created, awaiting pickup
    'processing',        -- Being processed by vendor
    'ready_to_ship',     -- Ready for pickup by courier
    'picked_up',         -- Picked up by courier
    'in_transit',        -- In transit to destination
    'out_for_delivery',  -- Out for delivery to recipient
    'delivered',         -- Successfully delivered
    'failed_delivery',   -- Delivery attempt failed
    'returned',          -- Returned to sender
    'cancelled',         -- Shipment cancelled
    'on_hold',           -- On hold (customs, etc.)
    'lost',              -- Package lost
    'damaged'            -- Package damaged
);

-- Create shipments table
CREATE TABLE shipments (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- References (cross-service, no FK constraint)
    order_id UUID NOT NULL UNIQUE,              -- Reference ke transaction_db.orders.id
    vendor_id UUID,                             -- Reference ke vendor_db.vendor_stores.id
    user_id UUID,                               -- Reference ke auth_db.users.id (buyer)
    
    -- Shipping Method & Provider
    method_id UUID NOT NULL,                    -- Reference ke shipping_methods.id
    provider_id UUID NOT NULL,                  -- Reference ke shipping_providers.id
    rate_id UUID,                               -- Reference ke shipping_rates.id (used rate)
    
    -- Tracking
    tracking_number VARCHAR(100) UNIQUE,        -- Tracking number from provider
    awb_number VARCHAR(100),                    -- Air Waybill number
    external_id VARCHAR(100),                   -- ID from provider's system
    
    -- Status
    status shipment_status NOT NULL DEFAULT 'pending',
    status_message TEXT,                        -- Additional status message
    
    -- Sender Info (Vendor/Store)
    sender_name VARCHAR(255) NOT NULL,
    sender_phone VARCHAR(20) NOT NULL,
    sender_email VARCHAR(255),
    sender_address TEXT NOT NULL,
    sender_district VARCHAR(100),
    sender_city VARCHAR(100) NOT NULL,
    sender_province VARCHAR(100) NOT NULL,
    sender_postal_code VARCHAR(10) NOT NULL,
    sender_country VARCHAR(100) NOT NULL DEFAULT 'Indonesia',
    
    -- Recipient Info (Buyer)
    recipient_name VARCHAR(255) NOT NULL,
    recipient_phone VARCHAR(20) NOT NULL,
    recipient_email VARCHAR(255),
    recipient_address TEXT NOT NULL,
    recipient_district VARCHAR(100),
    recipient_city VARCHAR(100) NOT NULL,
    recipient_province VARCHAR(100) NOT NULL,
    recipient_postal_code VARCHAR(10) NOT NULL,
    recipient_country VARCHAR(100) NOT NULL DEFAULT 'Indonesia',
    
    -- Package Details
    weight_kg DECIMAL(10, 3) NOT NULL,
    volumetric_weight_kg DECIMAL(10, 3),
    length_cm DECIMAL(10, 2),
    width_cm DECIMAL(10, 2),
    height_cm DECIMAL(10, 2),
    
    -- Items Summary
    total_items INTEGER NOT NULL DEFAULT 1,
    items_description TEXT,                     -- Description of shipped items
    declared_value DECIMAL(15, 2),              -- Declared value for insurance
    
    -- Costs
    shipping_cost DECIMAL(15, 2) NOT NULL,      -- Shipping fee paid by customer
    base_shipping_cost DECIMAL(15, 2),          -- Base cost from provider
    insurance_cost DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    insurance_value DECIMAL(15, 2),             -- Insured amount
    handling_fee DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    fuel_surcharge DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    remote_surcharge DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    discount_amount DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    
    -- COD
    is_cod BOOLEAN NOT NULL DEFAULT FALSE,
    cod_amount DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    cod_fee DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    
    -- Delivery
    estimated_delivery_min DATE,
    estimated_delivery_max DATE,
    actual_delivery_date DATE,
    
    -- Pickup
    pickup_date DATE,
    pickup_time TIME,
    pickup_code VARCHAR(50),                    -- Code for pickup point (if applicable)
    
    -- Signature
    received_by VARCHAR(255),                   -- Who received the package
    signature_url VARCHAR(500),                 -- URL to signature image
    pod_photo_url VARCHAR(500),                 -- Proof of delivery photo
    
    -- Notes
    notes TEXT,                                 -- Delivery instructions
    internal_notes TEXT,                        -- Internal notes (not visible to customer)
    
    -- Timestamps
    shipped_at TIMESTAMPTZ,                     -- When handed to courier
    delivered_at TIMESTAMPTZ,                   -- When delivered
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_shipments_weight CHECK (weight_kg > 0),
    CONSTRAINT chk_shipments_dimensions CHECK (
        (length_cm IS NULL AND width_cm IS NULL AND height_cm IS NULL) OR
        (length_cm IS NOT NULL AND width_cm IS NOT NULL AND height_cm IS NOT NULL)
    ),
    CONSTRAINT chk_shipments_cod CHECK (is_cod = FALSE OR cod_amount > 0)
);

-- Comments
COMMENT ON TABLE shipments IS 'Shipment records per order';
COMMENT ON COLUMN shipments.order_id IS 'Reference ke transaction_db.orders.id';
COMMENT ON COLUMN shipments.tracking_number IS 'Tracking number from provider (unique)';
COMMENT ON COLUMN shipments.awb_number IS 'Air Waybill number from provider';
COMMENT ON COLUMN shipments.status IS 'Shipment status: pending, processing, picked_up, in_transit, delivered, etc.';
COMMENT ON COLUMN shipments.volumetric_weight_kg IS 'Volumetric weight calculated from dimensions (L x W x H / divisor)';
COMMENT ON COLUMN shipments.declared_value IS 'Declared value for insurance purposes';
COMMENT ON COLUMN shipments.pod_photo_url IS 'Proof of delivery photo URL';

-- Indexes
CREATE INDEX idx_shipments_order_id ON shipments(order_id);
CREATE INDEX idx_shipments_vendor_id ON shipments(vendor_id);
CREATE INDEX idx_shipments_user_id ON shipments(user_id);
CREATE INDEX idx_shipments_tracking_number ON shipments(tracking_number);
CREATE INDEX idx_shipments_method_id ON shipments(method_id);
CREATE INDEX idx_shipments_provider_id ON shipments(provider_id);
CREATE INDEX idx_shipments_status ON shipments(status);
CREATE INDEX idx_shipments_created_at ON shipments(created_at DESC);
CREATE INDEX idx_shipments_delivered_at ON shipments(delivered_at DESC) WHERE delivered_at IS NOT NULL;
CREATE INDEX idx_shipments_recipient_city ON shipments(recipient_city);
CREATE INDEX idx_shipments_recipient_province ON shipments(recipient_province);
CREATE INDEX idx_shipments_sender_city ON shipments(sender_city);
CREATE INDEX idx_shipments_external_id ON shipments(external_id) WHERE external_id IS NOT NULL;
```

### 6. shipment_trackings

Shipment tracking history.

```sql
-- Create enum for tracking status
CREATE TYPE tracking_status AS ENUM (
    'created',           -- Shipment created
    'processing',        -- Processing at warehouse
    'ready_to_pickup',   -- Ready for pickup
    'picked_up',         -- Picked up by courier
    'received_at_hub',   -- Received at sorting hub
    'in_transit',        -- In transit
    'arrived_at_hub',    -- Arrived at hub
    'departed_from_hub', -- Departed from hub
    'out_for_delivery',  -- Out for delivery
    'delivery_attempt',  -- Delivery attempt
    'delivered',         -- Delivered successfully
    'failed_delivery',   -- Failed delivery
    'returned',          -- Returned
    'exception',         -- Exception occurred
    'customs_clearance', -- In customs
    'on_hold'            -- On hold
);

-- Create shipment_trackings table
CREATE TABLE shipment_trackings (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    shipment_id UUID NOT NULL,  -- Reference ke shipments.id
    
    -- Status
    tracking_status tracking_status NOT NULL,
    status_code VARCHAR(50),                    -- Provider-specific status code
    
    -- Description
    description TEXT NOT NULL,
    
    -- Location
    location VARCHAR(255),                      -- Location name
    city VARCHAR(100),
    province VARCHAR(100),
    country VARCHAR(100) DEFAULT 'Indonesia',
    postal_code VARCHAR(10),
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    
    -- Actor
    actor_name VARCHAR(255),                    -- Person who performed the action
    actor_phone VARCHAR(20),
    
    -- Additional Info
    notes TEXT,
    metadata JSONB DEFAULT '{}',                -- Additional tracking data from provider
    
    -- Timestamp
    tracked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT fk_shipment_trackings_shipment FOREIGN KEY (shipment_id) REFERENCES shipments(id) ON DELETE CASCADE
);

-- Comments
COMMENT ON TABLE shipment_trackings IS 'Shipment tracking history';
COMMENT ON COLUMN shipment_trackings.tracking_status IS 'Tracking status: created, picked_up, in_transit, delivered, etc.';
COMMENT ON COLUMN shipment_trackings.status_code IS 'Provider-specific status code for reference';
COMMENT ON COLUMN shipment_trackings.description IS 'Human-readable description of tracking event';
COMMENT ON COLUMN shipment_trackings.metadata IS 'Additional tracking data from provider (raw data)';
COMMENT ON COLUMN shipment_trackings.tracked_at IS 'When this tracking event occurred';

-- Indexes
CREATE INDEX idx_shipment_trackings_shipment_id ON shipment_trackings(shipment_id);
CREATE INDEX idx_shipment_trackings_tracking_status ON shipment_trackings(tracking_status);
CREATE INDEX idx_shipment_trackings_tracked_at ON shipment_trackings(tracked_at DESC);
CREATE INDEX idx_shipment_trackings_city ON shipment_trackings(city);
CREATE INDEX idx_shipment_trackings_shipment_tracked ON shipment_trackings(shipment_id, tracked_at DESC);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
-- Reuse existing function from other databases
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply triggers
CREATE TRIGGER trigger_shipping_providers_updated_at
    BEFORE UPDATE ON shipping_providers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_shipping_methods_updated_at
    BEFORE UPDATE ON shipping_methods
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_shipping_zones_updated_at
    BEFORE UPDATE ON shipping_zones
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_shipping_rates_updated_at
    BEFORE UPDATE ON shipping_rates
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_shipments_updated_at
    BEFORE UPDATE ON shipments
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Update Provider Statistics

```sql
CREATE OR REPLACE FUNCTION update_provider_stats()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE shipping_providers
        SET total_shipments = total_shipments + 1,
            updated_at = NOW()
        WHERE id = NEW.provider_id;
    END IF;
    
    IF TG_OP = 'UPDATE' AND OLD.status != NEW.status THEN
        -- Update success rate when delivered
        IF NEW.status = 'delivered' THEN
            UPDATE shipping_providers
            SET success_rate = (
                SELECT COUNT(*) FILTER (WHERE status = 'delivered') * 100.0 / COUNT(*)
                FROM shipments
                WHERE provider_id = NEW.provider_id AND status IN ('delivered', 'failed_delivery', 'returned', 'lost')
            ),
            updated_at = NOW()
            WHERE id = NEW.provider_id;
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_provider_stats
    AFTER INSERT OR UPDATE ON shipments
    FOR EACH ROW
    EXECUTE FUNCTION update_provider_stats();
```

### 3. Auto-create Initial Tracking

```sql
CREATE OR REPLACE FUNCTION create_initial_tracking()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO shipment_trackings (
        shipment_id,
        tracking_status,
        status_code,
        description,
        location,
        city,
        province,
        tracked_at
    ) VALUES (
        NEW.id,
        'created',
        'CREATED',
        'Shipment created, awaiting pickup',
        NEW.sender_address,
        NEW.sender_city,
        NEW.sender_province,
        NOW()
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_create_initial_tracking
    AFTER INSERT ON shipments
    FOR EACH ROW
    EXECUTE FUNCTION create_initial_tracking();
```

### 4. Update Shipment Status from Tracking

```sql
CREATE OR REPLACE FUNCTION update_shipment_status_from_tracking()
RETURNS TRIGGER AS $$
DECLARE
    status_mapping mapping_type;
BEGIN
    -- Map tracking status to shipment status
    NEW.tracking_status := NEW.tracking_status;
    
    -- Update shipment status based on tracking
    UPDATE shipments SET
        status = CASE NEW.tracking_status
            WHEN 'picked_up' THEN 'picked_up'::shipment_status
            WHEN 'in_transit' THEN 'in_transit'::shipment_status
            WHEN 'out_for_delivery' THEN 'out_for_delivery'::shipment_status
            WHEN 'delivered' THEN 'delivered'::shipment_status
            WHEN 'failed_delivery' THEN 'failed_delivery'::shipment_status
            WHEN 'returned' THEN 'returned'::shipment_status
            WHEN 'on_hold' THEN 'on_hold'::shipment_status
            ELSE status
        END,
        delivered_at = CASE 
            WHEN NEW.tracking_status = 'delivered' THEN NEW.tracked_at
            ELSE delivered_at
        END,
        updated_at = NOW()
    WHERE id = NEW.shipment_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_shipment_status_from_tracking
    AFTER INSERT ON shipment_trackings
    FOR EACH ROW
    EXECUTE FUNCTION update_shipment_status_from_tracking();
```

### 5. Calculate Volumetric Weight

```sql
CREATE OR REPLACE FUNCTION calculate_volumetric_weight()
RETURNS TRIGGER AS $$
DECLARE
    divisor DECIMAL(10, 2);
BEGIN
    -- Get volumetric divisor from shipping method
    IF NEW.method_id IS NOT NULL AND NEW.length_cm IS NOT NULL THEN
        SELECT volumetric_divisor INTO divisor
        FROM shipping_methods
        WHERE id = NEW.method_id;
        
        IF divisor IS NOT NULL AND divisor > 0 THEN
            NEW.volumetric_weight_kg := (NEW.length_cm * NEW.width_cm * NEW.height_cm) / divisor;
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_calculate_volumetric_weight
    BEFORE INSERT OR UPDATE ON shipments
    FOR EACH ROW
    EXECUTE FUNCTION calculate_volumetric_weight();
```

### 6. Archive Old Tracking Events

```sql
CREATE OR REPLACE FUNCTION archive_old_tracking_events()
RETURNS void AS $$
BEGIN
    -- Archive tracking events older than 90 days
    -- Can be moved to a separate archive table if needed
    DELETE FROM shipment_trackings
    WHERE tracked_at < NOW() - INTERVAL '90 days'
      AND tracking_status IN ('created', 'processing', 'received_at_hub');
END;
$$ LANGUAGE plpgsql;
```

---

## 📊 Views

### 1. Active Shipping Methods View

```sql
CREATE VIEW v_active_shipping_methods AS
SELECT 
    sm.id,
    sm.code,
    sm.name,
    sm.description,
    sm.service_type,
    sm.estimated_min_days,
    sm.estimated_max_days,
    sm.base_weight_kg,
    sm.max_weight_kg,
    sm.is_insurance_available,
    sm.is_cod_available,
    sm.free_shipping_threshold,
    sp.id AS provider_id,
    sp.code AS provider_code,
    sp.name AS provider_name,
    sp.logo_url AS provider_logo,
    sp.tracking_url_template,
    sp.rating_avg AS provider_rating,
    sm.sort_order
FROM shipping_methods sm
JOIN shipping_providers sp ON sm.provider_id = sp.id
WHERE sm.is_active = TRUE 
  AND sm.deleted_at IS NULL
  AND sp.is_active = TRUE
  AND sp.deleted_at IS NULL
ORDER BY sm.sort_order, sm.name;
```

### 2. Shipment Summary View

```sql
CREATE VIEW v_shipment_summary AS
SELECT 
    s.id,
    s.order_id,
    s.tracking_number,
    s.status,
    s.status_message,
    s.provider_id,
    sp.name AS provider_name,
    sp.code AS provider_code,
    sm.name AS method_name,
    sm.service_type,
    s.recipient_name,
    s.recipient_city,
    s.recipient_province,
    s.sender_name,
    s.sender_city,
    s.weight_kg,
    s.shipping_cost,
    s.estimated_delivery_min,
    s.estimated_delivery_max,
    s.shipped_at,
    s.delivered_at,
    s.is_cod,
    s.cod_amount,
    s.created_at,
    -- Calculate delivery duration
    CASE 
        WHEN s.delivered_at IS NOT NULL AND s.shipped_at IS NOT NULL 
        THEN EXTRACT(DAY FROM s.delivered_at - s.shipped_at)
        ELSE NULL 
    END AS delivery_days,
    -- Latest tracking
    (SELECT description FROM shipment_trackings st 
     WHERE st.shipment_id = s.id 
     ORDER BY st.tracked_at DESC LIMIT 1) AS latest_tracking_description,
    (SELECT tracked_at FROM shipment_trackings st 
     WHERE st.shipment_id = s.id 
     ORDER BY st.tracked_at DESC LIMIT 1) AS last_tracked_at
FROM shipments s
JOIN shipping_providers sp ON s.provider_id = sp.id
JOIN shipping_methods sm ON s.method_id = sm.id;
```

### 3. Shipping Rates View

```sql
CREATE VIEW v_shipping_rates AS
SELECT 
    sr.id,
    sr.method_id,
    sm.code AS method_code,
    sm.name AS method_name,
    sm.service_type,
    sp.name AS provider_name,
    sr.zone_id,
    sz.code AS zone_code,
    sz.name AS zone_name,
    sz.zone_type,
    sr.min_weight_kg,
    sr.max_weight_kg,
    sr.base_rate,
    sr.per_kg_rate,
    sr.min_rate,
    sr.max_rate,
    sr.estimated_days_min,
    sr.estimated_days_max,
    sr.remote_surcharge,
    sr.is_active,
    sr.priority,
    sr.valid_from,
    sr.valid_until
FROM shipping_rates sr
JOIN shipping_methods sm ON sr.method_id = sm.id
JOIN shipping_providers sp ON sm.provider_id = sp.id
JOIN shipping_zones sz ON sr.zone_id = sz.id
WHERE sr.deleted_at IS NULL
ORDER BY sm.name, sz.name, sr.min_weight_kg;
```

### 4. Shipment Tracking View

```sql
CREATE VIEW v_shipment_tracking AS
SELECT 
    st.id,
    st.shipment_id,
    s.tracking_number,
    s.order_id,
    st.tracking_status,
    st.status_code,
    st.description,
    st.location,
    st.city,
    st.province,
    st.country,
    st.actor_name,
    st.tracked_at,
    s.recipient_name,
    s.status AS shipment_status
FROM shipment_trackings st
JOIN shipments s ON st.shipment_id = s.id
ORDER BY st.shipment_id, st.tracked_at DESC;
```

### 5. Provider Performance View

```sql
CREATE VIEW v_provider_performance AS
SELECT 
    sp.id,
    sp.code,
    sp.name,
    sp.logo_url,
    sp.rating_avg,
    sp.rating_count,
    sp.total_shipments,
    sp.success_rate,
    sp.is_active,
    -- Method count
    (SELECT COUNT(*) FROM shipping_methods 
     WHERE provider_id = sp.id AND is_active = TRUE AND deleted_at IS NULL) AS active_methods,
    -- Zone coverage
    (SELECT COUNT(DISTINCT zone_id) FROM shipping_rates sr
     JOIN shipping_methods sm ON sr.method_id = sm.id
     WHERE sm.provider_id = sp.id AND sr.is_active = TRUE AND sr.deleted_at IS NULL) AS zone_coverage,
    -- Average delivery time
    (SELECT AVG(EXTRACT(DAY FROM delivered_at - shipped_at))
     FROM shipments 
     WHERE provider_id = sp.id 
       AND delivered_at IS NOT NULL 
       AND shipped_at IS NOT NULL
       AND created_at > NOW() - INTERVAL '30 days') AS avg_delivery_days,
    -- On-time delivery rate
    (SELECT COUNT(*) FILTER (WHERE delivered_at::date <= estimated_delivery_max) * 100.0 / 
            NULLIF(COUNT(*) FILTER (WHERE delivered_at IS NOT NULL), 0)
     FROM shipments 
     WHERE provider_id = sp.id 
       AND created_at > NOW() - INTERVAL '30 days') AS on_time_rate
FROM shipping_providers sp
WHERE sp.deleted_at IS NULL;
```

### 6. Daily Shipment Statistics View

```sql
CREATE VIEW v_daily_shipment_stats AS
SELECT 
    DATE(created_at) AS shipment_date,
    provider_id,
    sp.name AS provider_name,
    COUNT(*) AS total_shipments,
    COUNT(*) FILTER (WHERE status = 'delivered') AS delivered_count,
    COUNT(*) FILTER (WHERE status = 'returned') AS returned_count,
    COUNT(*) FILTER (WHERE status = 'pending') AS pending_count,
    COUNT(*) FILTER (WHERE status = 'in_transit') AS in_transit_count,
    SUM(shipping_cost) AS total_shipping_revenue,
    AVG(weight_kg) AS avg_weight,
    AVG(CASE WHEN delivered_at IS NOT NULL AND shipped_at IS NOT NULL 
        THEN EXTRACT(DAY FROM delivered_at - shipped_at) END) AS avg_delivery_days
FROM shipments s
JOIN shipping_providers sp ON s.provider_id = sp.id
GROUP BY DATE(created_at), provider_id, sp.name
ORDER BY shipment_date DESC, provider_name;
```

---

## 📈 Sample Data

```sql
-- Insert shipping providers
INSERT INTO shipping_providers (id, code, name, logo_url, description, integration_type, api_endpoint, tracking_url_template, is_active, supports_cod, supports_tracking, supports_same_day, supports_next_day) VALUES
(uuid_generate_v7(), 'jne', 'JNE Express', 'https://storage.example.com/logos/jne.png', 'Jalur Nugraha Ekakurir - Layanan pengiriman terpercaya di Indonesia', 'api', 'https://api.jne.co.id', 'https://track.jne.co.id/{tracking_number}', TRUE, TRUE, TRUE, FALSE, TRUE),
(uuid_generate_v7(), 'jnt', 'J&T Express', 'https://storage.example.com/logos/jnt.png', 'J&T Express - Jaringan pengiriman terluas di Indonesia', 'api', 'https://api.jtexpress.co.id', 'https://www.jtexpress.co.id/tracking/{tracking_number}', TRUE, TRUE, TRUE, FALSE, FALSE),
(uuid_generate_v7(), 'sicepat', 'SiCepat Express', 'https://storage.example.com/logos/sicepat.png', 'SiCepat - Solusi cepat untuk pengiriman barang Anda', 'api', 'https://api.sicepat.com', 'https://www.sicepat.com/tracking/{tracking_number}', TRUE, TRUE, TRUE, TRUE, TRUE),
(uuid_generate_v7(), 'anteraja', 'AnterAja', 'https://storage.example.com/logos/anteraja.png', 'AnterAja - Layanan logistik terpadu dari Telkom', 'api', 'https://api.anteraja.id', 'https://anteraja.id/tracking/{tracking_number}', TRUE, TRUE, TRUE, FALSE, FALSE),
(uuid_generate_v7(), 'pos', 'Pos Indonesia', 'https://storage.example.com/logos/pos.png', 'Pos Indonesia - Jasa pengiriman nasional', 'manual', NULL, 'https://www.posindonesia.co.id/tracking/{tracking_number}', TRUE, FALSE, TRUE, FALSE, FALSE),
(uuid_generate_v7(), 'tiki', 'TIKI', 'https://storage.example.com/logos/tiki.png', 'Tiki - Titipan Kilat', 'api', 'https://api.tiki.id', 'https://www.tiki.id/tracking/{tracking_number}', TRUE, TRUE, TRUE, FALSE, TRUE),
(uuid_generate_v7(), 'ninja', 'Ninja Xpress', 'https://storage.example.com/logos/ninja.png', 'Ninja Xpress - Pengiriman cepat dan terpercaya', 'api', 'https://api.ninjaxpress.co.id', 'https://www.ninjaxpress.co.id/tracking/{tracking_number}', TRUE, TRUE, TRUE, TRUE, FALSE),
(uuid_generate_v7(), 'gosend', 'GoSend', 'https://storage.example.com/logos/gosend.png', 'GoSend - Instant delivery by Gojek', 'api', 'https://api.gojek.com/gosend', NULL, TRUE, TRUE, FALSE, TRUE, FALSE),
(uuid_generate_v7(), 'grabexpress', 'GrabExpress', 'https://storage.example.com/logos/grab.png', 'GrabExpress - Instant delivery by Grab', 'api', 'https://api.grab.com/grabexpress', NULL, TRUE, TRUE, FALSE, TRUE, FALSE);

-- Insert shipping methods for JNE
INSERT INTO shipping_methods (id, provider_id, code, name, description, service_type, estimated_min_days, estimated_max_days, base_weight_kg, max_weight_kg, is_active, provider_service_code, free_shipping_threshold) VALUES
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'jne'), 'jne-reg', 'JNE Reguler', 'Layanan pengiriman reguler JNE', 'regular', 3, 7, 1.000, 30.000, TRUE, 'REG', 500000),
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'jne'), 'jne-yes', 'JNE YES', 'Yakin Esok Sampai - Pengiriman ekspres JNE', 'next_day', 1, 1, 1.000, 30.000, TRUE, 'YES', NULL),
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'jne'), 'jne-oke', 'JNE OKE', 'Ongkos Kirim Ekonomis - Layanan ekonomis JNE', 'regular', 5, 10, 1.000, 30.000, TRUE, 'OKE', 300000);

-- Insert shipping methods for J&T
INSERT INTO shipping_methods (id, provider_id, code, name, description, service_type, estimated_min_days, estimated_max_days, base_weight_kg, max_weight_kg, is_active, provider_service_code) VALUES
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'jnt'), 'jnt-ez', 'J&T EZ', 'Layanan reguler J&T Express', 'regular', 2, 5, 1.000, 50.000, TRUE, 'EZ'),
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'jnt'), 'jnt-sds', 'J&T SDS', 'Same Day Service - Pengiriman di hari yang sama', 'same_day', 0, 0, 1.000, 20.000, TRUE, 'SDS');

-- Insert shipping methods for SiCepat
INSERT INTO shipping_methods (id, provider_id, code, name, description, service_type, estimated_min_days, estimated_max_days, base_weight_kg, max_weight_kg, is_active, provider_service_code) VALUES
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'sicepat'), 'sicepat-reg', 'SiCepat REG', 'Layanan reguler SiCepat', 'regular', 2, 5, 1.000, 30.000, TRUE, 'REG'),
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'sicepat'), 'sicepat-best', 'SiCepat BEST', 'Bangun Ekonomi Susun Tepat - Layanan ekonomis', 'regular', 3, 7, 1.000, 30.000, TRUE, 'BEST'),
(uuid_generate_v7(), (SELECT id FROM shipping_providers WHERE code = 'sicepat'), 'sicepat-sds', 'SiCepat SDS', 'Same Day Service', 'same_day', 0, 0, 1.000, 15.000, TRUE, 'SDS');

-- Insert shipping zones
INSERT INTO shipping_zones (id, code, name, description, zone_type, zone_group, provinces, is_active) VALUES
(uuid_generate_v7(), 'JABODETABEK', 'Jabodetabek', 'Jakarta, Bogor, Depok, Tangerang, Bekasi', 'domestic', 'Jawa', '["DKI Jakarta", "Jawa Barat"]', TRUE),
(uuid_generate_v7(), 'JAWA_BARAT', 'Jawa Barat', 'Provinsi Jawa Barat (luar Jabodetabek)', 'domestic', 'Jawa', '["Jawa Barat"]', TRUE),
(uuid_generate_v7(), 'JAWA_TENGAH', 'Jawa Tengah', 'Provinsi Jawa Tengah', 'domestic', 'Jawa', '["Jawa Tengah"]', TRUE),
(uuid_generate_v7(), 'JAWA_TIMUR', 'Jawa Timur', 'Provinsi Jawa Timur', 'domestic', 'Jawa', '["Jawa Timur"]', TRUE),
(uuid_generate_v7(), 'DIY', 'DI Yogyakarta', 'Daerah Istimewa Yogyakarta', 'domestic', 'Jawa', '["DI Yogyakarta"]', TRUE),
(uuid_generate_v7(), 'SUMATERA', 'Sumatera', 'Pulau Sumatera', 'domestic', 'Luar Jawa', '["Aceh", "Sumatera Utara", "Sumatera Barat", "Riau", "Jambi", "Sumatera Selatan", "Bengkulu", "Lampung", "Bangka Belitung", "Kepulauan Riau"]', TRUE),
(uuid_generate_v7(), 'KALIMANTAN', 'Kalimantan', 'Pulau Kalimantan', 'domestic', 'Luar Jawa', '["Kalimantan Barat", "Kalimantan Tengah", "Kalimantan Selatan", "Kalimantan Timur", "Kalimantan Utara"]', TRUE),
(uuid_generate_v7(), 'SULAWESI', 'Sulawesi', 'Pulau Sulawesi', 'domestic', 'Luar Jawa', '["Sulawesi Utara", "Sulawesi Tengah", "Sulawesi Selatan", "Sulawesi Tenggara", "Gorontalo", "Sulawesi Barat"]', TRUE),
(uuid_generate_v7(), 'BALI_NTB', 'Bali & Nusa Tenggara', 'Bali, Nusa Tenggara Barat, Nusa Tenggara Timur', 'domestic', 'Jawa', '["Bali", "Nusa Tenggara Barat", "Nusa Tenggara Timur"]', TRUE),
(uuid_generate_v7(), 'PAPUA_MALUKU', 'Papua & Maluku', 'Papua, Papua Barat, Maluku, Maluku Utara', 'domestic', 'Timur', '["Papua", "Papua Barat", "Papua Selatan", "Papua Tengah", "Papua Pegunungan", "Maluku", "Maluku Utara"]', TRUE);

-- Insert remote zones
INSERT INTO shipping_zones (id, code, name, description, zone_type, zone_group, is_active, is_remote, remote_surcharge) VALUES
(uuid_generate_v7(), 'REMOTE_SUMATERA', 'Remote Sumatera', 'Area terpencil Sumatera', 'special', 'Luar Jawa', TRUE, TRUE, 15000.00),
(uuid_generate_v7(), 'REMOTE_KALIMANTAN', 'Remote Kalimantan', 'Area terpencil Kalimantan', 'special', 'Luar Jawa', TRUE, TRUE, 20000.00),
(uuid_generate_v7(), 'REMOTE_SULAWESI', 'Remote Sulawesi', 'Area terpencil Sulawesi', 'special', 'Luar Jawa', TRUE, TRUE, 25000.00),
(uuid_generate_v7(), 'REMOTE_PAPUA', 'Remote Papua', 'Area terpencil Papua', 'special', 'Timur', TRUE, TRUE, 50000.00);

-- Insert shipping rates for JNE Reguler
INSERT INTO shipping_rates (method_id, zone_id, min_weight_kg, max_weight_kg, base_rate, per_kg_rate, estimated_days_min, estimated_days_max, is_active) VALUES
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JABODETABEK'), 0, 1, 9000, 1200, 2, 3, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JABODETABEK'), 1, 3, 12000, 1000, 2, 3, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JABODETABEK'), 3, 10, 18000, 800, 2, 3, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JAWA_BARAT'), 0, 1, 11000, 1500, 3, 4, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JAWA_BARAT'), 1, 3, 15000, 1200, 3, 4, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JAWA_TENGAH'), 0, 1, 13000, 1800, 3, 5, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JAWA_TENGAH'), 1, 3, 18000, 1500, 3, 5, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JAWA_TIMUR'), 0, 1, 15000, 2000, 4, 6, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'JAWA_TIMUR'), 1, 3, 20000, 1800, 4, 6, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'SUMATERA'), 0, 1, 18000, 2500, 5, 7, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'SUMATERA'), 1, 3, 25000, 2000, 5, 7, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'KALIMANTAN'), 0, 1, 22000, 3000, 5, 8, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'KALIMANTAN'), 1, 3, 30000, 2500, 5, 8, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'SULAWESI'), 0, 1, 25000, 3500, 6, 9, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'SULAWESI'), 1, 3, 35000, 3000, 6, 9, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'PAPUA_MALUKU'), 0, 1, 35000, 5000, 8, 14, TRUE),
((SELECT id FROM shipping_methods WHERE code = 'jne-reg'), (SELECT id FROM shipping_zones WHERE code = 'PAPUA_MALUKU'), 1, 3, 45000, 4000, 8, 14, TRUE);

-- Insert sample shipment
INSERT INTO shipments (
    id, order_id, vendor_id, user_id, method_id, provider_id,
    tracking_number, status,
    sender_name, sender_phone, sender_address, sender_city, sender_province, sender_postal_code,
    recipient_name, recipient_phone, recipient_address, recipient_city, recipient_province, recipient_postal_code,
    weight_kg, shipping_cost, estimated_delivery_min, estimated_delivery_max
) VALUES (
    uuid_generate_v7(),
    'order-uuid-here',
    'vendor-uuid-here',
    'user-uuid-here',
    (SELECT id FROM shipping_methods WHERE code = 'jne-reg'),
    (SELECT id FROM shipping_providers WHERE code = 'jne'),
    'JNE1234567890',
    'pending',
    'Toko Elektronik Jaya',
    '+6281234567890',
    'Jl. Mangga Dua Raya No. 123',
    'Jakarta Utara',
    'DKI Jakarta',
    '14230',
    'Budi Santoso',
    '+6289876543210',
    'Jl. Sudirman No. 456, Kelurahan Menteng',
    'Jakarta Pusat',
    'DKI Jakarta',
    '10310',
    2.500,
    15000.00,
    CURRENT_DATE + INTERVAL '2 days',
    CURRENT_DATE + INTERVAL '3 days'
);
```

---

## 🔐 Security Considerations

### 1. Data Encryption

```sql
-- API keys should be encrypted before storage
-- Use application-level encryption for sensitive fields:
-- - api_key
-- - api_secret
-- - sender_phone
-- - recipient_phone
```

### 2. Row-Level Security (Optional)

```sql
-- Enable RLS for multi-tenant scenarios
ALTER TABLE shipments ENABLE ROW LEVEL SECURITY;

-- Policy for vendors to see only their shipments
CREATE POLICY vendor_shipments_policy ON shipments
    FOR ALL
    USING (vendor_id = current_setting('app.current_vendor_id')::UUID);
```

### 3. Audit Logging

```sql
-- Create audit log table
CREATE TABLE shipping_audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    table_name VARCHAR(100) NOT NULL,
    record_id UUID NOT NULL,
    action VARCHAR(20) NOT NULL,
    old_values JSONB,
    new_values JSONB,
    user_id UUID,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_shipping_audit_logs_table_record ON shipping_audit_logs(table_name, record_id);
CREATE INDEX idx_shipping_audit_logs_created_at ON shipping_audit_logs(created_at DESC);
```

---

## 📊 Performance Optimization

### 1. Partitioning for Large Tables

```sql
-- Partition shipments by created_at for better query performance
-- (For production with high volume)
CREATE TABLE shipments_partitioned (
    LIKE shipments INCLUDING ALL
) PARTITION BY RANGE (created_at);

-- Create monthly partitions
CREATE TABLE shipments_2025_01 PARTITION OF shipments_partitioned
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');

CREATE TABLE shipments_2025_02 PARTITION OF shipments_partitioned
    FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');

-- Similar for tracking events
CREATE TABLE shipment_trackings_partitioned (
    LIKE shipment_trackings INCLUDING ALL
) PARTITION BY RANGE (tracked_at);
```

### 2. Materialized Views for Reports

```sql
-- Materialized view for daily statistics
CREATE MATERIALIZED VIEW mv_daily_shipping_stats AS
SELECT 
    DATE(created_at) AS stat_date,
    provider_id,
    COUNT(*) AS total_shipments,
    COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
    COUNT(*) FILTER (WHERE status = 'returned') AS returned,
    SUM(shipping_cost) AS revenue
FROM shipments
GROUP BY DATE(created_at), provider_id
WITH DATA;

-- Refresh daily
CREATE UNIQUE INDEX idx_mv_daily_shipping_stats_date_provider ON mv_daily_shipping_stats(stat_date, provider_id);

-- Refresh strategy
REFRESH MATERIALIZED VIEW CONCURRENTLY mv_daily_shipping_stats;
```

---

## 🔗 Integration Points

| Service | Database | Reference | Description |
|---------|----------|-----------|-------------|
| Auth Service | auth_db | users.id | User reference for shipments |
| Vendor Service | vendor_db | vendor_stores.id | Vendor/seller reference |
| Transaction Service | transaction_db | orders.id | Order reference for shipments |
| Notification Service | notification_db | - | Send tracking notifications |

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [04-vendor-database.md](./04-vendor-database.md)
- [06-transaction-database.md](./06-transaction-database.md)
