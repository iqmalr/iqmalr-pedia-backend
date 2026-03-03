# IqmalrPedia - User Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `user_db` |
| Service | User Service |
| Port | 5434 |
| Purpose | User profiles, addresses, preferences |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `user_profiles` | Extended user profile information |
| `user_addresses` | User shipping/billing addresses |
| `user_preferences` | User notification & app preferences |
| `user_wishlists` | User wishlist/favorite products |

---

## 📊 Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                        user_db ERD                               │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                      user_profiles                        │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID (same as auth_db.users.id)      │   │
│  │     user_id         UUID (reference ke auth_db.users)    │   │
│  │     full_name       VARCHAR(255)                         │   │
│  │     phone           VARCHAR(20)                          │   │
│  │     phone_verified  BOOLEAN                              │   │
│  │     avatar_url      VARCHAR(500)                         │   │
│  │     birth_date      DATE                                 │   │
│  │     gender          ENUM (male, female, other)           │   │
│  │     bio             TEXT                                 │   │
│  │     metadata        JSONB                                │   │
│  │     created_at      TIMESTAMPTZ                          │   │
│  │     updated_at      TIMESTAMPTZ                          │   │
│  └───────────────────────┬──────────────────────────────────┘   │
│                          │                                       │
│                          │ 1:1                                   │
│                          │                                       │
│  ┌───────────────────────┴──────────────────────────────────┐   │
│  │                    user_preferences                       │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                  │   │
│  │ FK  user_id         UUID                                  │   │
│  │     email_newsletter BOOLEAN                              │   │
│  │     email_order_updates  BOOLEAN                          │   │
│  │     email_promotions BOOLEAN                              │   │
│  │     push_order_updates   BOOLEAN                          │   │
│  │     push_promotions   BOOLEAN                             │   │
│  │     sms_order_updates BOOLEAN                             │   │
│  │     language         VARCHAR(10)                          │   │
│  │     currency         VARCHAR(3)                           │   │
│  │     theme            VARCHAR(20)                          │   │
│  │     created_at       TIMESTAMPTZ                          │   │
│  │     updated_at       TIMESTAMPTZ                          │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                     user_addresses                        │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                  │   │
│  │ FK  user_id         UUID                                  │   │
│  │     label           VARCHAR(100)                          │   │
│  │     recipient_name  VARCHAR(255)                          │   │
│  │     phone           VARCHAR(20)                           │   │
│  │     address_line1   VARCHAR(500)                          │   │
│  │     address_line2   VARCHAR(500)                          │   │
│  │     city            VARCHAR(100)                          │   │
│  │     state           VARCHAR(100)                          │   │
│  │     postal_code     VARCHAR(10)                           │   │
│  │     country         VARCHAR(100)                          │   │
│  │     latitude        DECIMAL(10,8)                         │   │
│  │     longitude       DECIMAL(11,8)                         │   │
│  │     is_default      BOOLEAN                              │   │
│  │     address_type    ENUM (shipping, billing, both)        │   │
│  │     created_at      TIMESTAMPTZ                           │   │
│  │     updated_at      TIMESTAMPTZ                           │   │
│  │     deleted_at      TIMESTAMPTZ                           │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                     user_wishlists                        │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                  │   │
│  │ FK  user_id         UUID                                  │   │
│  │     product_id      UUID (ref product_db.products)        │   │
│  │     variant_id      UUID (ref product_db.product_variants)│   │
│  │     notes           TEXT                                  │   │
│  │     notify_price_drop BOOLEAN                             │   │
│  │     notify_back_in_stock BOOLEAN                          │   │
│  │     created_at      TIMESTAMPTZ                           │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. user_profiles

Extended profile information untuk user.

