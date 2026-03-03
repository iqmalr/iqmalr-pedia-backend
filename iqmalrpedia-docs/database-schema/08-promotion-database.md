# IqmalrPedia - Promotion Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `promotion_db` |
| Service | Promotion Service |
| Port | 5439 |
| Purpose | Coupons, promotions, flash sales, banners, vouchers |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `coupons` | Kupon diskon dengan berbagai tipe dan aturan |
| `coupon_usages` | Tracking penggunaan kupon per order |
| `promotions` | Campaign promosi dengan periode tertentu |
| `promotion_products` | Produk yang termasuk dalam promosi |
| `flash_sales` | Flash sale events dengan diskon besar |
| `flash_sale_products` | Produk dalam flash sale dengan stok terbatas |
| `banners` | Banner promosi untuk homepage dan halaman lain |
| `vouchers` | Voucher spesifik untuk user tertentu |

---

## 📊 Entity Relationship Diagram

```
┌──────────────────────────────────────────────────────────────────────────────────────┐
│                                  promotion_db ERD                                      │
├──────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                                  coupons                                       │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │     code                  VARCHAR(50) UNIQUE                                   │    │
│  │     name                  VARCHAR(255)                                         │    │
│  │     description           TEXT                                                 │    │
│  │     type                  ENUM (percentage, fixed, shipping, bogo)             │    │
│  │     value                 DECIMAL(15,2)                                        │    │
│  │     max_discount          DECIMAL(15,2)                                        │    │
│  │     min_order_value       DECIMAL(15,2)                                        │    │
│  │     usage_limit           INTEGER                                              │    │
│  │     usage_per_user        INTEGER                                              │    │
│  │     applicable_type       ENUM (all, products, categories, vendors)            │    │
│  │     applicable_ids        JSONB                                                │    │
│  │     start_date            TIMESTAMPTZ                                          │    │
│  │     end_date              TIMESTAMPTZ                                          │    │
│  │     status                ENUM (draft, active, expired, disabled)              │    │
│  │     is_first_purchase     BOOLEAN                                              │    │
│  │     created_by            UUID                                                 │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  │     updated_at            TIMESTAMPTZ                                          │    │
│  │     deleted_at            TIMESTAMPTZ                                          │    │
│  └─────────────────────────────┬────────────────────────────────────────────────┘    │
│                                │                                                      │
│                                │ 1:N                                                  │
│                                ▼                                                      │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                              coupon_usages                                      │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │ FK  coupon_id             UUID                                                 │    │
│  │     user_id               UUID                                                 │    │
│  │     order_id              UUID                                                 │    │
│  │     discount_amount       DECIMAL(15,2)                                        │    │
│  │     order_value           DECIMAL(15,2)                                        │    │
│  │     used_at               TIMESTAMPTZ                                          │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  └──────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                                promotions                                       │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │     name                  VARCHAR(255)                                         │    │
│  │     slug                  VARCHAR(255) UNIQUE                                  │    │
│  │     description           TEXT                                                 │    │
│  │     type                  ENUM (discount, bundle, gift, cashback)              │    │
│  │     discount_value        DECIMAL(15,2)                                        │    │
│  │     discount_type         ENUM (percentage, fixed)                             │    │
│  │     max_discount          DECIMAL(15,2)                                        │    │
│  │     min_order_value       DECIMAL(15,2)                                        │    │
│  │     start_date            TIMESTAMPTZ                                          │    │
│  │     end_date              TIMESTAMPTZ                                          │    │
│  │     status                ENUM (draft, scheduled, active, ended, cancelled)    │    │
│  │     banner_url            VARCHAR(500)                                         │    │
│  │     is_featured           BOOLEAN                                              │    │
│  │     created_by            UUID                                                 │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  │     updated_at            TIMESTAMPTZ                                          │    │
│  │     deleted_at            TIMESTAMPTZ                                          │    │
│  └─────────────────────────────┬────────────────────────────────────────────────┘    │
│                                │                                                      │
│                                │ 1:N                                                  │
│                                ▼                                                      │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                           promotion_products                                    │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │ FK  promotion_id          UUID                                                 │    │
│  │     product_id            UUID                                                 │    │
│  │     variant_id            UUID                                                 │    │
│  │     discount_override     DECIMAL(15,2)                                        │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  └──────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                              flash_sales                                        │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │     name                  VARCHAR(255)                                         │    │
│  │     slug                  VARCHAR(255) UNIQUE                                  │    │
│  │     description           TEXT                                                 │    │
│  │     start_time            TIMESTAMPTZ                                          │    │
│  │     end_time              TIMESTAMPTZ                                          │    │
│  │     status                ENUM (draft, scheduled, active, ended, cancelled)    │    │
│  │     banner_url            VARCHAR(500)                                         │    │
│  │     banner_mobile_url     VARCHAR(500)                                         │    │
│  │     is_featured           BOOLEAN                                              │    │
│  │     created_by            UUID                                                 │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  │     updated_at            TIMESTAMPTZ                                          │    │
│  │     deleted_at            TIMESTAMPTZ                                          │    │
│  └─────────────────────────────┬────────────────────────────────────────────────┘    │
│                                │                                                      │
│                                │ 1:N                                                  │
│                                ▼                                                      │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                          flash_sale_products                                    │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │ FK  flash_sale_id         UUID                                                 │    │
│  │     product_id            UUID                                                 │    │
│  │     variant_id            UUID                                                 │    │
│  │     original_price        DECIMAL(15,2)                                        │    │
│  │     flash_price           DECIMAL(15,2)                                        │    │
│  │     discount_percentage   DECIMAL(5,2)                                         │    │
│  │     stock_limit           INTEGER                                              │    │
│  │     stock_sold            INTEGER                                              │    │
│  │     max_per_user          INTEGER                                              │    │
│  │     sort_order            INTEGER                                              │    │
│  │     status                ENUM (active, sold_out, disabled)                    │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  │     updated_at            TIMESTAMPTZ                                          │    │
│  └──────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                                 banners                                         │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │     title                 VARCHAR(255)                                         │    │
│  │     subtitle              VARCHAR(500)                                         │    │
│  │     image_url             VARCHAR(500)                                         │    │
│  │     image_mobile_url      VARCHAR(500)                                         │    │
│  │     link_url              VARCHAR(500)                                         │    │
│  │     position              ENUM (hero, sidebar, footer, popup)                  │    │
│  │     sort_order            INTEGER                                              │    │
│  │     start_date            TIMESTAMPTZ                                          │    │
│  │     end_date              TIMESTAMPTZ                                          │    │
│  │     status                ENUM (draft, scheduled, active, ended, disabled)     │    │
│  │     target_type           ENUM (all, new_user, registered, segment)            │    │
│  │     target_ids            JSONB                                                │    │
│  │     click_count           INTEGER                                              │    │
│  │     impression_count      INTEGER                                              │    │
│  │     created_by            UUID                                                 │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  │     updated_at            TIMESTAMPTZ                                          │    │
│  │     deleted_at            TIMESTAMPTZ                                          │    │
│  └──────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────────┐    │
│  │                                vouchers                                         │    │
│  ├──────────────────────────────────────────────────────────────────────────────┤    │
│  │ PK  id                    UUID                                                 │    │
│  │     code                  VARCHAR(50) UNIQUE                                   │    │
│  │     user_id               UUID                                                 │    │
│  │     name                  VARCHAR(255)                                         │    │
│  │     description           TEXT                                                 │    │
│  │     type                  ENUM (percentage, fixed, shipping, cashback)         │    │
│  │     value                 DECIMAL(15,2)                                        │    │
│  │     max_discount          DECIMAL(15,2)                                        │    │
│  │     min_order_value       DECIMAL(15,2)                                        │    │
│  │     source                ENUM (welcome, referral, loyalty, campaign, manual)   │    │
│  │     source_ref_id         UUID                                                 │    │
│  │     start_date            TIMESTAMPTZ                                          │    │
│  │     end_date              TIMESTAMPTZ                                          │    │
│  │     status                ENUM (active, used, expired, cancelled)              │    │
│  │     used_at               TIMESTAMPTZ                                          │    │
│  │     order_id              UUID                                                 │    │
│  │     created_by            UUID                                                 │    │
│  │     created_at            TIMESTAMPTZ                                          │    │
│  │     updated_at            TIMESTAMPTZ                                          │    │
│  └──────────────────────────────────────────────────────────────────────────────┘    │
│                                                                                       │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. coupons

Kupon diskon dengan berbagai tipe (percentage, fixed, shipping, buy-one-get-one) dan aturan penggunaan.

```sql
-- Create enum types
CREATE TYPE coupon_type AS ENUM ('percentage', 'fixed', 'shipping', 'bogo');
CREATE TYPE coupon_applicable_type AS ENUM ('all', 'products', 'categories', 'vendors');
CREATE TYPE coupon_status AS ENUM ('draft', 'active', 'expired', 'disabled');

