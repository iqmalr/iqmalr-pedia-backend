CREATE TYPE product_status AS ENUM (
  'draft',
  'pending_review',
  'active',
  'inactive',
  'archived',
  'discontinued'
);

CREATE TYPE stock_status AS ENUM (
  'in_stock',
  'low_stock',
  'out_of_stock',
  'backorder',
  'preorder'
);

CREATE TABLE products (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
  vendor_id UUID NOT NULL,

  name VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL,
  sku VARCHAR(100),

  description TEXT,
  short_desc VARCHAR(500),

  price DECIMAL(15, 2) NOT NULL,
  compare_price DECIMAL(15, 2),
  cost_price DECIMAL(15, 2),
  currency VARCHAR(3) NOT NULL DEFAULT 'IDR',

  stock_quantity INTEGER NOT NULL DEFAULT 0,
  stock_status stock_status NOT NULL DEFAULT 'in_stock',
  low_stock_threshold INTEGER DEFAULT 5,
  track_inventory BOOLEAN NOT NULL DEFAULT TRUE,
  allow_backorder BOOLEAN NOT NULL DEFAULT FALSE,

  weight DECIMAL(8, 2),
  weight_unit VARCHAR(10) DEFAULT 'kg',
  dimensions JSONB,

  status product_status NOT NULL DEFAULT 'draft',
  is_featured BOOLEAN NOT NULL DEFAULT FALSE,
  is_digital BOOLEAN NOT NULL DEFAULT FALSE,
  requires_shipping BOOLEAN NOT NULL DEFAULT TRUE,

  brand VARCHAR(255),
  tags JSONB DEFAULT '[]',

  meta_title VARCHAR(60),
  meta_description VARCHAR(160),
  meta_keywords TEXT,

  rating_avg DECIMAL(3, 2) NOT NULL DEFAULT 0,
  total_reviews INTEGER NOT NULL DEFAULT 0,
  total_sold INTEGER NOT NULL DEFAULT 0,
  view_count INTEGER NOT NULL DEFAULT 0,
  wishlist_count INTEGER NOT NULL DEFAULT 0,

  shipping_info JSONB DEFAULT '{}',
  metadata JSONB DEFAULT '{}',

  rejected_reason TEXT,
  approved_by UUID,
  approved_at TIMESTAMPTZ,
  published_at TIMESTAMPTZ,

  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,

  CONSTRAINT chk_products_name CHECK (LENGTH(name) >= 3),
  CONSTRAINT chk_products_price CHECK (price >= 0),
  CONSTRAINT chk_products_compare_price CHECK (compare_price IS NULL OR compare_price >= price),
  CONSTRAINT chk_products_cost_price CHECK (cost_price IS NULL OR cost_price >= 0),
  CONSTRAINT chk_products_stock CHECK (stock_quantity >= 0),
  CONSTRAINT chk_products_rating CHECK (rating_avg >= 0 AND rating_avg <= 5)
);

CREATE UNIQUE INDEX uq_products_vendor_slug ON products(vendor_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_category_id ON products(category_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_vendor_id ON products(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_slug ON products(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_products_status ON products(status) WHERE deleted_at IS NULL;

CREATE TRIGGER trigger_products_updated_at
  BEFORE UPDATE ON products
  FOR EACH ROW
  EXECUTE PROCEDURE update_updated_at_column();