```sql
-- Create enum type for gender
CREATE TYPE gender_type AS ENUM ('male', 'female', 'other', 'prefer_not_to_say');

-- Create user_profiles table
CREATE TABLE user_profiles (
    -- Primary Key (sama dengan user_id dari auth_db)
    id UUID PRIMARY KEY,  -- Tidak auto-generate, diisi dari auth_db.users.id
    
    -- Foreign Key reference (untuk dokumentasi, tidak ada constraint)
    user_id UUID NOT NULL UNIQUE,  -- Reference ke auth_db.users.id
    
    -- Personal Information
    full_name VARCHAR(255),
    phone VARCHAR(20),
    phone_verified BOOLEAN NOT NULL DEFAULT FALSE,
    avatar_url VARCHAR(500),
    birth_date DATE,
    gender gender_type,
    bio TEXT,
    
    -- Additional metadata
    metadata JSONB DEFAULT '{}',  -- Flexible storage untuk data tambahan
    
    -- Social links
    website VARCHAR(500),
    instagram VARCHAR(100),
    twitter VARCHAR(100),
    facebook VARCHAR(100),
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_user_profiles_phone CHECK (phone IS NULL OR phone ~ '^\+?[0-9]{8,15}$'),
    CONSTRAINT chk_user_profiles_birth_date CHECK (birth_date IS NULL OR birth_date < CURRENT_DATE)
);

-- Comments
COMMENT ON TABLE user_profiles IS 'Extended profile information untuk user';
COMMENT ON COLUMN user_profiles.id IS 'Primary key, sama dengan user_id dari auth_db';
COMMENT ON COLUMN user_profiles.user_id IS 'Reference ke auth_db.users.id (tidak ada FK constraint)';
COMMENT ON COLUMN user_profiles.metadata IS 'Flexible JSON storage untuk data tambahan';

-- Indexes
CREATE INDEX idx_user_profiles_user_id ON user_profiles(user_id);
CREATE INDEX idx_user_profiles_phone ON user_profiles(phone) WHERE phone IS NOT NULL;
CREATE INDEX idx_user_profiles_full_name ON user_profiles(full_name);
```

### 2. user_addresses

Shipping dan billing addresses untuk user.

```sql
-- Create enum type for address type
CREATE TYPE address_type AS ENUM ('shipping', 'billing', 'both');

-- Create user_addresses table
CREATE TABLE user_addresses (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key (no constraint, reference ke auth_db.users)
    user_id UUID NOT NULL,
    
    -- Address Label
    label VARCHAR(100),  -- 'Rumah', 'Kantor', 'Kos', etc.
    
    -- Recipient Info
    recipient_name VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    
    -- Address Details
    address_line1 VARCHAR(500) NOT NULL,  -- Street address, P.O. box
    address_line2 VARCHAR(500),           -- Apartment, suite, unit, building, floor, etc.
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100) NOT NULL,          -- Province/State
    postal_code VARCHAR(10) NOT NULL,
    country VARCHAR(100) NOT NULL DEFAULT 'Indonesia',
    
    -- Geolocation
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    
    -- Status
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    address_type address_type NOT NULL DEFAULT 'shipping',
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_user_addresses_phone CHECK (phone ~ '^\+?[0-9]{8,15}$'),
    CONSTRAINT chk_user_addresses_postal_code CHECK (postal_code ~ '^[0-9]{4,10}$'),
    CONSTRAINT chk_user_addresses_lat CHECK (latitude IS NULL OR (latitude >= -90 AND latitude <= 90)),
    CONSTRAINT chk_user_addresses_lng CHECK (longitude IS NULL OR (longitude >= -180 AND longitude <= 180))
);

-- Comments
COMMENT ON TABLE user_addresses IS 'Shipping dan billing addresses untuk user';
COMMENT ON COLUMN user_addresses.label IS 'Label alamat: Rumah, Kantor, Kos, dll';
COMMENT ON COLUMN user_addresses.is_default IS 'Alamat utama untuk pengiriman';
COMMENT ON COLUMN user_addresses.address_type IS 'Tipe alamat: shipping, billing, atau both';

-- Indexes
CREATE INDEX idx_user_addresses_user_id ON user_addresses(user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_user_addresses_is_default ON user_addresses(user_id, is_default) WHERE deleted_at IS NULL AND is_default = TRUE;
CREATE INDEX idx_user_addresses_city ON user_addresses(city);
CREATE INDEX idx_user_addresses_state ON user_addresses(state);
```

### 3. user_preferences

User preferences untuk notifications dan app settings.

