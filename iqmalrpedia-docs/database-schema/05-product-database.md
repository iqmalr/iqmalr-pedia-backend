# IqmalrPedia - Product Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `product_db` |
| Service | Product Service |
| Port | 5436 |
| Purpose | Products, variants, images, categories, reviews, outbox pattern |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `categories` | Kategori produk dengan hierarchy (parent_id) |
| `products` | Master produk |
| `product_variants` | Varian produk (warna, ukuran, dll) |
| `product_images` | Gambar produk |
| `product_attributes` | Atribut tambahan produk (key-value pairs) |
| `product_reviews` | Review dari customer |
| `product_review_images` | Gambar review |
| `product_review_helpful` | Tracking review helpful votes |
| `outbox_events` | Outbox pattern untuk event-driven architecture |

---

## 📊 Entity Relationship Diagram

```
┌───────────────────────────────────────────────────────────────────────────────────────┐
│                                    product_db ERD                                      │
├───────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                        │
│  ┌────────────────────────────────────────────────────────────┐                        │
│  │                        categories                           │                        │
│  ├────────────────────────────────────────────────────────────┤                        │
│  │ PK  id              UUID                                    │                        │
│  │ FK  parent_id       UUID (self-ref)                         │                        │
│  │     name            VARCHAR(255)                            │                        │
│  │     slug            VARCHAR(255) UNIQUE                     │                        │
│  │     description     TEXT                                    │                        │
│  │     icon_url        VARCHAR(500)                            │                        │
│  │     image_url       VARCHAR(500)                            │                        │
│  │     level           INTEGER                                 │                        │
│  │     path            VARCHAR(1000)                           │                        │
│  │     position        INTEGER                                 │                        │
│  │     is_active       BOOLEAN                                 │                        │
│  │     is_featured     BOOLEAN                                 │                        │
│  │     metadata        JSONB                                   │                        │
│  │     created_at      TIMESTAMPTZ                             │                        │
│  │     updated_at      TIMESTAMPTZ                             │                        │
│  │     deleted_at      TIMESTAMPTZ                             │                        │
│  └───────────────────────────┬────────────────────────────────┘                        │
│                              │                                                         │
│                              │ 1:N                                                     │
│                              │                                                         │
│  ┌───────────────────────────▼────────────────────────────────┐                        │
│  │                         products                            │                        │
│  ├────────────────────────────────────────────────────────────┤                        │
│  │ PK  id              UUID                                    │                        │
│  │ FK  category_id     UUID                                    │                        │
│  │ FK  vendor_id       UUID (ref vendor_db.vendor_stores)      │                        │
│  │     name            VARCHAR(255)                            │                        │
│  │     slug            VARCHAR(255)                            │                        │
│  │     sku             VARCHAR(100)                            │                        │
│  │     description     TEXT                                    │                        │
│  │     short_desc      VARCHAR(500)                            │                        │
│  │     price           DECIMAL(15,2)                           │                        │
│  │     compare_price   DECIMAL(15,2)                           │                        │
│  │     cost_price      DECIMAL(15,2)                           │                        │
│  │     currency        VARCHAR(3)                              │                        │
│  │     stock_quantity  INTEGER                                 │                        │
│  │     stock_status    ENUM                                    │                        │
│  │     weight          DECIMAL(8,2)                            │                        │
│  │     weight_unit     VARCHAR(10)                             │                        │
│  │     dimensions      JSONB                                   │                        │
│  │     status          ENUM                                    │                        │
│  │     is_featured     BOOLEAN                                 │                        │
│  │     is_digital      BOOLEAN                                 │                        │
│  │     requires_ship   BOOLEAN                                 │                        │
│  │     brand           VARCHAR(255)                            │                        │
│  │     tags            JSONB                                   │                        │
│  │     metadata        JSONB                                   │                        │
│  │     rating_avg      DECIMAL(3,2)                            │                        │
│  │     total_reviews   INTEGER                                 │                        │
│  │     total_sold      INTEGER                                 │                        │
│  │     view_count      INTEGER                                 │                        │
│  │     published_at    TIMESTAMPTZ                             │                        │
│  │     created_at      TIMESTAMPTZ                             │                        │
│  │     updated_at      TIMESTAMPTZ                             │                        │
│  │     deleted_at      TIMESTAMPTZ                             │                        │
│  └───────────────────────────┬────────────────────────────────┘                        │
│                              │                                                         │
│        ┌─────────────────────┼─────────────────────┬─────────────────────┐             │
│        │ 1:N                 │ 1:N                 │ 1:N                 │             │
│        ▼                     ▼                     ▼                     ▼             │
│  ┌─────────────┐      ┌─────────────┐       ┌─────────────┐       ┌─────────────────┐│
│  │   product_  │      │   product_  │       │   product_  │       │     product_    ││
│  │   variants  │      │   images    │       │ attributes  │       │     reviews     ││
│  ├─────────────┤      ├─────────────┤       ├─────────────┤       ├─────────────────┤│
│  │ PK id       │      │ PK id       │       │ PK id       │       │ PK id           ││
│  │ FKproduct_id│      │ FKproduct_id│       │ FKproduct_id│       │ FK product_id   ││
│  │ FKvendor_id │      │ variant_id  │       │ attribute   │       │ FK user_id      ││
│  │ sku         │      │ image_url   │       │ value       │       │ FK vendor_id    ││
│  │ name        │      │ alt_text    │       │ data_type   │       │ rating          ││
│  │ option_name │      │ position    │       │ is_public   │       │ title           ││
│  │ option_value│      │ is_primary  │       │ sort_order  │       │ content         ││
│  │ price_adj   │      │ created_at  │       │ created_at  │       │ is_verified     ││
│  │ stock_qty   │      │ updated_at  │       │ updated_at  │       │ is_anonymous    ││
│  │ stock_status│      │ deleted_at  │       │             │       │ helpful_count   ││
│  │ weight_adj  │      └─────────────┘       └─────────────┘       │ status          ││
│  │ image_url   │                                                    │ verified_at     ││
│  │ is_default  │                                                    │ created_at      ││
│  │ metadata    │                                                    │ updated_at      ││
│  │ created_at  │                                                    │ deleted_at      ││
│  │ updated_at  │                                                    └────────┬────────┘│
│  │ deleted_at  │                                                             │         │
│  └─────────────┘                                                     ┌───────┴───────┐  │
│                                                                      │               │  │
│                                                              ┌───────▼───────┐ ┌──────▼──────┐│
│                                                              │ product_review│ │product_review││
│                                                              │    _images    │ │   _helpful   ││
│                                                              ├───────────────┤ ├─────────────┤│
│                                                              │ PK id         │ │ PK id       ││
│                                                              │ FK review_id  │ │ FK review_id││
│                                                              │ image_url     │ │ FK user_id  ││
│                                                              │ position      │ │ is_helpful  ││
│                                                              │ created_at    │ │ created_at  ││
│                                                              └───────────────┘ └─────────────┘│
│                                                                                        │
│  ┌────────────────────────────────────────────────────────────────────────────────┐   │
│  │                              outbox_events                                      │   │
│  ├────────────────────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                                        │   │
│  │     aggregate_type  VARCHAR(100)                                                │   │
│  │     aggregate_id    UUID                                                        │   │
│  │     event_type      VARCHAR(100)                                                │   │
│  │     payload         JSONB                                                       │   │
│  │     metadata        JSONB                                                       │   │
│  │     status          ENUM (pending, published, failed)                           │   │
│  │     published_at    TIMESTAMPTZ                                                 │   │
│  │     retry_count     INTEGER                                                     │   │
│  │     error_message   TEXT                                                        │   │
│  │     created_at      TIMESTAMPTZ                                                 │   │
│  └────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                        │
└───────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. categories

Kategori produk dengan hierarchy (parent_id) untuk navigasi dan filtering.

```sql
-- Create categories table
CREATE TABLE categories (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Self-reference untuk hierarchy
    parent_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    
    -- Basic Info
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Media
    icon_url VARCHAR(500),
    image_url VARCHAR(500),
    
    -- Hierarchy Info
    level INTEGER NOT NULL DEFAULT 0,           -- 0 = root, 1 = level 1, etc.
    path VARCHAR(1000),                         -- Materialized path: /parent-slug/child-slug
    position INTEGER NOT NULL DEFAULT 0,        -- Display order within parent
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_featured BOOLEAN NOT NULL DEFAULT FALSE, -- Show on homepage
    
    -- SEO
    meta_title VARCHAR(60),
    meta_description VARCHAR(160),
    
    -- Statistics
    total_products INTEGER NOT NULL DEFAULT 0,
    total_children INTEGER NOT NULL DEFAULT 0,
    
    -- Flexible storage
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT uq_categories_slug UNIQUE (slug),
    CONSTRAINT chk_categories_name CHECK (LENGTH(name) >= 2),
    CONSTRAINT chk_categories_level CHECK (level >= 0 AND level <= 4),
    CONSTRAINT chk_categories_path CHECK (path IS NULL OR path ~ '^(/[a-z0-9-]+)+$')
);