-- Create coupons table
CREATE TABLE coupons (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Code & Name
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Type & Value
    type coupon_type NOT NULL DEFAULT 'percentage',
    value DECIMAL(15, 2) NOT NULL,  -- Percentage (1-100) or fixed amount
    max_discount DECIMAL(15, 2),    -- Maximum discount for percentage type
    
    -- Requirements
    min_order_value DECIMAL(15, 2) NOT NULL DEFAULT 0,
    
    -- Usage Limits
    usage_limit INTEGER,            -- Total usage limit (NULL = unlimited)
    usage_count INTEGER NOT NULL DEFAULT 0,
    usage_per_user INTEGER NOT NULL DEFAULT 1,
    
    -- Applicability
    applicable_type coupon_applicable_type NOT NULL DEFAULT 'all',
    applicable_ids JSONB DEFAULT '[]',  -- Array of product/category/vendor IDs
    
    -- Validity Period
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    
    -- Status
    status coupon_status NOT NULL DEFAULT 'draft',
    
    -- Restrictions
    is_first_purchase BOOLEAN NOT NULL DEFAULT FALSE,
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    is_stackable BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Geographic Restrictions
    applicable_regions JSONB DEFAULT '[]',  -- Array of region/country codes
    
    -- Payment Method Restrictions
    applicable_payment_methods JSONB DEFAULT '[]',  -- Array of payment method codes
    
    -- Metadata
    created_by UUID,  -- Reference ke auth_db.users.id
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT uq_coupons_code UNIQUE (code),
    CONSTRAINT chk_coupons_value CHECK (value > 0),
    CONSTRAINT chk_coupons_percentage CHECK (
        (type = 'percentage' AND value <= 100) OR 
        type != 'percentage'
    ),
    CONSTRAINT chk_coupons_max_discount CHECK (
        max_discount IS NULL OR max_discount > 0
    ),
    CONSTRAINT chk_coupons_dates CHECK (end_date > start_date),
    CONSTRAINT chk_coupons_usage_limit CHECK (usage_limit IS NULL OR usage_limit > 0),
    CONSTRAINT chk_coupons_usage_per_user CHECK (usage_per_user > 0)
);

-- Comments
COMMENT ON TABLE coupons IS 'Kupon diskon dengan berbagai tipe dan aturan penggunaan';
COMMENT ON COLUMN coupons.code IS 'Kode kupon unik untuk di-apply di checkout';
COMMENT ON COLUMN coupons.type IS 'Tipe diskon: percentage, fixed, shipping, bogo';
COMMENT ON COLUMN coupons.value IS 'Nilai diskon (persentase 1-100 atau nilai tetap)';
COMMENT ON COLUMN coupons.max_discount IS 'Maksimal diskon untuk tipe percentage';
COMMENT ON COLUMN coupons.min_order_value IS 'Minimum nilai order untuk menggunakan kupon';
COMMENT ON COLUMN coupons.usage_limit IS 'Total batas penggunaan kupon (NULL = unlimited)';
COMMENT ON COLUMN coupons.usage_per_user IS 'Batas penggunaan per user';
COMMENT ON COLUMN coupons.applicable_type IS 'Cakupan aplikasi: all, products, categories, vendors';
COMMENT ON COLUMN coupons.applicable_ids IS 'Array UUID produk/kategori/vendor yang berlaku';
COMMENT ON COLUMN coupons.is_first_purchase IS 'Khusus untuk pembelian pertama';
COMMENT ON COLUMN coupons.is_public IS 'Apakah kupon bisa dilihat publik';
COMMENT ON COLUMN coupons.is_stackable IS 'Apakah bisa digabung dengan promosi lain';