```sql
CREATE TABLE user_preferences (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key (no constraint, reference ke auth_db.users)
    user_id UUID NOT NULL UNIQUE,
    
    -- Email Preferences
    email_newsletter BOOLEAN NOT NULL DEFAULT TRUE,
    email_order_updates BOOLEAN NOT NULL DEFAULT TRUE,
    email_promotions BOOLEAN NOT NULL DEFAULT TRUE,
    email_product_reviews BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Push Notification Preferences
    push_order_updates BOOLEAN NOT NULL DEFAULT TRUE,
    push_promotions BOOLEAN NOT NULL DEFAULT FALSE,
    push_price_drop BOOLEAN NOT NULL DEFAULT TRUE,
    push_back_in_stock BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- SMS Preferences
    sms_order_updates BOOLEAN NOT NULL DEFAULT FALSE,
    sms_promotions BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- App Preferences
    language VARCHAR(10) NOT NULL DEFAULT 'id',  -- id, en
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    theme VARCHAR(20) NOT NULL DEFAULT 'system',  -- light, dark, system
    timezone VARCHAR(50) NOT NULL DEFAULT 'Asia/Jakarta',
    
    -- Privacy Settings
    show_profile_public BOOLEAN NOT NULL DEFAULT FALSE,
    show_wishlist_public BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE user_preferences IS 'User preferences untuk notifications dan app settings';
COMMENT ON COLUMN user_preferences.language IS 'Preferred language code (id, en)';
COMMENT ON COLUMN user_preferences.currency IS 'Preferred currency code (IDR, USD)';
COMMENT ON COLUMN user_preferences.theme IS 'App theme: light, dark, system';

-- Indexes
CREATE INDEX idx_user_preferences_user_id ON user_preferences(user_id);
```

### 4. user_wishlists

User wishlist/favorite products.

```sql
CREATE TABLE user_wishlists (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key (no constraint, reference ke auth_db.users)
    user_id UUID NOT NULL,
    
    -- Product reference (no constraint, reference ke product_db)
    product_id UUID NOT NULL,  -- Reference ke product_db.products.id
    variant_id UUID,           -- Reference ke product_db.product_variants.id
    
    -- Notes
    notes TEXT,
    
    -- Notifications
    notify_price_drop BOOLEAN NOT NULL DEFAULT TRUE,
    notify_back_in_stock BOOLEAN NOT NULL DEFAULT TRUE,
    target_price DECIMAL(15, 2),  -- Notify when price drops below this
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_user_wishlists_user_product UNIQUE (user_id, product_id, variant_id),
    CONSTRAINT chk_user_wishlists_target_price CHECK (target_price IS NULL OR target_price > 0)
);

-- Comments
COMMENT ON TABLE user_wishlists IS 'User wishlist/favorite products';
COMMENT ON COLUMN user_wishlists.variant_id IS 'Optional specific variant, NULL means any variant';
COMMENT ON COLUMN user_wishlists.target_price IS 'Notify when price drops below this value';

-- Indexes
CREATE INDEX idx_user_wishlists_user_id ON user_wishlists(user_id);
CREATE INDEX idx_user_wishlists_product_id ON user_wishlists(product_id);
CREATE INDEX idx_user_wishlists_created_at ON user_wishlists(created_at DESC);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
CREATE TRIGGER trigger_user_profiles_updated_at
    BEFORE UPDATE ON user_profiles
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_user_addresses_updated_at
    BEFORE UPDATE ON user_addresses
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_user_preferences_updated_at
    BEFORE UPDATE ON user_preferences
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Enforce Single Default Address

```sql
CREATE OR REPLACE FUNCTION enforce_single_default_address()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_default = TRUE AND NEW.address_type IN ('shipping', 'both') THEN
        UPDATE user_addresses
        SET is_default = FALSE
        WHERE user_id = NEW.user_id 
          AND id != NEW.id
          AND address_type IN ('shipping', 'both')
          AND deleted_at IS NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_single_default_address
    BEFORE INSERT OR UPDATE ON user_addresses
    FOR EACH ROW
    EXECUTE FUNCTION enforce_single_default_address();
