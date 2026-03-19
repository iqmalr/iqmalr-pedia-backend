-- product_variants: variant options (size, color, etc.)
CREATE TABLE product_variants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    vendor_id UUID NOT NULL,

    sku VARCHAR(100),
    name VARCHAR(255) NOT NULL,

    option_name VARCHAR(100),
    option_value VARCHAR(100),
    option_name_2 VARCHAR(100),
    option_value_2 VARCHAR(100),
    options JSONB DEFAULT '{}',

    price DECIMAL(15, 2),
    price_adjustment DECIMAL(15, 2) DEFAULT 0,

    stock_quantity INTEGER NOT NULL DEFAULT 0,
    stock_status stock_status NOT NULL DEFAULT 'in_stock',

    weight DECIMAL(8, 2),
    weight_adjustment DECIMAL(8, 2) DEFAULT 0,
    dimensions JSONB,

    image_url VARCHAR(500),

    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    metadata JSONB DEFAULT '{}',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_product_variants_stock CHECK (stock_quantity >= 0),
    CONSTRAINT chk_product_variants_price CHECK (price IS NULL OR price >= 0)
);

CREATE INDEX idx_product_variants_product_id ON product_variants(product_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_variants_vendor_id ON product_variants(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_variants_sku ON product_variants(vendor_id, sku) WHERE sku IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX uq_product_variants_vendor_sku ON product_variants(vendor_id, sku) WHERE sku IS NOT NULL AND deleted_at IS NULL;

CREATE TRIGGER trigger_product_variants_updated_at
    BEFORE UPDATE ON product_variants
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();