-- Indexes
CREATE INDEX idx_coupons_code ON coupons(code) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_status ON coupons(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_dates ON coupons(start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_type ON coupons(type) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_applicable_type ON coupons(applicable_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_created_at ON coupons(created_at DESC);
CREATE INDEX idx_coupons_active ON coupons(status, start_date, end_date) 
    WHERE status = 'active' AND deleted_at IS NULL;

-- GIN index for JSONB array
CREATE INDEX idx_coupons_applicable_ids ON coupons USING gin(applicable_ids) 
    WHERE deleted_at IS NULL;
```

### 2. coupon_usages

Tracking penggunaan kupon per order untuk analisis dan validasi.

```sql
CREATE TABLE coupon_usages (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key
    coupon_id UUID NOT NULL REFERENCES coupons(id) ON DELETE RESTRICT,
    
    -- References (no FK constraint, cross-service)
    user_id UUID NOT NULL,    -- Reference ke auth_db.users.id
    order_id UUID NOT NULL,   -- Reference ke transaction_db.orders.id
    
    -- Usage Details
    discount_amount DECIMAL(15, 2) NOT NULL,
    order_value DECIMAL(15, 2) NOT NULL,
    
    -- Additional Info
    applied_products JSONB DEFAULT '[]',  -- Products where coupon was applied
    
    -- Tracking
    ip_address VARCHAR(45),
    user_agent TEXT,
    
    -- Timestamps
    used_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_coupon_usages_discount CHECK (discount_amount >= 0),
    CONSTRAINT chk_coupon_usages_order_value CHECK (order_value >= 0),
    CONSTRAINT uq_coupon_usages_order UNIQUE (order_id, coupon_id)
);

-- Comments
COMMENT ON TABLE coupon_usages IS 'Tracking penggunaan kupon per order';
COMMENT ON COLUMN coupon_usages.discount_amount IS 'Total diskon yang diberikan';
COMMENT ON COLUMN coupon_usages.order_value IS 'Nilai order sebelum diskon';
COMMENT ON COLUMN coupon_usages.applied_products IS 'Array produk tempat kupon di-apply';

-- Indexes
CREATE INDEX idx_coupon_usages_coupon_id ON coupon_usages(coupon_id);
CREATE INDEX idx_coupon_usages_user_id ON coupon_usages(user_id);
CREATE INDEX idx_coupon_usages_order_id ON coupon_usages(order_id);
CREATE INDEX idx_coupon_usages_used_at ON coupon_usages(used_at DESC);
CREATE INDEX idx_coupon_usages_user_coupon ON coupon_usages(user_id, coupon_id);
```

### 3. promotions

Campaign promosi dengan periode tertentu seperti diskon hari raya, promo weekend, dll.

```sql
-- Create enum types
CREATE TYPE promotion_type AS ENUM ('discount', 'bundle', 'gift', 'cashback');
CREATE TYPE discount_type AS ENUM ('percentage', 'fixed');
CREATE TYPE promotion_status AS ENUM ('draft', 'scheduled', 'active', 'ended', 'cancelled');

-- Create promotions table
CREATE TABLE promotions (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Basic Info
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Type & Discount
    type promotion_type NOT NULL DEFAULT 'discount',
    discount_type discount_type,
    discount_value DECIMAL(15, 2),
    max_discount DECIMAL(15, 2),
    
    -- Requirements
    min_order_value DECIMAL(15, 2) DEFAULT 0,
    min_quantity INTEGER DEFAULT 1,
    
    -- Bundle Settings (for bundle type)
    bundle_settings JSONB,  -- { "buy": 2, "get": 1, "discount": 50 }
    
    -- Gift Settings (for gift type)
    gift_product_ids JSONB DEFAULT '[]',  -- Array of gift product IDs
    
    -- Cashback Settings (for cashback type)
    cashback_percentage DECIMAL(5, 2),
    max_cashback DECIMAL(15, 2),
    cashback_validity_days INTEGER DEFAULT 30,
    
    -- Validity Period
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    
    -- Status
    status promotion_status NOT NULL DEFAULT 'draft',
    
    -- Media
    banner_url VARCHAR(500),
    banner_mobile_url VARCHAR(500),
    thumbnail_url VARCHAR(500),
    
    -- Display Settings
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    show_countdown BOOLEAN NOT NULL DEFAULT TRUE,
    show_badge BOOLEAN NOT NULL DEFAULT TRUE,
    badge_text VARCHAR(50),
    badge_color VARCHAR(20),
    
    -- SEO
    meta_title VARCHAR(60),
    meta_description VARCHAR(160),
    
    -- Targeting
    target_audience VARCHAR(50) DEFAULT 'all',  -- all, new_user, returning, premium
    applicable_regions JSONB DEFAULT '[]',
    applicable_platforms JSONB DEFAULT '["web", "mobile", "api"]',
    
    -- Statistics (updated via events)
    total_views INTEGER NOT NULL DEFAULT 0,
    total_participations INTEGER NOT NULL DEFAULT 0,
    total_revenue DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_discount_given DECIMAL(15, 2) NOT NULL DEFAULT 0,
    
    -- Metadata
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT uq_promotions_slug UNIQUE (slug),
    CONSTRAINT chk_promotions_discount_value CHECK (
        discount_value IS NULL OR discount_value > 0
    ),
    CONSTRAINT chk_promotions_max_discount CHECK (
        max_discount IS NULL OR max_discount > 0
    ),
    CONSTRAINT chk_promotions_dates CHECK (end_date > start_date),
    CONSTRAINT chk_promotions_percentage CHECK (
        discount_type != 'percentage' OR discount_value <= 100
    )
);

-- Comments
COMMENT ON TABLE promotions IS 'Campaign promosi dengan periode tertentu';
COMMENT ON COLUMN promotions.type IS 'Tipe promosi: discount, bundle, gift, cashback';
COMMENT ON COLUMN promotions.bundle_settings IS 'JSON settings untuk bundle: {buy, get, discount}';
COMMENT ON COLUMN promotions.gift_product_ids IS 'Array UUID produk hadiah';
COMMENT ON COLUMN promotions.cashback_percentage IS 'Persentase cashback';
COMMENT ON COLUMN promotions.is_featured IS 'Tampilkan di featured section';
COMMENT ON COLUMN promotions.show_countdown IS 'Tampilkan countdown timer';
COMMENT ON COLUMN promotions.badge_text IS 'Teks badge pada produk (e.g., "20% OFF")';

-- Indexes
CREATE INDEX idx_promotions_slug ON promotions(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_status ON promotions(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_dates ON promotions(start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_type ON promotions(type) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_featured ON promotions(is_featured) 
    WHERE is_featured = TRUE AND status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_promotions_active ON promotions(status, start_date, end_date) 
    WHERE status IN ('scheduled', 'active') AND deleted_at IS NULL;
CREATE INDEX idx_promotions_created_at ON promotions(created_at DESC);
```

### 4. promotion_products

Produk yang termasuk dalam promosi dengan optional discount override.

```sql
CREATE TABLE promotion_products (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key
    promotion_id UUID NOT NULL REFERENCES promotions(id) ON DELETE CASCADE,
    
    -- Product Reference (no FK constraint, cross-service)
    product_id UUID NOT NULL,   -- Reference ke product_db.products.id
    variant_id UUID,            -- Reference ke product_db.product_variants.id
    
    -- Discount Override (jika berbeda dari promotion default)
    discount_type discount_type,
    discount_value DECIMAL(15, 2),
    max_discount DECIMAL(15, 2),
    
    -- Bundle/Gift specific
    is_bundle_main BOOLEAN DEFAULT FALSE,      -- Main product in bundle
    is_bundle_bonus BOOLEAN DEFAULT FALSE,     -- Bonus product in bundle
    is_gift BOOLEAN DEFAULT FALSE,             -- Free gift product
    bundle_quantity INTEGER DEFAULT 1,
    
    -- Display
    sort_order INTEGER NOT NULL DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_promotion_products_discount CHECK (
        discount_value IS NULL OR discount_value > 0
    ),
    CONSTRAINT uq_promotion_products UNIQUE (promotion_id, product_id, variant_id)
);

-- Comments
COMMENT ON TABLE promotion_products IS 'Produk yang termasuk dalam promosi';
COMMENT ON COLUMN promotion_products.discount_type IS 'Override discount type dari promotion';
COMMENT ON COLUMN promotion_products.discount_value IS 'Override discount value';
COMMENT ON COLUMN promotion_products.is_bundle_main IS 'Produk utama dalam bundle';
COMMENT ON COLUMN promotion_products.is_bundle_bonus IS 'Produk bonus dalam bundle';
COMMENT ON COLUMN promotion_products.is_gift IS 'Produk hadiah gratis';

-- Indexes
CREATE INDEX idx_promotion_products_promotion_id ON promotion_products(promotion_id);
CREATE INDEX idx_promotion_products_product_id ON promotion_products(product_id);
CREATE INDEX idx_promotion_products_variant_id ON promotion_products(variant_id);
CREATE INDEX idx_promotion_products_sort ON promotion_products(promotion_id, sort_order);
```

### 5. flash_sales

Flash sale events dengan waktu terbatas dan diskon besar.

```sql
-- Create enum for flash sale status
CREATE TYPE flash_sale_status AS ENUM ('draft', 'scheduled', 'active', 'ended', 'cancelled');

-- Create flash_sales table
CREATE TABLE flash_sales (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Basic Info
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Schedule
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    
    -- Status
    status flash_sale_status NOT NULL DEFAULT 'draft',
    
    -- Media
    banner_url VARCHAR(500),
    banner_mobile_url VARCHAR(500),
    background_color VARCHAR(20) DEFAULT '#FF0000',
    text_color VARCHAR(20) DEFAULT '#FFFFFF',
    
    -- Display Settings
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    show_timer BOOLEAN NOT NULL DEFAULT TRUE,
    show_stock_progress BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Notification
    notify_before_minutes INTEGER DEFAULT 30,  -- Send notification before start
    is_notification_sent BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Rules
    max_items_per_user INTEGER DEFAULT 5,
    allow_cart BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Statistics (real-time updated)
    total_products INTEGER NOT NULL DEFAULT 0,
    total_stock INTEGER NOT NULL DEFAULT 0,
    total_sold INTEGER NOT NULL DEFAULT 0,
    total_revenue DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_visitors INTEGER NOT NULL DEFAULT 0,
    peak_concurrent_users INTEGER NOT NULL DEFAULT 0,
    
    -- Metadata
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT uq_flash_sales_slug UNIQUE (slug),
    CONSTRAINT chk_flash_sales_times CHECK (end_time > start_time),
    CONSTRAINT chk_flash_sales_notify_before CHECK (
        notify_before_minutes IS NULL OR notify_before_minutes >= 0
    )
);

-- Comments
COMMENT ON TABLE flash_sales IS 'Flash sale events dengan waktu terbatas';
COMMENT ON COLUMN flash_sales.show_timer IS 'Tampilkan countdown timer';
COMMENT ON COLUMN flash_sales.show_stock_progress IS 'Tampilkan progress bar stok';
COMMENT ON COLUMN flash_sales.notify_before_minutes IS 'Kirim notifikasi X menit sebelum mulai';
COMMENT ON COLUMN flash_sales.max_items_per_user IS 'Maksimal item per user per flash sale';
COMMENT ON COLUMN flash_sales.allow_cart IS 'Boleh checkout dengan produk non-flash sale';

-- Indexes
CREATE INDEX idx_flash_sales_slug ON flash_sales(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_flash_sales_status ON flash_sales(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_flash_sales_times ON flash_sales(start_time, end_time) WHERE deleted_at IS NULL;
CREATE INDEX idx_flash_sales_featured ON flash_sales(is_featured) 
    WHERE is_featured = TRUE AND status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_flash_sales_active ON flash_sales(status, start_time, end_time) 
    WHERE status IN ('scheduled', 'active') AND deleted_at IS NULL;
CREATE INDEX idx_flash_sales_created_at ON flash_sales(created_at DESC);
```

### 6. flash_sale_products

Produk dalam flash sale dengan stok terbatas dan harga spesial.

```sql
-- Create enum for flash sale product status
CREATE TYPE flash_sale_product_status AS ENUM ('active', 'sold_out', 'disabled');

-- Create flash_sale_products table
CREATE TABLE flash_sale_products (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key
    flash_sale_id UUID NOT NULL REFERENCES flash_sales(id) ON DELETE CASCADE,
    
    -- Product Reference (no FK constraint, cross-service)
    product_id UUID NOT NULL,   -- Reference ke product_db.products.id
    variant_id UUID,            -- Reference ke product_db.product_variants.id
    
    -- Pricing
    original_price DECIMAL(15, 2) NOT NULL,
    flash_price DECIMAL(15, 2) NOT NULL,
    discount_percentage DECIMAL(5, 2) NOT NULL,
    
    -- Stock
    stock_limit INTEGER NOT NULL,
    stock_sold INTEGER NOT NULL DEFAULT 0,
    stock_reserved INTEGER NOT NULL DEFAULT 0,  -- Reserved during checkout
    
    -- User Limit
    max_per_user INTEGER NOT NULL DEFAULT 1,
    
    -- Display
    sort_order INTEGER NOT NULL DEFAULT 0,
    highlight_badge VARCHAR(50),  -- e.g., "HOT", "BEST DEAL"
    
    -- Status
    status flash_sale_product_status NOT NULL DEFAULT 'active',
    
    -- Statistics
    view_count INTEGER NOT NULL DEFAULT 0,
    cart_add_count INTEGER NOT NULL DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_flash_sale_products_price CHECK (
        flash_price > 0 AND flash_price < original_price
    ),
    CONSTRAINT chk_flash_sale_products_discount CHECK (
        discount_percentage > 0 AND discount_percentage <= 100
    ),
    CONSTRAINT chk_flash_sale_products_stock CHECK (stock_limit > 0),
    CONSTRAINT chk_flash_sale_products_max_per_user CHECK (max_per_user > 0),
    CONSTRAINT uq_flash_sale_products UNIQUE (flash_sale_id, product_id, variant_id)
);

-- Comments
COMMENT ON TABLE flash_sale_products IS 'Produk dalam flash sale dengan stok terbatas';
COMMENT ON COLUMN flash_sale_products.original_price IS 'Harga normal produk';
COMMENT ON COLUMN flash_sale_products.flash_price IS 'Harga flash sale';
COMMENT ON COLUMN flash_sale_products.stock_limit IS 'Jumlah stok untuk flash sale';
COMMENT ON COLUMN flash_sale_products.stock_reserved IS 'Stok di-reserve saat checkout';
COMMENT ON COLUMN flash_sale_products.max_per_user IS 'Maksimal pembelian per user';
COMMENT ON COLUMN flash_sale_products.highlight_badge IS 'Badge highlight (HOT, BEST DEAL)';

-- Indexes
CREATE INDEX idx_flash_sale_products_flash_sale_id ON flash_sale_products(flash_sale_id);
CREATE INDEX idx_flash_sale_products_product_id ON flash_sale_products(product_id);
CREATE INDEX idx_flash_sale_products_variant_id ON flash_sale_products(variant_id);
CREATE INDEX idx_flash_sale_products_status ON flash_sale_products(flash_sale_id, status);
CREATE INDEX idx_flash_sale_products_sort ON flash_sale_products(flash_sale_id, sort_order);
CREATE INDEX idx_flash_sale_products_discount ON flash_sale_products(discount_percentage DESC);
CREATE INDEX idx_flash_sale_products_available ON flash_sale_products(flash_sale_id, status) 
    WHERE status = 'active';
```

### 7. banners

Banner promosi untuk homepage dan halaman lain.

```sql
-- Create enum for banner position
CREATE TYPE banner_position AS ENUM ('hero', 'carousel', 'sidebar', 'footer', 'popup', 'category', 'product');
CREATE TYPE banner_status AS ENUM ('draft', 'scheduled', 'active', 'ended', 'disabled');
CREATE TYPE banner_target_type AS ENUM ('all', 'new_user', 'registered', 'segment', 'premium');

-- Create banners table
CREATE TABLE banners (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Content
    title VARCHAR(255) NOT NULL,
    subtitle VARCHAR(500),
    description TEXT,
    
    -- Media
    image_url VARCHAR(500) NOT NULL,
    image_mobile_url VARCHAR(500),
    image_alt VARCHAR(255),
    video_url VARCHAR(500),
    
    -- Link
    link_url VARCHAR(500),
    link_target VARCHAR(20) DEFAULT '_self',  -- _self, _blank
    link_type VARCHAR(50),  -- product, category, promotion, flash_sale, external
    
    -- Position & Display
    position banner_position NOT NULL DEFAULT 'hero',
    sort_order INTEGER NOT NULL DEFAULT 0,
    
    -- Schedule
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    
    -- Status
    status banner_status NOT NULL DEFAULT 'draft',
    
    -- Targeting
    target_type banner_target_type NOT NULL DEFAULT 'all',
    target_ids JSONB DEFAULT '[]',  -- User segment IDs or specific user IDs
    
    -- Geographic Targeting
    target_regions JSONB DEFAULT '[]',
    target_countries JSONB DEFAULT '[]',
    
    -- Device Targeting
    target_devices JSONB DEFAULT '["desktop", "mobile", "tablet"]',
    
    -- Style
    background_color VARCHAR(20),
    text_color VARCHAR(20),
    overlay_opacity DECIMAL(3, 2) DEFAULT 0,  -- 0.0 to 1.0
    custom_css TEXT,
    
    -- Animation
    animation_type VARCHAR(50),  -- fade, slide, zoom
    animation_duration INTEGER DEFAULT 500,  -- milliseconds
    
    -- Popup specific (for popup position)
    popup_trigger VARCHAR(50),  -- immediate, scroll, exit_intent, time_delay
    popup_delay_seconds INTEGER DEFAULT 0,
    popup_show_frequency VARCHAR(50) DEFAULT 'once_per_session',  -- always, once_per_session, once_per_day
    popup_dismiss_cookie_days INTEGER DEFAULT 7,
    
    -- Statistics
    impression_count INTEGER NOT NULL DEFAULT 0,
    click_count INTEGER NOT NULL DEFAULT 0,
    close_count INTEGER DEFAULT 0,  -- For popup banners
    
    -- Metadata
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_banners_dates CHECK (
        start_date IS NULL OR end_date IS NULL OR end_date > start_date
    ),
    CONSTRAINT chk_banners_overlay CHECK (
        overlay_opacity >= 0 AND overlay_opacity <= 1
    )
);

-- Comments
COMMENT ON TABLE banners IS 'Banner promosi untuk berbagai posisi di website';
COMMENT ON COLUMN banners.position IS 'Posisi banner: hero, carousel, sidebar, footer, popup, category, product';
COMMENT ON COLUMN banners.link_type IS 'Tipe link: product, category, promotion, flash_sale, external';
COMMENT ON COLUMN banners.target_type IS 'Target audience: all, new_user, registered, segment, premium';
COMMENT ON COLUMN banners.target_ids IS 'Array segment ID atau user ID spesifik';
COMMENT ON COLUMN banners.popup_trigger IS 'Trigger popup: immediate, scroll, exit_intent, time_delay';
COMMENT ON COLUMN banners.popup_show_frequency IS 'Frekuensi tampil: always, once_per_session, once_per_day';
COMMENT ON COLUMN banners.impression_count IS 'Jumlah impressions';
COMMENT ON COLUMN banners.click_count IS 'Jumlah clicks';

-- Indexes
CREATE INDEX idx_banners_position ON banners(position) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_status ON banners(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_dates ON banners(start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_sort ON banners(position, sort_order) 
    WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_banners_active ON banners(status, start_date, end_date, position) 
    WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_banners_target_type ON banners(target_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_created_at ON banners(created_at DESC);

-- GIN index for JSONB
CREATE INDEX idx_banners_target_ids ON banners USING gin(target_ids) WHERE deleted_at IS NULL;
```

### 8. vouchers

Voucher spesifik untuk user tertentu (welcome voucher, referral, loyalty, dll).

```sql
-- Create enum types
CREATE TYPE voucher_type AS ENUM ('percentage', 'fixed', 'shipping', 'cashback');
CREATE TYPE voucher_source AS ENUM ('welcome', 'referral', 'loyalty', 'campaign', 'manual', 'birthday', 'anniversary');
CREATE TYPE voucher_status AS ENUM ('active', 'used', 'expired', 'cancelled');

-- Create vouchers table
CREATE TABLE vouchers (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Code
    code VARCHAR(50) NOT NULL,
    
    -- Owner (no FK constraint, cross-service)
    user_id UUID NOT NULL,  -- Reference ke auth_db.users.id
    
    -- Basic Info
    name VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Type & Value
    type voucher_type NOT NULL DEFAULT 'percentage',
    value DECIMAL(15, 2) NOT NULL,
    max_discount DECIMAL(15, 2),
    
    -- Requirements
    min_order_value DECIMAL(15, 2) DEFAULT 0,
    applicable_product_ids JSONB DEFAULT '[]',
    applicable_category_ids JSONB DEFAULT '[]',
    applicable_vendor_ids JSONB DEFAULT '[]',
    
    -- Source
    source voucher_source NOT NULL DEFAULT 'manual',
    source_ref_id UUID,  -- Reference ID (e.g., referral_id, loyalty_point_id)
    
    -- Validity Period
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    
    -- Status
    status voucher_status NOT NULL DEFAULT 'active',
    
    -- Usage Tracking
    used_at TIMESTAMPTZ,
    order_id UUID,  -- Order where voucher was used
    
    -- Additional Benefits
    bonus_points INTEGER DEFAULT 0,  -- Bonus loyalty points when used
    cashback_amount DECIMAL(15, 2) DEFAULT 0,
    
    -- Metadata
    created_by UUID,  -- Admin who created (if manual)
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_vouchers_code UNIQUE (code),
    CONSTRAINT chk_vouchers_value CHECK (value > 0),
    CONSTRAINT chk_vouchers_percentage CHECK (
        type != 'percentage' OR value <= 100
    ),
    CONSTRAINT chk_vouchers_max_discount CHECK (
        max_discount IS NULL OR max_discount > 0
    ),
    CONSTRAINT chk_vouchers_dates CHECK (end_date > start_date)
);

-- Comments
COMMENT ON TABLE vouchers IS 'Voucher spesifik untuk user tertentu';
COMMENT ON COLUMN vouchers.code IS 'Kode voucher unik';
COMMENT ON COLUMN vouchers.user_id IS 'Owner voucher';
COMMENT ON COLUMN vouchers.type IS 'Tipe diskon: percentage, fixed, shipping, cashback';
COMMENT ON COLUMN vouchers.source IS 'Sumber voucher: welcome, referral, loyalty, campaign, manual, birthday';
COMMENT ON COLUMN vouchers.source_ref_id IS 'Reference ID sumber (referral_id, loyalty_point_id)';
COMMENT ON COLUMN vouchers.bonus_points IS 'Bonus loyalty points saat voucher digunakan';
COMMENT ON COLUMN vouchers.cashback_amount IS 'Cashback yang diberikan setelah pembelian';

-- Indexes
CREATE INDEX idx_vouchers_code ON vouchers(code);
CREATE INDEX idx_vouchers_user_id ON vouchers(user_id);
CREATE INDEX idx_vouchers_status ON vouchers(user_id, status);
CREATE INDEX idx_vouchers_dates ON vouchers(start_date, end_date);
CREATE INDEX idx_vouchers_source ON vouchers(source);
CREATE INDEX idx_vouchers_active ON vouchers(user_id, status, end_date) 
    WHERE status = 'active';
CREATE INDEX idx_vouchers_created_at ON vouchers(created_at DESC);

-- GIN indexes for JSONB
CREATE INDEX idx_vouchers_applicable_products ON vouchers USING gin(applicable_product_ids);
CREATE INDEX idx_vouchers_applicable_categories ON vouchers USING gin(applicable_category_ids);
CREATE INDEX idx_vouchers_applicable_vendors ON vouchers USING gin(applicable_vendor_ids);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
-- Create function (if not exists)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply to tables
CREATE TRIGGER trigger_coupons_updated_at
    BEFORE UPDATE ON coupons
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_promotions_updated_at
    BEFORE UPDATE ON promotions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_promotion_products_updated_at
    BEFORE UPDATE ON promotion_products
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_flash_sales_updated_at
    BEFORE UPDATE ON flash_sales
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_flash_sale_products_updated_at
    BEFORE UPDATE ON flash_sale_products
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_banners_updated_at
    BEFORE UPDATE ON banners
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_vouchers_updated_at
    BEFORE UPDATE ON vouchers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Update coupon usage count

```sql
CREATE OR REPLACE FUNCTION update_coupon_usage_count()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE coupons
    SET usage_count = usage_count + 1,
        updated_at = NOW()
    WHERE id = NEW.coupon_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_coupon_usage_count
    AFTER INSERT ON coupon_usages
    FOR EACH ROW
    EXECUTE FUNCTION update_coupon_usage_count();
```

### 3. Update flash sale stock and statistics

```sql
CREATE OR REPLACE FUNCTION update_flash_sale_stock()
RETURNS TRIGGER AS $$
BEGIN
    -- Update flash sale total statistics
    UPDATE flash_sales
    SET total_sold = (
        SELECT COALESCE(SUM(stock_sold), 0)
        FROM flash_sale_products
        WHERE flash_sale_id = NEW.flash_sale_id
    ),
    total_products = (
        SELECT COUNT(*)
        FROM flash_sale_products
        WHERE flash_sale_id = NEW.flash_sale_id
    ),
    total_stock = (
        SELECT COALESCE(SUM(stock_limit), 0)
        FROM flash_sale_products
        WHERE flash_sale_id = NEW.flash_sale_id
    ),
    updated_at = NOW()
    WHERE id = NEW.flash_sale_id;
    
    -- Update product status if sold out
    IF NEW.stock_sold >= NEW.stock_limit THEN
        NEW.status := 'sold_out';
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_flash_sale_product_stock
    BEFORE UPDATE ON flash_sale_products
    FOR EACH ROW
    EXECUTE FUNCTION update_flash_sale_stock();
```

### 4. Auto-update promotion status

```sql
CREATE OR REPLACE FUNCTION update_promotion_status()
RETURNS void AS $$
BEGIN
    -- Update promotions to 'active' when start_date reached
    UPDATE promotions
    SET status = 'active',
        updated_at = NOW()
    WHERE status = 'scheduled'
      AND start_date <= NOW()
      AND end_date > NOW();
    
    -- Update promotions to 'ended' when end_date reached
    UPDATE promotions
    SET status = 'ended',
        updated_at = NOW()
    WHERE status = 'active'
      AND end_date <= NOW();
END;
$$ LANGUAGE plpgsql;

-- Similar for flash sales
CREATE OR REPLACE FUNCTION update_flash_sale_status()
RETURNS void AS $$
BEGIN
    -- Update flash sales to 'active'
    UPDATE flash_sales
    SET status = 'active',
        updated_at = NOW()
    WHERE status = 'scheduled'
      AND start_time <= NOW()
      AND end_time > NOW();
    
    -- Update flash sales to 'ended'
    UPDATE flash_sales
    SET status = 'ended',
        updated_at = NOW()
    WHERE status = 'active'
      AND end_time <= NOW();
END;
$$ LANGUAGE plpgsql;

-- Similar for banners
CREATE OR REPLACE FUNCTION update_banner_status()
RETURNS void AS $$
BEGIN
    -- Update banners to 'active'
    UPDATE banners
    SET status = 'active',
        updated_at = NOW()
    WHERE status = 'scheduled'
      AND (start_date IS NULL OR start_date <= NOW())
      AND (end_date IS NULL OR end_date > NOW());
    
    -- Update banners to 'ended'
    UPDATE banners
    SET status = 'ended',
        updated_at = NOW()
    WHERE status = 'active'
      AND end_date IS NOT NULL
      AND end_date <= NOW();
END;
$$ LANGUAGE plpgsql;

-- Similar for coupons
CREATE OR REPLACE FUNCTION update_coupon_status()
RETURNS void AS $$
BEGIN
    -- Update coupons to 'expired'
    UPDATE coupons
    SET status = 'expired',
        updated_at = NOW()
    WHERE status = 'active'
      AND end_date <= NOW();
END;
$$ LANGUAGE plpgsql;

-- Similar for vouchers
CREATE OR REPLACE FUNCTION update_voucher_status()
RETURNS void AS $$
BEGIN
    -- Update vouchers to 'expired'
    UPDATE vouchers
    SET status = 'expired',
        updated_at = NOW()
    WHERE status = 'active'
      AND end_date <= NOW();
END;
$$ LANGUAGE plpgsql;
```

### 5. Calculate flash sale discount percentage

```sql
CREATE OR REPLACE FUNCTION calculate_flash_sale_discount()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.original_price > 0 AND NEW.flash_price > 0 THEN
        NEW.discount_percentage := ROUND(
            ((NEW.original_price - NEW.flash_price) / NEW.original_price) * 100, 
            2
        );
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_calculate_flash_sale_discount
    BEFORE INSERT OR UPDATE ON flash_sale_products
    FOR EACH ROW
    EXECUTE FUNCTION calculate_flash_sale_discount();
```

### 6. Generate unique voucher code

```sql
CREATE OR REPLACE FUNCTION generate_voucher_code(
    p_prefix VARCHAR DEFAULT 'VCH',
    p_length INTEGER DEFAULT 8
)
RETURNS VARCHAR AS $$
DECLARE
    v_code VARCHAR;
    v_exists BOOLEAN;
    v_chars VARCHAR := 'ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789';
BEGIN
    LOOP
        -- Generate random code
        v_code := p_prefix || UPPER(SUBSTRING(MD5(RANDOM()::TEXT) FROM 1 FOR p_length));
        
        -- Check if exists
        SELECT EXISTS(SELECT 1 FROM vouchers WHERE code = v_code) INTO v_exists;
        
        IF NOT v_exists THEN
            RETURN v_code;
        END IF;
    END LOOP;
END;
$$ LANGUAGE plpgsql;

-- Example usage:
-- INSERT INTO vouchers (code, user_id, name, type, value, start_date, end_date)
-- VALUES (generate_voucher_code('WLC'), 'user-uuid', 'Welcome Voucher', 'percentage', 10, NOW(), NOW() + INTERVAL '30 days');
```

### 7. Cleanup expired records

```sql
CREATE OR REPLACE FUNCTION cleanup_promotion_data()
RETURNS void AS $$
BEGIN
    -- Delete old coupon usages (keep 1 year)
    DELETE FROM coupon_usages
    WHERE created_at < NOW() - INTERVAL '1 year';
    
    -- Archive old promotions (soft delete, set status)
    UPDATE promotions
    SET deleted_at = NOW()
    WHERE status = 'ended'
      AND end_date < NOW() - INTERVAL '6 months'
      AND deleted_at IS NULL;
    
    -- Archive old flash sales
    UPDATE flash_sales
    SET deleted_at = NOW()
    WHERE status = 'ended'
      AND end_time < NOW() - INTERVAL '3 months'
      AND deleted_at IS NULL;
    
    -- Archive old banners
    UPDATE banners
    SET deleted_at = NOW()
    WHERE status = 'ended'
      AND (end_date IS NULL OR end_date < NOW() - INTERVAL '3 months')
      AND deleted_at IS NULL;
    
    -- Delete old used/expired vouchers (keep 3 months for history)
    DELETE FROM vouchers
    WHERE status IN ('used', 'expired', 'cancelled')
      AND updated_at < NOW() - INTERVAL '3 months';
END;
$$ LANGUAGE plpgsql;
```

---

## 📊 Views

### 1. Active Coupons View

```sql
CREATE VIEW v_active_coupons AS
SELECT 
    c.id,
    c.code,
    c.name,
    c.type,
    c.value,
    c.max_discount,
    c.min_order_value,
    c.usage_limit,
    c.usage_count,
    c.usage_limit - c.usage_count AS remaining_usage,
    c.usage_per_user,
    c.applicable_type,
    c.start_date,
    c.end_date,
    c.is_first_purchase,
    EXTRACT(EPOCH FROM (c.end_date - NOW()))/3600 AS hours_remaining,
    CASE 
        WHEN c.usage_limit IS NOT NULL AND c.usage_count >= c.usage_limit THEN 'limit_reached'
        WHEN c.end_date <= NOW() THEN 'expired'
        WHEN c.start_date > NOW() THEN 'not_started'
        ELSE 'valid'
    END AS validity_status
FROM coupons c
WHERE c.status = 'active'
  AND c.deleted_at IS NULL
  AND c.start_date <= NOW()
  AND c.end_date > NOW();
```

### 2. User Available Vouchers View

```sql
CREATE VIEW v_user_available_vouchers AS
SELECT 
    v.id,
    v.code,
    v.user_id,
    v.name,
    v.description,
    v.type,
    v.value,
    v.max_discount,
    v.min_order_value,
    v.source,
    v.start_date,
    v.end_date,
    v.bonus_points,
    v.cashback_amount,
    EXTRACT(EPOCH FROM (v.end_date - NOW()))/3600 AS hours_remaining,
    v.created_at
FROM vouchers v
WHERE v.status = 'active'
  AND v.start_date <= NOW()
  AND v.end_date > NOW()
ORDER BY v.end_date ASC;
```

### 3. Active Flash Sales View

```sql
CREATE VIEW v_active_flash_sales AS
SELECT 
    fs.id,
    fs.name,
    fs.slug,
    fs.description,
    fs.start_time,
    fs.end_time,
    fs.banner_url,
    fs.banner_mobile_url,
    fs.is_featured,
    fs.max_items_per_user,
    fs.total_products,
    fs.total_stock,
    fs.total_sold,
    CASE WHEN fs.total_stock > 0 
         THEN ROUND((fs.total_sold::DECIMAL / fs.total_stock) * 100, 2)
         ELSE 0 END AS sold_percentage,
    fs.total_revenue,
    fs.total_visitors,
    EXTRACT(EPOCH FROM (fs.end_time - NOW()))/3600 AS hours_remaining,
    CASE 
        WHEN fs.status = 'scheduled' THEN 
            EXTRACT(EPOCH FROM (fs.start_time - NOW()))/3600
        ELSE 0 
    END AS hours_until_start
FROM flash_sales fs
WHERE fs.status IN ('scheduled', 'active')
  AND fs.deleted_at IS NULL
  AND fs.end_time > NOW()
ORDER BY 
    CASE fs.status 
        WHEN 'active' THEN 0 
        WHEN 'scheduled' THEN 1 
    END,
    fs.start_time ASC;
```

### 4. Flash Sale Products with Details View

```sql
CREATE VIEW v_flash_sale_products AS
SELECT 
    fsp.id,
    fsp.flash_sale_id,
    fs.name AS flash_sale_name,
    fs.status AS flash_sale_status,
    fs.end_time,
    fsp.product_id,
    fsp.variant_id,
    fsp.original_price,
    fsp.flash_price,
    fsp.discount_percentage,
    fsp.stock_limit,
    fsp.stock_sold,
    fsp.stock_reserved,
    fsp.stock_limit - fsp.stock_sold - fsp.stock_reserved AS stock_available,
    fsp.max_per_user,
    fsp.sort_order,
    fsp.highlight_badge,
    fsp.status,
    CASE 
        WHEN fsp.status = 'sold_out' THEN 'sold_out'
        WHEN fsp.stock_limit - fsp.stock_sold - fsp.stock_reserved <= 0 THEN 'sold_out'
        WHEN fs.status != 'active' THEN 'inactive'
        ELSE 'available'
    END AS availability_status
FROM flash_sale_products fsp
JOIN flash_sales fs ON fsp.flash_sale_id = fs.id
WHERE fs.deleted_at IS NULL
ORDER BY fsp.sort_order, fsp.discount_percentage DESC;
```

### 5. Active Promotions View

```sql
CREATE VIEW v_active_promotions AS
SELECT 
    p.id,
    p.name,
    p.slug,
    p.description,
    p.type,
    p.discount_type,
    p.discount_value,
    p.max_discount,
    p.min_order_value,
    p.start_date,
    p.end_date,
    p.banner_url,
    p.banner_mobile_url,
    p.is_featured,
    p.show_countdown,
    p.badge_text,
    p.total_views,
    p.total_participations,
    p.total_revenue,
    p.total_discount_given,
    EXTRACT(EPOCH FROM (p.end_date - NOW()))/3600 AS hours_remaining,
    (SELECT COUNT(*) FROM promotion_products pp WHERE pp.promotion_id = p.id) AS product_count
FROM promotions p
WHERE p.status = 'active'
  AND p.deleted_at IS NULL
  AND p.start_date <= NOW()
  AND p.end_date > NOW()
ORDER BY p.is_featured DESC, p.start_date DESC;
```

### 6. Active Banners View

```sql
CREATE VIEW v_active_banners AS
SELECT 
    b.id,
    b.title,
    b.subtitle,
    b.image_url,
    b.image_mobile_url,
    b.link_url,
    b.link_target,
    b.link_type,
    b.position,
    b.sort_order,
    b.target_type,
    b.target_devices,
    b.impression_count,
    b.click_count,
    CASE 
        WHEN b.impression_count > 0 
        THEN ROUND((b.click_count::DECIMAL / b.impression_count) * 100, 2)
        ELSE 0 
    END AS ctr_percentage,
    b.popup_trigger,
    b.popup_delay_seconds,
    b.popup_show_frequency
FROM banners b
WHERE b.status = 'active'
  AND b.deleted_at IS NULL
  AND (b.start_date IS NULL OR b.start_date <= NOW())
  AND (b.end_date IS NULL OR b.end_date > NOW())
ORDER BY b.position, b.sort_order;
```

### 7. Coupon Statistics View

```sql
CREATE VIEW v_coupon_statistics AS
SELECT 
    c.id,
    c.code,
    c.name,
    c.type,
    c.value,
    c.status,
    c.usage_limit,
    c.usage_count,
    c.usage_per_user,
    c.start_date,
    c.end_date,
    -- Usage stats
    COUNT(cu.id) AS total_transactions,
    SUM(cu.discount_amount) AS total_discount_given,
    AVG(cu.discount_amount) AS avg_discount,
    AVG(cu.order_value) AS avg_order_value,
    -- Unique users
    COUNT(DISTINCT cu.user_id) AS unique_users,
    -- Date range stats
    MIN(cu.used_at) AS first_used_at,
    MAX(cu.used_at) AS last_used_at
FROM coupons c
LEFT JOIN coupon_usages cu ON c.id = cu.coupon_id
WHERE c.deleted_at IS NULL
GROUP BY c.id, c.code, c.name, c.type, c.value, c.status, 
         c.usage_limit, c.usage_count, c.usage_per_user, 
         c.start_date, c.end_date
ORDER BY c.created_at DESC;
```

### 8. Promotion Performance View

```sql
CREATE VIEW v_promotion_performance AS
SELECT 
    p.id,
    p.name,
    p.slug,
    p.type,
    p.status,
    p.start_date,
    p.end_date,
    -- Product stats
    (SELECT COUNT(*) FROM promotion_products pp WHERE pp.promotion_id = p.id) AS product_count,
    -- Revenue stats
    p.total_revenue,
    p.total_discount_given,
    p.total_participations,
    p.total_views,
    -- Conversion
    CASE 
        WHEN p.total_views > 0 
        THEN ROUND((p.total_participations::DECIMAL / p.total_views) * 100, 2)
        ELSE 0 
    END AS conversion_rate,
    -- ROI (Revenue / Discount)
    CASE 
        WHEN p.total_discount_given > 0 
        THEN ROUND(p.total_revenue / p.total_discount_given, 2)
        ELSE 0 
    END AS roi_ratio
FROM promotions p
WHERE p.deleted_at IS NULL
ORDER BY p.total_revenue DESC NULLS LAST;
```

---

## 📈 Index Analysis

### Query Patterns & Index Recommendations

| Query Pattern | Recommended Index | Reason |
|--------------|-------------------|--------|
| Validate coupon by code | `idx_coupons_code` | Fast code lookup |
| List active coupons | `idx_coupons_active` | Composite filter for active status |
| Check user coupon usage | `idx_coupon_usages_user_coupon` | User + coupon lookup |
| Get active flash sales | `idx_flash_sales_active` | Time range + status filter |
| Flash sale product lookup | `idx_flash_sale_products_available` | Fast product availability check |
| Active promotions list | `idx_promotions_active` | Status + date filter |
| Banner by position | `idx_banners_active` | Position + status + dates |
| User vouchers | `idx_vouchers_active` | User + status + expiry |

### Performance Considerations

```sql
-- For high-traffic flash sales, consider:
-- 1. Connection pooling at application level
-- 2. Read replicas for product queries
-- 3. Redis caching for flash sale products
-- 4. Optimistic locking for stock reservation

-- Example: Create covering index for common flash sale query
CREATE INDEX idx_flash_sale_products_covering ON flash_sale_products(
    flash_sale_id, product_id, variant_id, status, flash_price, stock_sold, stock_limit
) WHERE status = 'active';

-- For coupon validation (most frequent query)
CREATE INDEX idx_coupons_validation ON coupons(
    code, status, start_date, end_date, usage_limit, usage_count
) WHERE deleted_at IS NULL;
```

---

## 🔐 Security Considerations

### 1. Coupon Code Generation

```go
// Di application layer (Go)
import (
    "crypto/rand"
    "encoding/hex"
    "strings"
)

// Generate secure coupon code
func GenerateCouponCode(prefix string, length int) (string, error) {
    bytes := make([]byte, (length+1)/2)
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    code := hex.EncodeToString(bytes)
    return strings.ToUpper(prefix + code[:length]), nil
}

// Validate coupon code format
func ValidateCouponCode(code string) bool {
    matched, _ := regexp.MatchString("^[A-Z0-9]{6,20}$", code)
    return matched
}
```

### 2. Voucher Code Hashing (for sensitive vouchers)

```sql
-- For high-value vouchers, store hashed code
-- Similar to token hashing pattern

CREATE TABLE secure_voucher_codes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    voucher_id UUID NOT NULL REFERENCES vouchers(id) ON DELETE CASCADE,
    code_hash VARCHAR(255) NOT NULL UNIQUE,  -- SHA256 hash
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index
CREATE INDEX idx_secure_voucher_codes_hash ON secure_voucher_codes(code_hash);
```

### 3. Rate Limiting for Coupon Validation

```sql
-- Track validation attempts
CREATE TABLE coupon_validation_attempts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL,
    ip_address VARCHAR(45) NOT NULL,
    user_id UUID,
    is_valid BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for rate limiting
CREATE INDEX idx_coupon_validation_rate ON coupon_validation_attempts(
    ip_address, created_at
) WHERE created_at > NOW() - INTERVAL '1 hour';

-- Cleanup old attempts
CREATE OR REPLACE FUNCTION cleanup_validation_attempts()
RETURNS void AS $$
BEGIN
    DELETE FROM coupon_validation_attempts
    WHERE created_at < NOW() - INTERVAL '24 hours';
END;
$$ LANGUAGE plpgsql;
```

---

## 🧪 Sample Data

```sql
-- Insert sample coupons
INSERT INTO coupons (code, name, description, type, value, max_discount, min_order_value, usage_limit, usage_per_user, applicable_type, start_date, end_date, status, is_public) VALUES
('HEMAT50K', 'Diskon Rp 50.000', 'Diskon tetap Rp 50.000 untuk pembelian minimal Rp 200.000', 'fixed', 50000, NULL, 200000, 1000, 1, 'all', NOW(), NOW() + INTERVAL '30 days', 'active', TRUE),
('NEWUSER20', 'New User 20% Off', 'Diskon 20% untuk pengguna baru, maks Rp 100.000', 'percentage', 20, 100000, 100000, 5000, 1, 'all', NOW(), NOW() + INTERVAL '90 days', 'active', TRUE),
('FREESHIP', 'Gratis Ongkir', 'Gratis ongkir untuk semua pengguna', 'shipping', 0, 50000, 75000, NULL, 3, 'all', NOW(), NOW() + INTERVAL '60 days', 'active', TRUE);

-- Insert sample promotion
INSERT INTO promotions (name, slug, description, type, discount_type, discount_value, max_discount, start_date, end_date, status, banner_url, is_featured) VALUES
('Ramadan Sale', 'ramadan-sale', 'Promo spesial bulan Ramadan diskon hingga 50%', 'discount', 'percentage', 20, 500000, NOW(), NOW() + INTERVAL '30 days', 'active', 'https://storage.example.com/banners/ramadan.jpg', TRUE);

-- Insert sample flash sale
INSERT INTO flash_sales (name, slug, description, start_time, end_time, status, banner_url, is_featured, max_items_per_user) VALUES
('Flash Sale Akhir Tahun', 'flash-sale-akhir-tahun', 'Flash sale akhir tahun dengan diskon hingga 70%', NOW(), NOW() + INTERVAL '24 hours', 'active', 'https://storage.example.com/banners/flash-sale.jpg', TRUE, 3);

-- Insert sample flash sale products
INSERT INTO flash_sale_products (flash_sale_id, product_id, original_price, flash_price, stock_limit, max_per_user, status) VALUES
('flash-sale-uuid', 'product-uuid-1', 500000, 250000, 100, 2, 'active'),
('flash-sale-uuid', 'product-uuid-2', 750000, 450000, 50, 1, 'active');

-- Insert sample banners
INSERT INTO banners (title, subtitle, image_url, image_mobile_url, link_url, position, sort_order, status, start_date, end_date) VALUES
('Promo Akhir Tahun', 'Diskon hingga 70% untuk semua produk', 'https://storage.example.com/banners/promo-desktop.jpg', 'https://storage.example.com/banners/promo-mobile.jpg', '/promotions/akhir-tahun', 'hero', 1, 'active', NOW(), NOW() + INTERVAL '30 days'),
('Download App', 'Dapatkan voucher Rp 100.000', 'https://storage.example.com/banners/app-desktop.jpg', 'https://storage.example.com/banners/app-mobile.jpg', '/app', 'carousel', 1, 'active', NOW(), NOW() + INTERVAL '90 days');

-- Insert sample voucher for user
INSERT INTO vouchers (code, user_id, name, description, type, value, max_discount, min_order_value, source, start_date, end_date, status) VALUES
('WLC-ABC123', 'user-uuid-1', 'Welcome Voucher', 'Selamat datang! Nikmati diskon 15%', 'percentage', 15, 100000, 100000, 'welcome', NOW(), NOW() + INTERVAL '30 days', 'active');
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

-- Coupon usage statistics
SELECT 
    c.code,
    c.name,
    COUNT(cu.id) AS total_uses,
    SUM(cu.discount_amount) AS total_discount,
    AVG(cu.order_value) AS avg_order_value
FROM coupons c
LEFT JOIN coupon_usages cu ON c.id = cu.coupon_id
WHERE c.deleted_at IS NULL
GROUP BY c.id, c.code, c.name
ORDER BY total_uses DESC
LIMIT 10;

-- Flash sale performance
SELECT 
    fs.name,
    fs.total_products,
    fs.total_stock,
    fs.total_sold,
    ROUND((fs.total_sold::DECIMAL / NULLIF(fs.total_stock, 0)) * 100, 2) AS sell_through_rate,
    fs.total_revenue,
    fs.total_visitors
FROM flash_sales fs
WHERE fs.deleted_at IS NULL
ORDER BY fs.start_time DESC
LIMIT 10;
```

---

## 🔄 Integration Events

### Outbox Pattern Events

```sql
-- Events published by Promotion Service
-- These are stored in transaction_db.outbox_events

-- Event Types:
-- 1. coupon.created
-- 2. coupon.used
-- 3. promotion.started
-- 4. promotion.ended
-- 5. flash_sale.started
-- 6. flash_sale.ended
-- 7. flash_sale.product_sold_out
-- 8. voucher.assigned
-- 9. voucher.used
-- 10. banner.displayed
-- 11. banner.clicked

-- Example event payload:
-- {
--   "event_type": "coupon.used",
--   "event_id": "uuid",
--   "aggregate_id": "coupon-id",
--   "aggregate_type": "coupon",
--   "payload": {
--     "coupon_id": "uuid",
--     "user_id": "uuid",
--     "order_id": "uuid",
--     "discount_amount": 50000,
--     "used_at": "2025-01-18T10:00:00Z"
--   },
--   "created_at": "2025-01-18T10:00:00Z"
-- }
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [06-transaction-database.md](./06-transaction-database.md)
- [09-notification-database.md](./09-notification-database.md)