```

### 3. Create Default Preferences on User Creation

```sql
CREATE OR REPLACE FUNCTION create_default_preferences()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO user_preferences (user_id)
    VALUES (NEW.user_id);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_create_default_preferences
    AFTER INSERT ON user_profiles
    FOR EACH ROW
    EXECUTE FUNCTION create_default_preferences();
```

---

## 📊 Views

### 1. User Address with Default

```sql
CREATE VIEW v_user_addresses AS
SELECT 
    ua.*,
    CASE 
        WHEN ua.is_default THEN 'Default'
        ELSE ''
    END AS default_label,
    CONCAT_WS(', ', 
        ua.address_line1, 
        ua.address_line2, 
        ua.city, 
        ua.state, 
        ua.postal_code,
        ua.country
    ) AS full_address
FROM user_addresses ua
WHERE ua.deleted_at IS NULL
ORDER BY ua.is_default DESC, ua.created_at DESC;
```

### 2. User Profile Summary

```sql
CREATE VIEW v_user_profile_summary AS
SELECT 
    up.id,
    up.user_id,
    up.full_name,
    up.phone,
    up.phone_verified,
    up.avatar_url,
    up.gender,
    up.birth_date,
    EXTRACT(YEAR FROM AGE(CURRENT_DATE, up.birth_date))::INTEGER AS age,
    up.metadata,
    up.created_at,
    up.updated_at,
    -- Preferences
    upref.language,
    upref.currency,
    upref.theme,
    upref.timezone,
    -- Address count
    (SELECT COUNT(*) FROM user_addresses WHERE user_id = up.user_id AND deleted_at IS NULL) AS address_count,
    -- Wishlist count
    (SELECT COUNT(*) FROM user_wishlists WHERE user_id = up.user_id) AS wishlist_count
FROM user_profiles up
LEFT JOIN user_preferences upref ON up.user_id = upref.user_id;
```

---

## 📈 Index Analysis

### Query Patterns & Index Recommendations

| Query Pattern | Recommended Index | Reason |
|--------------|-------------------|--------|
| Get user profile | `idx_user_profiles_user_id` | Fast user lookup |
| Get user addresses | `idx_user_addresses_user_id` | Filter by user |
| Get default address | `idx_user_addresses_is_default` | Partial index for default |
| Get user wishlists | `idx_user_wishlists_user_id` | Filter by user |
| Check wishlist duplicate | `uq_user_wishlists_user_product` | Unique constraint |

---

## 🧪 Sample Data

```sql
-- Insert user profile (setelah user dibuat di auth_db)
INSERT INTO user_profiles (id, user_id, full_name, phone, gender, birth_date)
VALUES (
    'uuid-from-auth-users-id',
    'uuid-from-auth-users-id',
    'John Doe',
    '+6281234567890',
    'male',
    '1990-01-15'
);

-- Insert user address
INSERT INTO user_addresses (user_id, label, recipient_name, phone, address_line1, city, state, postal_code)
VALUES (
    'user-uuid',
    'Rumah',
    'John Doe',
    '+6281234567890',
    'Jl. Sudirman No. 123',
    'Jakarta Selatan',
    'DKI Jakarta',
    '12345'
);

-- Insert user preferences (auto-created by trigger, but can be manual)
INSERT INTO user_preferences (user_id, language, currency, theme)
VALUES ('user-uuid', 'id', 'IDR', 'dark');

-- Insert wishlist item
INSERT INTO user_wishlists (user_id, product_id, notes, target_price)
VALUES ('user-uuid', 'product-uuid', 'Birthday gift wishlist', 500000.00);
```

---

## 🔗 Integration with Auth Service

### Event Consumption

User Service perlu consume event dari Auth Service:

```yaml
# RabbitMQ Queue: user.events
# Routing Key: user.registered

# Handler: Create user profile saat user baru register
Event:
  event_type: "user.registered"
  data:
    user_id: "uuid"
    email: "user@example.com"
    role: "customer"
    full_name: "John Doe"
    
Action:
  - INSERT INTO user_profiles (id, user_id, full_name)
  - INSERT INTO user_preferences (user_id) -- via trigger
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [02-auth-database.md](./02-auth-database.md)