-- Comments
COMMENT ON TABLE categories IS 'Kategori produk dengan hierarchy (parent_id) untuk navigasi dan filtering';
COMMENT ON COLUMN categories.parent_id IS 'Parent category (NULL untuk root category)';
COMMENT ON COLUMN categories.level IS 'Level dalam hierarchy: 0 = root, 1 = level 1, etc. Max 4 levels';
COMMENT ON COLUMN categories.path IS 'Materialized path untuk efficient tree queries: /parent-slug/child-slug';
COMMENT ON COLUMN categories.position IS 'Display order within parent category';
COMMENT ON COLUMN categories.is_featured IS 'Show category on homepage';
COMMENT ON COLUMN categories.total_products IS 'Cached count of active products in this category';
COMMENT ON COLUMN categories.total_children IS 'Cached count of active child categories';

-- Indexes
CREATE INDEX idx_categories_parent_id ON categories(parent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_categories_slug ON categories(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_categories_level ON categories(level) WHERE deleted_at IS NULL;
CREATE INDEX idx_categories_path ON categories(path) WHERE deleted_at IS NULL;
CREATE INDEX idx_categories_is_active ON categories(is_active) WHERE deleted_at IS NULL;
CREATE INDEX idx_categories_is_featured ON categories(is_featured) WHERE is_featured = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_categories_name ON categories USING gin(name gin_trgm_ops);  -- For search
CREATE INDEX idx_categories_position ON categories(parent_id, position) WHERE deleted_at IS NULL;
```

### 2. products

Master produk dengan informasi lengkap termasuk pricing, inventory, dan metadata.

```sql
-- Create enum types
CREATE TYPE product_status AS ENUM ('draft', 'pending_review', 'active', 'inactive', 'archived', 'discontinued');
CREATE TYPE stock_status AS ENUM ('in_stock', 'low_stock', 'out_of_stock', 'backorder', 'preorder');

-- Create products table
CREATE TABLE products (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    vendor_id UUID NOT NULL,  -- Reference ke vendor_db.vendor_stores.id (no FK constraint)
    
    -- Basic Info
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    sku VARCHAR(100),         -- Stock Keeping Unit (unique per vendor)
    
    -- Description
    description TEXT,         -- Full HTML description
    short_desc VARCHAR(500),  -- Short plain text description
    
    -- Pricing
    price DECIMAL(15, 2) NOT NULL,          -- Selling price
    compare_price DECIMAL(15, 2),           -- Original/compare at price (for discount display)
    cost_price DECIMAL(15, 2),              -- Cost price (for vendor analytics)
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    
    -- Inventory
    stock_quantity INTEGER NOT NULL DEFAULT 0,
    stock_status stock_status NOT NULL DEFAULT 'in_stock',
    low_stock_threshold INTEGER DEFAULT 5,  -- Alert when stock below this
    track_inventory BOOLEAN NOT NULL DEFAULT TRUE,
    allow_backorder BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Physical Attributes
    weight DECIMAL(8, 2),       -- Weight value
    weight_unit VARCHAR(10) DEFAULT 'kg',  -- kg, g, lb, oz
    dimensions JSONB,           -- {length: 10, width: 5, height: 3, unit: 'cm'}
    
    -- Status
    status product_status NOT NULL DEFAULT 'draft',
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    is_digital BOOLEAN NOT NULL DEFAULT FALSE,
    requires_shipping BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Brand & Tags
    brand VARCHAR(255),
    tags JSONB DEFAULT '[]',    -- Array of tags: ["electronics", "gadget"]
    
    -- SEO
    meta_title VARCHAR(60),
    meta_description VARCHAR(160),
    meta_keywords TEXT,
    
    -- Statistics (updated via events/triggers)
    rating_avg DECIMAL(3, 2) NOT NULL DEFAULT 0,
    total_reviews INTEGER NOT NULL DEFAULT 0,
    total_sold INTEGER NOT NULL DEFAULT 0,
    view_count INTEGER NOT NULL DEFAULT 0,
    wishlist_count INTEGER NOT NULL DEFAULT 0,
    
    -- Shipping Info
    shipping_info JSONB DEFAULT '{}',  -- {free_shipping: true, estimated_days: 3}
    
    -- Flexible metadata
    metadata JSONB DEFAULT '{}',
    
    -- Admin fields
    rejected_reason TEXT,
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    
    -- Publication
    published_at TIMESTAMPTZ,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_products_name CHECK (LENGTH(name) >= 3),
    CONSTRAINT chk_products_price CHECK (price >= 0),
    CONSTRAINT chk_products_compare_price CHECK (compare_price IS NULL OR compare_price >= price),
    CONSTRAINT chk_products_cost_price CHECK (cost_price IS NULL OR cost_price >= 0),
    CONSTRAINT chk_products_stock CHECK (stock_quantity >= 0),
    CONSTRAINT chk_products_rating CHECK (rating_avg >= 0 AND rating_avg <= 5),
    CONSTRAINT chk_products_slug CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$')
);

-- Comments
COMMENT ON TABLE products IS 'Master produk dengan informasi lengkap termasuk pricing, inventory, dan metadata';
COMMENT ON COLUMN products.vendor_id IS 'Reference ke vendor_db.vendor_stores.id (no FK constraint)';
COMMENT ON COLUMN products.sku IS 'Stock Keeping Unit - unique identifier per vendor';
COMMENT ON COLUMN products.price IS 'Selling price in specified currency';
COMMENT ON COLUMN products.compare_price IS 'Original/compare at price for discount display';
COMMENT ON COLUMN products.cost_price IS 'Cost price for vendor analytics (hidden from customers)';
COMMENT ON COLUMN products.stock_status IS 'Stock availability: in_stock, low_stock, out_of_stock, backorder, preorder';
COMMENT ON COLUMN products.low_stock_threshold IS 'Alert when stock quantity falls below this value';
COMMENT ON COLUMN products.dimensions IS 'JSON object: {length: 10, width: 5, height: 3, unit: "cm"}';
COMMENT ON COLUMN products.status IS 'Product status: draft, pending_review, active, inactive, archived, discontinued';
COMMENT ON COLUMN products.tags IS 'JSON array of tags for filtering and search';
COMMENT ON COLUMN products.metadata IS 'Flexible JSON storage for custom product attributes';

-- Indexes
CREATE INDEX idx_products_category_id ON products(category_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_vendor_id ON products(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_slug ON products(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_sku ON products(vendor_id, sku) WHERE sku IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_products_status ON products(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_is_featured ON products(is_featured) WHERE is_featured = TRUE AND status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_products_price ON products(price) WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_products_rating ON products(rating_avg DESC) WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_products_created_at ON products(created_at DESC);
CREATE INDEX idx_products_published_at ON products(published_at DESC) WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_products_name ON products USING gin(name gin_trgm_ops);  -- For search
CREATE INDEX idx_products_brand ON products(brand) WHERE brand IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_products_stock_status ON products(stock_status) WHERE status = 'active' AND deleted_at IS NULL;

-- Partial unique index for slug per vendor
CREATE UNIQUE INDEX uq_products_vendor_slug ON products(vendor_id, slug) WHERE deleted_at IS NULL;
```

### 3. product_variants

Varian produk untuk produk dengan variasi (warna, ukuran, dll).

```sql
-- Create product_variants table
CREATE TABLE product_variants (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    vendor_id UUID NOT NULL,  -- Reference ke vendor_db.vendor_stores.id
    
    -- Variant Info
    sku VARCHAR(100),         -- Variant-specific SKU
    name VARCHAR(255) NOT NULL,  -- e.g., "Merah - Large"
    
    -- Option Values (for filtering)
    option_name VARCHAR(100),    -- e.g., "Warna", "Ukuran"
    option_value VARCHAR(100),   -- e.g., "Merah", "Large"
    option_name_2 VARCHAR(100),  -- Second option if applicable
    option_value_2 VARCHAR(100),
    options JSONB DEFAULT '{}',  -- All options: {"warna": "merah", "ukuran": "large"}
    
    -- Pricing
    price DECIMAL(15, 2),        -- Override product price (NULL = use product price)
    price_adjustment DECIMAL(15, 2) DEFAULT 0,  -- Add/subtract from product price
    
    -- Inventory
    stock_quantity INTEGER NOT NULL DEFAULT 0,
    stock_status stock_status NOT NULL DEFAULT 'in_stock',
    
    -- Physical
    weight DECIMAL(8, 2),
    weight_adjustment DECIMAL(8, 2) DEFAULT 0,  -- Add to product weight
    dimensions JSONB,
    
    -- Media
    image_url VARCHAR(500),      -- Variant-specific image
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Flexible metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_product_variants_stock CHECK (stock_quantity >= 0),
    CONSTRAINT chk_product_variants_price CHECK (price IS NULL OR price >= 0)
);

-- Comments
COMMENT ON TABLE product_variants IS 'Varian produk untuk produk dengan variasi (warna, ukuran, dll)';
COMMENT ON COLUMN product_variants.vendor_id IS 'Reference ke vendor_db.vendor_stores.id (no FK constraint)';
COMMENT ON COLUMN product_variants.sku IS 'Variant-specific SKU';
COMMENT ON COLUMN product_variants.option_name IS 'Option name e.g., "Warna", "Ukuran"';
COMMENT ON COLUMN product_variants.option_value IS 'Option value e.g., "Merah", "Large"';
COMMENT ON COLUMN product_variants.options IS 'JSON object of all options: {"warna": "merah", "ukuran": "large"}';
COMMENT ON COLUMN product_variants.price IS 'Override price (NULL = use product price)';
COMMENT ON COLUMN product_variants.price_adjustment IS 'Add/subtract from product price';
COMMENT ON COLUMN product_variants.is_default IS 'Default variant selected on product page';

-- Indexes
CREATE INDEX idx_product_variants_product_id ON product_variants(product_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_variants_vendor_id ON product_variants(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_variants_sku ON product_variants(vendor_id, sku) WHERE sku IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_product_variants_options ON product_variants USING gin(options);
CREATE INDEX idx_product_variants_is_default ON product_variants(product_id) WHERE is_default = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_product_variants_stock_status ON product_variants(stock_status) WHERE is_active = TRUE AND deleted_at IS NULL;

-- Unique constraint for SKU per vendor
CREATE UNIQUE INDEX uq_product_variants_vendor_sku ON product_variants(vendor_id, sku) WHERE sku IS NOT NULL AND deleted_at IS NULL;
```

### 4. product_images

Gambar produk untuk gallery dan display.

```sql
-- Create product_images table
CREATE TABLE product_images (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_id UUID REFERENCES product_variants(id) ON DELETE SET NULL,  -- Specific to variant
    
    -- Image Info
    image_url VARCHAR(500) NOT NULL,
    thumbnail_url VARCHAR(500),
    alt_text VARCHAR(255),
    
    -- Position
    position INTEGER NOT NULL DEFAULT 0,
    
    -- Status
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Image metadata
    width INTEGER,
    height INTEGER,
    file_size INTEGER,  -- in bytes
    file_type VARCHAR(50),
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_product_images_position CHECK (position >= 0)
);

-- Comments
COMMENT ON TABLE product_images IS 'Gambar produk untuk gallery dan display';
COMMENT ON COLUMN product_images.variant_id IS 'Specific variant this image belongs to (NULL for product-level image)';
COMMENT ON COLUMN product_images.is_primary IS 'Primary image shown on product listing and main display';
COMMENT ON COLUMN product_images.position IS 'Display order in gallery (0 = first)';

-- Indexes
CREATE INDEX idx_product_images_product_id ON product_images(product_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_images_variant_id ON product_images(variant_id) WHERE variant_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_product_images_is_primary ON product_images(product_id) WHERE is_primary = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_product_images_position ON product_images(product_id, position) WHERE deleted_at IS NULL;
```

### 5. product_attributes

Atribut tambahan produk dalam format key-value pairs.

```sql
-- Create enum for attribute data type
CREATE TYPE attribute_data_type AS ENUM ('text', 'number', 'boolean', 'date', 'json', 'url');

-- Create product_attributes table
CREATE TABLE product_attributes (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    
    -- Attribute
    attribute_key VARCHAR(100) NOT NULL,   -- e.g., "material", "warranty", "country_of_origin"
    attribute_value TEXT NOT NULL,         -- Value
    
    -- Metadata
    data_type attribute_data_type NOT NULL DEFAULT 'text',
    is_public BOOLEAN NOT NULL DEFAULT TRUE,      -- Show on product page
    is_filterable BOOLEAN NOT NULL DEFAULT FALSE, -- Use for filtering
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Display
    display_name VARCHAR(100),  -- Human-readable name
    display_group VARCHAR(100), -- Group for organization (e.g., "Specifications")
    sort_order INTEGER NOT NULL DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_product_attributes_product_key UNIQUE (product_id, attribute_key),
    CONSTRAINT chk_product_attributes_key CHECK (attribute_key ~ '^[a-z][a-z0-9_]*$')
);

-- Comments
COMMENT ON TABLE product_attributes IS 'Atribut tambahan produk dalam format key-value pairs';
COMMENT ON COLUMN product_attributes.attribute_key IS 'Unique key for the attribute (snake_case)';
COMMENT ON COLUMN product_attributes.attribute_value IS 'Value of the attribute';
COMMENT ON COLUMN product_attributes.data_type IS 'Data type: text, number, boolean, date, json, url';
COMMENT ON COLUMN product_attributes.is_public IS 'Show on product page to customers';
COMMENT ON COLUMN product_attributes.is_filterable IS 'Use for product filtering/faceted search';
COMMENT ON COLUMN product_attributes.display_name IS 'Human-readable name for display';
COMMENT ON COLUMN product_attributes.display_group IS 'Group for organization (e.g., "Specifications", "Dimensions")';

-- Indexes
CREATE INDEX idx_product_attributes_product_id ON product_attributes(product_id);
CREATE INDEX idx_product_attributes_key ON product_attributes(attribute_key);
CREATE INDEX idx_product_attributes_filterable ON product_attributes(attribute_key, attribute_value) WHERE is_filterable = TRUE;
CREATE INDEX idx_product_attributes_group ON product_attributes(product_id, display_group);
CREATE INDEX idx_product_attributes_sort ON product_attributes(product_id, display_group, sort_order);
```

### 6. product_reviews

Review dan rating dari customer untuk produk.

```sql
-- Create enum for review status
CREATE TYPE review_status AS ENUM ('pending', 'approved', 'rejected', 'spam');

-- Create product_reviews table
CREATE TABLE product_reviews (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,     -- Reference ke auth_db.users.id
    vendor_id UUID NOT NULL,   -- Reference ke vendor_db.vendor_stores.id
    
    -- Order reference (for verified purchase)
    order_id UUID,             -- Reference ke order_db.orders.id
    
    -- Rating
    rating INTEGER NOT NULL CHECK (rating >= 1 AND rating <= 5),
    
    -- Content
    title VARCHAR(255),
    content TEXT NOT NULL,
    
    -- Pros & Cons (optional)
    pros TEXT[],               -- Array of positive points
    cons TEXT[],               -- Array of negative points
    
    -- Status
    status review_status NOT NULL DEFAULT 'pending',
    
    -- Verification
    is_verified_purchase BOOLEAN NOT NULL DEFAULT FALSE,
    is_verified_review BOOLEAN NOT NULL DEFAULT FALSE,  -- Admin verified
    verified_at TIMESTAMPTZ,
    verified_by UUID,          -- Admin who verified
    
    -- Anonymity
    is_anonymous BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Engagement
    helpful_count INTEGER NOT NULL DEFAULT 0,
    not_helpful_count INTEGER NOT NULL DEFAULT 0,
    
    -- Vendor Response
    vendor_response TEXT,
    vendor_response_at TIMESTAMPTZ,
    vendor_response_by UUID,
    
    -- Admin fields
    rejection_reason TEXT,
    internal_notes TEXT,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_product_reviews_content CHECK (LENGTH(content) >= 10),
    CONSTRAINT uq_product_reviews_product_user UNIQUE (product_id, user_id) WHERE deleted_at IS NULL
);

-- Comments
COMMENT ON TABLE product_reviews IS 'Review dan rating dari customer untuk produk';
COMMENT ON COLUMN product_reviews.user_id IS 'Reference ke auth_db.users.id (no FK constraint)';
COMMENT ON COLUMN product_reviews.vendor_id IS 'Reference ke vendor_db.vendor_stores.id (no FK constraint)';
COMMENT ON COLUMN product_reviews.order_id IS 'Reference ke order_db.orders.id for verified purchase';
COMMENT ON COLUMN product_reviews.rating IS 'Rating from 1 to 5 stars';
COMMENT ON COLUMN product_reviews.is_verified_purchase IS 'Customer purchased this product';
COMMENT ON COLUMN product_reviews.is_verified_review IS 'Review verified by admin';
COMMENT ON COLUMN product_reviews.is_anonymous IS 'Hide reviewer identity from public';
COMMENT ON COLUMN product_reviews.pros IS 'Array of positive points';
COMMENT ON COLUMN product_reviews.cons IS 'Array of negative points';

-- Indexes
CREATE INDEX idx_product_reviews_product_id ON product_reviews(product_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_reviews_user_id ON product_reviews(user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_reviews_vendor_id ON product_reviews(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_reviews_rating ON product_reviews(product_id, rating) WHERE status = 'approved' AND deleted_at IS NULL;
CREATE INDEX idx_product_reviews_status ON product_reviews(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_reviews_created_at ON product_reviews(created_at DESC) WHERE status = 'approved' AND deleted_at IS NULL;
CREATE INDEX idx_product_reviews_helpful ON product_reviews(helpful_count DESC) WHERE status = 'approved' AND deleted_at IS NULL;
CREATE INDEX idx_product_reviews_verified ON product_reviews(is_verified_purchase) WHERE is_verified_purchase = TRUE AND status = 'approved' AND deleted_at IS NULL;
```

### 7. product_review_images

Gambar yang di-upload customer untuk review.

```sql
-- Create product_review_images table
CREATE TABLE product_review_images (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key
    review_id UUID NOT NULL REFERENCES product_reviews(id) ON DELETE CASCADE,
    
    -- Image Info
    image_url VARCHAR(500) NOT NULL,
    thumbnail_url VARCHAR(500),
    
    -- Position
    position INTEGER NOT NULL DEFAULT 0,
    
    -- Image metadata
    width INTEGER,
    height INTEGER,
    file_size INTEGER,
    file_type VARCHAR(50),
    
    -- Moderation
    is_approved BOOLEAN NOT NULL DEFAULT FALSE,
    rejected_reason TEXT,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_product_review_images_position CHECK (position >= 0)
);

-- Comments
COMMENT ON TABLE product_review_images IS 'Gambar yang di-upload customer untuk review';
COMMENT ON COLUMN product_review_images.is_approved IS 'Image approved by moderator';

-- Indexes
CREATE INDEX idx_product_review_images_review_id ON product_review_images(review_id);
CREATE INDEX idx_product_review_images_position ON product_review_images(review_id, position);
```

### 8. product_review_helpful

Tracking helpful votes untuk review.

```sql
-- Create product_review_helpful table
CREATE TABLE product_review_helpful (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys
    review_id UUID NOT NULL REFERENCES product_reviews(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,  -- Reference ke auth_db.users.id
    
    -- Vote
    is_helpful BOOLEAN NOT NULL,  -- TRUE = helpful, FALSE = not helpful
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_product_review_helpful UNIQUE (review_id, user_id)
);

-- Comments
COMMENT ON TABLE product_review_helpful IS 'Tracking helpful votes untuk review';
COMMENT ON COLUMN product_review_helpful.is_helpful IS 'TRUE = helpful vote, FALSE = not helpful vote';

-- Indexes
CREATE INDEX idx_product_review_helpful_review_id ON product_review_helpful(review_id);
CREATE INDEX idx_product_review_helpful_user_id ON product_review_helpful(user_id);
```

### 9. outbox_events

Outbox pattern untuk event-driven architecture dengan reliable message delivery.

```sql
-- Create enum for outbox event status
CREATE TYPE outbox_status AS ENUM ('pending', 'published', 'failed', 'cancelled');

-- Create outbox_events table
CREATE TABLE outbox_events (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Aggregate Info
    aggregate_type VARCHAR(100) NOT NULL,  -- e.g., "product", "review", "category"
    aggregate_id UUID NOT NULL,             -- ID of the entity
    
    -- Event Info
    event_type VARCHAR(100) NOT NULL,       -- e.g., "product.created", "product.updated", "review.added"
    event_version INTEGER NOT NULL DEFAULT 1,
    
    -- Payload
    payload JSONB NOT NULL,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',            -- Additional context (user_id, trace_id, etc.)
    
    -- Status
    status outbox_status NOT NULL DEFAULT 'pending',
    
    -- Publishing
    published_at TIMESTAMPTZ,
    published_by VARCHAR(100),              -- Publisher instance ID
    
    -- Retry
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 5,
    next_retry_at TIMESTAMPTZ,
    
    -- Error handling
    error_message TEXT,
    error_code VARCHAR(50),
    
    -- Target
    target_topic VARCHAR(100),              -- Target message broker topic/queue
    target_routing_key VARCHAR(100),        -- Routing key for RabbitMQ
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_outbox_events_retry CHECK (retry_count >= 0 AND retry_count <= max_retries)
);

-- Comments
COMMENT ON TABLE outbox_events IS 'Outbox pattern untuk event-driven architecture dengan reliable message delivery';
COMMENT ON COLUMN outbox_events.aggregate_type IS 'Type of aggregate: product, review, category, etc.';
COMMENT ON COLUMN outbox_events.aggregate_id IS 'ID of the aggregate entity';
COMMENT ON COLUMN outbox_events.event_type IS 'Event type: product.created, product.updated, review.added, etc.';
COMMENT ON COLUMN outbox_events.event_version IS 'Event schema version for backward compatibility';
COMMENT ON COLUMN outbox_events.payload IS 'Event payload in JSON format';
COMMENT ON COLUMN outbox_events.metadata IS 'Additional context: user_id, trace_id, correlation_id, etc.';
COMMENT ON COLUMN outbox_events.status IS 'Status: pending, published, failed, cancelled';
COMMENT ON COLUMN outbox_events.target_topic IS 'Target message broker topic/queue';
COMMENT ON COLUMN outbox_events.target_routing_key IS 'Routing key for RabbitMQ routing';

-- Indexes
CREATE INDEX idx_outbox_events_status ON outbox_events(status) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_outbox_events_aggregate ON outbox_events(aggregate_type, aggregate_id);
CREATE INDEX idx_outbox_events_created_at ON outbox_events(created_at);
CREATE INDEX idx_outbox_events_next_retry ON outbox_events(next_retry_at) WHERE status = 'pending' OR status = 'failed';
CREATE INDEX idx_outbox_events_type ON outbox_events(event_type);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
-- Apply update_updated_at_column function (defined in auth_db or create here)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply to all tables with updated_at
CREATE TRIGGER trigger_categories_updated_at
    BEFORE UPDATE ON categories
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_products_updated_at
    BEFORE UPDATE ON products
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_product_variants_updated_at
    BEFORE UPDATE ON product_variants
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_product_images_updated_at
    BEFORE UPDATE ON product_images
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_product_attributes_updated_at
    BEFORE UPDATE ON product_attributes
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_product_reviews_updated_at
    BEFORE UPDATE ON product_reviews
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_outbox_events_updated_at
    BEFORE UPDATE ON outbox_events
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Category Path and Level Auto-update

```sql
CREATE OR REPLACE FUNCTION update_category_hierarchy()
RETURNS TRIGGER AS $$
DECLARE
    parent_path VARCHAR(1000);
    parent_level INTEGER;
BEGIN
    IF NEW.parent_id IS NULL THEN
        -- Root category
        NEW.level := 0;
        NEW.path := '/' || NEW.slug;
    ELSE
        -- Get parent info
        SELECT path, level INTO parent_path, parent_level
        FROM categories
        WHERE id = NEW.parent_id;
        
        IF parent_path IS NULL THEN
            RAISE EXCEPTION 'Parent category not found';
        END IF;
        
        -- Set level and path
        NEW.level := parent_level + 1;
        NEW.path := parent_path || '/' || NEW.slug;
        
        -- Check max level
        IF NEW.level > 4 THEN
            RAISE EXCEPTION 'Maximum category depth (4 levels) exceeded';
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_category_hierarchy
    BEFORE INSERT OR UPDATE OF parent_id, slug ON categories
    FOR EACH ROW
    EXECUTE FUNCTION update_category_hierarchy();
```

### 3. Update Category Children Count

```sql
CREATE OR REPLACE FUNCTION update_category_children_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE categories
        SET total_children = total_children + 1
        WHERE id = NEW.parent_id;
    ELSIF TG_OP = 'DELETE' THEN
        UPDATE categories
        SET total_children = total_children - 1
        WHERE id = OLD.parent_id;
    ELSIF TG_OP = 'UPDATE' AND NEW.parent_id != OLD.parent_id THEN
        UPDATE categories
        SET total_children = total_children - 1
        WHERE id = OLD.parent_id;
        
        UPDATE categories
        SET total_children = total_children + 1
        WHERE id = NEW.parent_id;
    END IF;
    
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_category_children_count
    AFTER INSERT OR DELETE OR UPDATE OF parent_id ON categories
    FOR EACH ROW
    EXECUTE FUNCTION update_category_children_count();
```

### 4. Update Product Stock Status

```sql
CREATE OR REPLACE FUNCTION update_product_stock_status()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.stock_quantity <= 0 THEN
        IF NEW.allow_backorder THEN
            NEW.stock_status := 'backorder';
        ELSE
            NEW.stock_status := 'out_of_stock';
        END IF;
    ELSIF NEW.stock_quantity <= NEW.low_stock_threshold THEN
        NEW.stock_status := 'low_stock';
    ELSE
        NEW.stock_status := 'in_stock';
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_product_stock_status
    BEFORE INSERT OR UPDATE OF stock_quantity ON products
    FOR EACH ROW
    EXECUTE FUNCTION update_product_stock_status();
```

### 5. Update Variant Stock Status

```sql
CREATE OR REPLACE FUNCTION update_variant_stock_status()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.stock_quantity <= 0 THEN
        NEW.stock_status := 'out_of_stock';
    ELSE
        NEW.stock_status := 'in_stock';
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_variant_stock_status
    BEFORE INSERT OR UPDATE OF stock_quantity ON product_variants
    FOR EACH ROW
    EXECUTE FUNCTION update_variant_stock_status();
```

### 6. Enforce Single Primary Image

```sql
CREATE OR REPLACE FUNCTION enforce_single_primary_image()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_primary = TRUE THEN
        UPDATE product_images
        SET is_primary = FALSE
        WHERE product_id = NEW.product_id
          AND id != NEW.id
          AND deleted_at IS NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_single_primary_image
    BEFORE INSERT OR UPDATE OF is_primary ON product_images
    FOR EACH ROW
    EXECUTE FUNCTION enforce_single_primary_image();
```

### 7. Enforce Single Default Variant

```sql
CREATE OR REPLACE FUNCTION enforce_single_default_variant()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_default = TRUE THEN
        UPDATE product_variants
        SET is_default = FALSE
        WHERE product_id = NEW.product_id
          AND id != NEW.id
          AND deleted_at IS NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_single_default_variant
    BEFORE INSERT OR UPDATE OF is_default ON product_variants
    FOR EACH ROW
    EXECUTE FUNCTION enforce_single_default_variant();
```

### 8. Update Product Review Statistics

```sql
CREATE OR REPLACE FUNCTION update_product_review_stats()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE products
        SET total_reviews = total_reviews + 1,
            rating_avg = (rating_avg * total_reviews + NEW.rating) / (total_reviews + 1)
        WHERE id = NEW.product_id;
    ELSIF TG_OP = 'DELETE' THEN
        UPDATE products
        SET total_reviews = GREATEST(total_reviews - 1, 0),
            rating_avg = CASE 
                WHEN total_reviews > 1 THEN (rating_avg * total_reviews - OLD.rating) / GREATEST(total_reviews - 1, 1)
                ELSE 0 
            END
        WHERE id = OLD.product_id;
    ELSIF TG_OP = 'UPDATE' AND NEW.rating != OLD.rating AND NEW.status = 'approved' THEN
        UPDATE products
        SET rating_avg = (rating_avg * total_reviews - OLD.rating + NEW.rating) / total_reviews
        WHERE id = NEW.product_id;
    END IF;
    
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_product_review_stats
    AFTER INSERT OR DELETE OR UPDATE OF rating, status ON product_reviews
    FOR EACH ROW
    WHEN (NEW.status = 'approved' OR OLD.status = 'approved')
    EXECUTE FUNCTION update_product_review_stats();
```

### 9. Update Review Helpful Count

```sql
CREATE OR REPLACE FUNCTION update_review_helpful_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.is_helpful THEN
            UPDATE product_reviews
            SET helpful_count = helpful_count + 1
            WHERE id = NEW.review_id;
        ELSE
            UPDATE product_reviews
            SET not_helpful_count = not_helpful_count + 1
            WHERE id = NEW.review_id;
        END IF;
    ELSIF TG_OP = 'DELETE' THEN
        IF OLD.is_helpful THEN
            UPDATE product_reviews
            SET helpful_count = GREATEST(helpful_count - 1, 0)
            WHERE id = OLD.review_id;
        ELSE
            UPDATE product_reviews
            SET not_helpful_count = GREATEST(not_helpful_count - 1, 0)
            WHERE id = OLD.review_id;
        END IF;
    ELSIF TG_OP = 'UPDATE' AND NEW.is_helpful != OLD.is_helpful THEN
        IF NEW.is_helpful THEN
            UPDATE product_reviews
            SET helpful_count = helpful_count + 1,
                not_helpful_count = GREATEST(not_helpful_count - 1, 0)
            WHERE id = NEW.review_id;
        ELSE
            UPDATE product_reviews
            SET helpful_count = GREATEST(helpful_count - 1, 0),
                not_helpful_count = not_helpful_count + 1
            WHERE id = NEW.review_id;
        END IF;
    END IF;
    
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_review_helpful_count
    AFTER INSERT OR DELETE OR UPDATE OF is_helpful ON product_review_helpful
    FOR EACH ROW
    EXECUTE FUNCTION update_review_helpful_count();
```

### 10. Create Outbox Event on Product Changes

```sql
CREATE OR REPLACE FUNCTION create_product_outbox_event()
RETURNS TRIGGER AS $$
DECLARE
    event_type VARCHAR(100);
    payload JSONB;
BEGIN
    IF TG_OP = 'INSERT' THEN
        event_type := 'product.created';
        payload := jsonb_build_object(
            'product_id', NEW.id,
            'name', NEW.name,
            'slug', NEW.slug,
            'vendor_id', NEW.vendor_id,
            'category_id', NEW.category_id,
            'price', NEW.price,
            'status', NEW.status
        );
    ELSIF TG_OP = 'UPDATE' THEN
        event_type := 'product.updated';
        payload := jsonb_build_object(
            'product_id', NEW.id,
            'name', NEW.name,
            'changes', (SELECT jsonb_object_agg(key, value) FROM jsonb_each(to_jsonb(NEW) - to_jsonb(OLD)))
        );
    ELSIF TG_OP = 'DELETE' THEN
        event_type := 'product.deleted';
        payload := jsonb_build_object(
            'product_id', OLD.id,
            'vendor_id', OLD.vendor_id
        );
    END IF;
    
    INSERT INTO outbox_events (
        aggregate_type,
        aggregate_id,
        event_type,
        payload,
        target_topic,
        target_routing_key
    ) VALUES (
        'product',
        COALESCE(NEW.id, OLD.id),
        event_type,
        payload,
        'product.events',
        event_type
    );
    
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_product_outbox
    AFTER INSERT OR UPDATE OR DELETE ON products
    FOR EACH ROW
    EXECUTE FUNCTION create_product_outbox_event();
```

### 11. Cleanup Old Outbox Events

```sql
CREATE OR REPLACE FUNCTION cleanup_old_outbox_events()
RETURNS void AS $$
BEGIN
    -- Delete published events older than 30 days
    DELETE FROM outbox_events
    WHERE status = 'published'
      AND published_at < NOW() - INTERVAL '30 days';
    
    -- Cancel failed events after max retries
    UPDATE outbox_events
    SET status = 'cancelled',
        error_message = COALESCE(error_message, '') || ' - Max retries exceeded'
    WHERE status = 'failed'
      AND retry_count >= max_retries;
END;
$$ LANGUAGE plpgsql;
```

---

## 📊 Views

### 1. Active Products View

```sql
CREATE VIEW v_active_products AS
SELECT 
    p.id,
    p.vendor_id,
    p.category_id,
    p.name,
    p.slug,
    p.sku,
    p.short_desc,
    p.price,
    p.compare_price,
    p.stock_quantity,
    p.stock_status,
    p.brand,
    p.status,
    p.is_featured,
    p.rating_avg,
    p.total_reviews,
    p.total_sold,
    p.view_count,
    p.published_at,
    p.created_at,
    -- Category info
    c.name AS category_name,
    c.slug AS category_slug,
    c.path AS category_path,
    -- Primary image
    (SELECT pi.image_url FROM product_images pi WHERE pi.product_id = p.id AND pi.is_primary = TRUE AND pi.deleted_at IS NULL LIMIT 1) AS primary_image,
    -- Variant count
    (SELECT COUNT(*) FROM product_variants pv WHERE pv.product_id = p.id AND pv.deleted_at IS NULL) AS variant_count,
    -- Discount percentage
    CASE 
        WHEN p.compare_price > p.price THEN ROUND((1 - p.price / p.compare_price) * 100)
        ELSE 0 
    END AS discount_percentage
FROM products p
LEFT JOIN categories c ON p.category_id = c.id
WHERE p.status = 'active'
  AND p.deleted_at IS NULL;
```

### 2. Product with Variants View

```sql
CREATE VIEW v_products_with_variants AS
SELECT 
    p.id AS product_id,
    p.name AS product_name,
    p.slug,
    p.price AS base_price,
    p.stock_quantity AS total_stock,
    p.status,
    pv.id AS variant_id,
    pv.sku AS variant_sku,
    pv.name AS variant_name,
    pv.options,
    COALESCE(pv.price, p.price + pv.price_adjustment) AS variant_price,
    pv.stock_quantity AS variant_stock,
    pv.stock_status AS variant_stock_status,
    pv.is_default,
    pv.image_url AS variant_image
FROM products p
LEFT JOIN product_variants pv ON p.id = pv.product_id AND pv.deleted_at IS NULL
WHERE p.deleted_at IS NULL;
```

### 3. Category Tree View

```sql
CREATE VIEW v_category_tree AS
WITH RECURSIVE category_tree AS (
    -- Base case: root categories
    SELECT 
        id,
        parent_id,
        name,
        slug,
        level,
        path,
        position,
        is_active,
        is_featured,
        total_products,
        total_children,
        ARRAY[name] AS name_path,
        ARRAY[id] AS id_path,
        0 AS depth
    FROM categories
    WHERE parent_id IS NULL AND deleted_at IS NULL
    
    UNION ALL
    
    -- Recursive case: child categories
    SELECT 
        c.id,
        c.parent_id,
        c.name,
        c.slug,
        c.level,
        c.path,
        c.position,
        c.is_active,
        c.is_featured,
        c.total_products,
        c.total_children,
        ct.name_path || c.name,
        ct.id_path || c.id,
        ct.depth + 1
    FROM categories c
    INNER JOIN category_tree ct ON c.parent_id = ct.id
    WHERE c.deleted_at IS NULL
)
SELECT 
    id,
    parent_id,
    name,
    slug,
    level,
    path,
    position,
    is_active,
    is_featured,
    total_products,
    total_children,
    name_path,
    id_path,
    depth,
    array_to_string(name_path, ' > ') AS breadcrumb
FROM category_tree
ORDER BY id_path;
```

### 4. Product Reviews Summary View

```sql
CREATE VIEW v_product_reviews_summary AS
SELECT 
    p.id AS product_id,
    p.name AS product_name,
    p.rating_avg,
    p.total_reviews,
    -- Rating distribution
    (SELECT COUNT(*) FROM product_reviews pr WHERE pr.product_id = p.id AND pr.rating = 5 AND pr.status = 'approved' AND pr.deleted_at IS NULL) AS rating_5_count,
    (SELECT COUNT(*) FROM product_reviews pr WHERE pr.product_id = p.id AND pr.rating = 4 AND pr.status = 'approved' AND pr.deleted_at IS NULL) AS rating_4_count,
    (SELECT COUNT(*) FROM product_reviews pr WHERE pr.product_id = p.id AND pr.rating = 3 AND pr.status = 'approved' AND pr.deleted_at IS NULL) AS rating_3_count,
    (SELECT COUNT(*) FROM product_reviews pr WHERE pr.product_id = p.id AND pr.rating = 2 AND pr.status = 'approved' AND pr.deleted_at IS NULL) AS rating_2_count,
    (SELECT COUNT(*) FROM product_reviews pr WHERE pr.product_id = p.id AND pr.rating = 1 AND pr.status = 'approved' AND pr.deleted_at IS NULL) AS rating_1_count,
    -- Verified purchases
    (SELECT COUNT(*) FROM product_reviews pr WHERE pr.product_id = p.id AND pr.is_verified_purchase = TRUE AND pr.status = 'approved' AND pr.deleted_at IS NULL) AS verified_purchase_count,
    -- With images
    (SELECT COUNT(*) FROM product_reviews pr WHERE pr.product_id = p.id AND EXISTS (SELECT 1 FROM product_review_images pri WHERE pri.review_id = pr.id) AND pr.status = 'approved' AND pr.deleted_at IS NULL) AS with_images_count
FROM products p
WHERE p.deleted_at IS NULL;
```

### 5. Featured Products View

```sql
CREATE VIEW v_featured_products AS
SELECT 
    p.id,
    p.name,
    p.slug,
    p.short_desc,
    p.price,
    p.compare_price,
    p.rating_avg,
    p.total_reviews,
    p.total_sold,
    p.brand,
    c.name AS category_name,
    c.slug AS category_slug,
    v.name AS vendor_name,
    v.slug AS vendor_slug,
    v.rating_avg AS vendor_rating,
    pi.image_url AS primary_image,
    CASE 
        WHEN p.compare_price > p.price THEN ROUND((1 - p.price / p.compare_price) * 100)
        ELSE 0 
    END AS discount_percentage
FROM products p
JOIN categories c ON p.category_id = c.id
LEFT JOIN LATERAL (
    SELECT image_url FROM product_images 
    WHERE product_id = p.id AND is_primary = TRUE AND deleted_at IS NULL 
    LIMIT 1
) pi ON TRUE
WHERE p.is_featured = TRUE
  AND p.status = 'active'
  AND p.deleted_at IS NULL
ORDER BY p.rating_avg DESC, p.total_sold DESC;
```

### 6. Vendor Products Summary View

```sql
CREATE VIEW v_vendor_products_summary AS
SELECT 
    p.vendor_id,
    COUNT(*) AS total_products,
    COUNT(*) FILTER (WHERE p.status = 'active') AS active_products,
    COUNT(*) FILTER (WHERE p.status = 'draft') AS draft_products,
    COUNT(*) FILTER (WHERE p.status = 'inactive') AS inactive_products,
    COUNT(*) FILTER (WHERE p.stock_status = 'out_of_stock') AS out_of_stock_products,
    COUNT(*) FILTER (WHERE p.stock_status = 'low_stock') AS low_stock_products,
    SUM(p.stock_quantity) AS total_stock,
    AVG(p.price) AS avg_price,
    MIN(p.price) AS min_price,
    MAX(p.price) AS max_price,
    AVG(p.rating_avg) FILTER (WHERE p.total_reviews > 0) AS avg_rating,
    SUM(p.total_sold) AS total_items_sold,
    SUM(p.view_count) AS total_views
FROM products p
WHERE p.deleted_at IS NULL
GROUP BY p.vendor_id;
```

### 7. Pending Outbox Events View

```sql
CREATE VIEW v_pending_outbox_events AS
SELECT 
    id,
    aggregate_type,
    aggregate_id,
    event_type,
    status,
    retry_count,
    max_retries,
    next_retry_at,
    error_message,
    created_at
FROM outbox_events
WHERE status IN ('pending', 'failed')
  AND (next_retry_at IS NULL OR next_retry_at <= NOW())
ORDER BY created_at ASC;
```

---

## 📈 Index Analysis

### Query Patterns & Index Recommendations

| Query Pattern | Recommended Index | Reason |
|--------------|-------------------|--------|
| Product search by name | `idx_products_name` | GIN trigram for fuzzy search |
| Filter by category | `idx_products_category_id` | Fast category lookup |
| Filter by vendor | `idx_products_vendor_id` | Fast vendor lookup |
| Filter by status | `idx_products_status` | Filter active products |
| Featured products | `idx_products_is_featured` | Partial index for featured |
| Price range filter | `idx_products_price` | Range queries |
| Sort by rating | `idx_products_rating` | Sorted rating index |
| Sort by newest | `idx_products_created_at` | Time-based sorting |
| Category hierarchy | `idx_categories_path` | Materialized path queries |
| Variant lookup | `idx_product_variants_product_id` | Fast variant access |
| Review by product | `idx_product_reviews_product_id` | Product reviews |
| Outbox processing | `idx_outbox_events_status` | Pending events |

---

## 🧪 Sample Data

```sql
-- Insert categories
INSERT INTO categories (id, name, slug, description, level, is_active, is_featured) VALUES
(uuid_generate_v7(), 'Elektronik', 'elektronik', 'Produk elektronik dan gadget', 0, TRUE, TRUE),
(uuid_generate_v7(), 'Fashion Pria', 'fashion-pria', 'Pakaian dan aksesoris pria', 0, TRUE, TRUE),
(uuid_generate_v7(), 'Fashion Wanita', 'fashion-wanita', 'Pakaian dan aksesoris wanita', 0, TRUE, TRUE);

-- Insert sub-categories (parent_id will be set to actual parent uuid)
-- Note: In production, get the parent_id from actual inserted category

-- Insert products
INSERT INTO products (
    id, vendor_id, category_id, name, slug, sku, 
    description, short_desc, price, compare_price, 
    stock_quantity, status, is_featured, brand
) VALUES (
    uuid_generate_v7(),
    'vendor-uuid-from-vendor-db',
    'category-uuid',
    'iPhone 15 Pro Max 256GB',
    'iphone-15-pro-max-256gb',
    'IPHONE-15PM-256',
    '<p>iPhone 15 Pro Max dengan chip A17 Pro, kamera 48MP, dan layar Super Retina XDR 6.7 inci.</p>',
    'iPhone 15 Pro Max - Chip A17 Pro, Kamera 48MP, Layar 6.7 inci',
    21999000.00,
    24999000.00,
    50,
    'active',
    TRUE,
    'Apple'
);

-- Insert product variants
INSERT INTO product_variants (
    id, product_id, vendor_id, sku, name, 
    options, price, stock_quantity, is_default
) VALUES (
    uuid_generate_v7(),
    'product-uuid',
    'vendor-uuid',
    'IPHONE-15PM-256-TB',
    'iPhone 15 Pro Max 256GB - Titanium Biru',
    '{"warna": "Titanium Biru", "storage": "256GB"}'::jsonb,
    21999000.00,
    20,
    TRUE
);

-- Insert product images
INSERT INTO product_images (
    id, product_id, image_url, alt_text, position, is_primary
) VALUES (
    uuid_generate_v7(),
    'product-uuid',
    'https://storage.example.com/products/iphone-15pm-1.jpg',
    'iPhone 15 Pro Max - Depan',
    0,
    TRUE
);

-- Insert product attributes
INSERT INTO product_attributes (
    id, product_id, attribute_key, attribute_value, 
    data_type, display_name, display_group, is_public
) VALUES 
(uuid_generate_v7(), 'product-uuid', 'weight', '221', 'number', 'Berat (gram)', 'Spesifikasi', TRUE),
(uuid_generate_v7(), 'product-uuid', 'dimensions', '{"length": 159.9, "width": 76.7, "height": 8.25}', 'json', 'Dimensi (mm)', 'Spesifikasi', TRUE),
(uuid_generate_v7(), 'product-uuid', 'warranty', '1 Tahun', 'text', 'Garansi', 'Informasi', TRUE),
(uuid_generate_v7(), 'product-uuid', 'country_of_origin', 'China', 'text', 'Negara Asal', 'Informasi', TRUE);

-- Insert product review
INSERT INTO product_reviews (
    id, product_id, user_id, vendor_id, order_id,
    rating, title, content, is_verified_purchase, status
) VALUES (
    uuid_generate_v7(),
    'product-uuid',
    'user-uuid',
    'vendor-uuid',
    'order-uuid',
    5,
    'Produk Original dan Kualitas Terbaik',
    'iPhone original dengan kualitas terbaik. Pengiriman cepat dan packaging aman. Sangat recommended!',
    TRUE,
    'approved'
);

-- Insert review image
INSERT INTO product_review_images (
    id, review_id, image_url, position, is_approved
) VALUES (
    uuid_generate_v7(),
    'review-uuid',
    'https://storage.example.com/reviews/review-1.jpg',
    0,
    TRUE
);

-- Insert helpful vote
INSERT INTO product_review_helpful (
    id, review_id, user_id, is_helpful
) VALUES (
    uuid_generate_v7(),
    'review-uuid',
    'another-user-uuid',
    TRUE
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

-- Product statistics
SELECT 
    status,
    COUNT(*) AS product_count,
    AVG(price) AS avg_price,
    AVG(rating_avg) AS avg_rating,
    SUM(stock_quantity) AS total_stock
FROM products
WHERE deleted_at IS NULL
GROUP BY status;

-- Category depth statistics
SELECT 
    level,
    COUNT(*) AS category_count,
    SUM(total_products) AS total_products
FROM categories
WHERE deleted_at IS NULL
GROUP BY level
ORDER BY level;
```

---

## 🔄 Event-Driven Integration

### Outbox Events Published

| Event Type | Trigger | Target | Description |
|------------|---------|--------|-------------|
| `product.created` | INSERT products | product.events | New product created |
| `product.updated` | UPDATE products | product.events | Product updated |
| `product.deleted` | DELETE products | product.events | Product soft deleted |
| `product.stock_updated` | UPDATE stock | inventory.events | Stock quantity changed |
| `product.price_updated` | UPDATE price | pricing.events | Price changed |
| `review.added` | INSERT reviews | review.events | New review submitted |
| `review.approved` | UPDATE status | review.events | Review approved |
| `category.created` | INSERT categories | category.events | Category created |
| `category.updated` | UPDATE categories | category.events | Category updated |

### Event Consumers

```yaml
# Product Service consumes:
- vendor.events (vendor.verified, vendor.suspended)
- order.events (order.completed, order.cancelled)
- user.events (user.wishlist_updated)

# Product Service publishes:
- product.events (product.created, product.updated, product.deleted)
- review.events (review.added, review.approved)
- inventory.events (stock.low, stock.out)
- category.events (category.created, category.updated)
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [02-auth-database.md](./02-auth-database.md)
- [03-user-database.md](./03-user-database.md)
- [04-vendor-database.md](./04-vendor-database.md)
