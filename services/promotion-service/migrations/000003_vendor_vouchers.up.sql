-- Vendor Voucher feature: vendor-created store-level discount vouchers.

-- Enum types
CREATE TYPE vendor_voucher_type AS ENUM ('percentage', 'fixed_amount', 'free_shipping');
CREATE TYPE vendor_voucher_applicable AS ENUM ('all_products', 'specific_products');
CREATE TYPE vendor_voucher_status AS ENUM ('active', 'disabled', 'expired');

-- Main vendor vouchers table
CREATE TABLE vendor_vouchers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    vendor_id UUID NOT NULL,
    code VARCHAR(20) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type vendor_voucher_type NOT NULL DEFAULT 'percentage',
    value DECIMAL(15, 2) NOT NULL,
    max_discount DECIMAL(15, 2),
    min_order_value DECIMAL(15, 2) NOT NULL DEFAULT 0,
    applicable_to vendor_voucher_applicable NOT NULL DEFAULT 'all_products',
    usage_limit INTEGER,
    usage_count INTEGER NOT NULL DEFAULT 0,
    usage_per_user INTEGER NOT NULL DEFAULT 1,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    status vendor_voucher_status NOT NULL DEFAULT 'active',
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT uq_vendor_vouchers_code UNIQUE (code),
    CONSTRAINT chk_vv_value CHECK (value > 0),
    CONSTRAINT chk_vv_percentage CHECK (type != 'percentage' OR (value >= 1 AND value <= 99)),
    CONSTRAINT chk_vv_max_discount CHECK (max_discount IS NULL OR max_discount > 0),
    CONSTRAINT chk_vv_max_discount_required CHECK (type != 'percentage' OR max_discount IS NOT NULL),
    CONSTRAINT chk_vv_dates CHECK (end_date > start_date),
    CONSTRAINT chk_vv_usage_limit CHECK (usage_limit IS NULL OR usage_limit > 0),
    CONSTRAINT chk_vv_usage_per_user CHECK (usage_per_user > 0),
    CONSTRAINT chk_vv_min_order CHECK (min_order_value >= 0)
);

COMMENT ON TABLE vendor_vouchers IS 'Voucher diskon yang dibuat vendor untuk toko sendiri';
COMMENT ON COLUMN vendor_vouchers.vendor_id IS 'Ref vendor_db.vendors.id';
COMMENT ON COLUMN vendor_vouchers.min_order_value IS 'Minimum subtotal produk vendor di cart';

CREATE INDEX idx_vv_vendor_id ON vendor_vouchers(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_vv_code ON vendor_vouchers(code) WHERE deleted_at IS NULL;
CREATE INDEX idx_vv_status ON vendor_vouchers(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_vv_dates ON vendor_vouchers(start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_vv_vendor_status ON vendor_vouchers(vendor_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_vv_public_active ON vendor_vouchers(vendor_id, is_public, status, start_date, end_date)
    WHERE status = 'active' AND is_public = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_vv_created_at ON vendor_vouchers(created_at DESC);

-- Products linked to specific_products vouchers
CREATE TABLE vendor_voucher_products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    voucher_id UUID NOT NULL REFERENCES vendor_vouchers(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_vvp_voucher_product UNIQUE (voucher_id, product_id)
);

CREATE INDEX idx_vvp_voucher_id ON vendor_voucher_products(voucher_id);
CREATE INDEX idx_vvp_product_id ON vendor_voucher_products(product_id);

-- Usage tracking
CREATE TABLE vendor_voucher_usages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    voucher_id UUID NOT NULL REFERENCES vendor_vouchers(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL,
    order_id UUID NOT NULL,
    vendor_id UUID NOT NULL,
    discount_amount DECIMAL(15, 2) NOT NULL,
    order_value DECIMAL(15, 2) NOT NULL,
    applied_products JSONB DEFAULT '[]',
    used_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_vvu_discount CHECK (discount_amount >= 0),
    CONSTRAINT chk_vvu_order_value CHECK (order_value >= 0),
    CONSTRAINT uq_vvu_order_voucher UNIQUE (order_id, voucher_id)
);

CREATE INDEX idx_vvu_voucher_id ON vendor_voucher_usages(voucher_id);
CREATE INDEX idx_vvu_user_id ON vendor_voucher_usages(user_id);
CREATE INDEX idx_vvu_order_id ON vendor_voucher_usages(order_id);
CREATE INDEX idx_vvu_vendor_id ON vendor_voucher_usages(vendor_id);
CREATE INDEX idx_vvu_user_voucher ON vendor_voucher_usages(user_id, voucher_id);
CREATE INDEX idx_vvu_used_at ON vendor_voucher_usages(used_at DESC);

-- Triggers
CREATE TRIGGER trigger_vendor_vouchers_updated_at
    BEFORE UPDATE ON vendor_vouchers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE FUNCTION update_vendor_voucher_usage_count()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE vendor_vouchers
    SET usage_count = usage_count + 1, updated_at = NOW()
    WHERE id = NEW.voucher_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_vendor_voucher_usage_count
    AFTER INSERT ON vendor_voucher_usages
    FOR EACH ROW
    EXECUTE FUNCTION update_vendor_voucher_usage_count();

CREATE OR REPLACE FUNCTION revert_vendor_voucher_usage_count()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE vendor_vouchers
    SET usage_count = GREATEST(usage_count - 1, 0), updated_at = NOW()
    WHERE id = OLD.voucher_id;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_vendor_voucher_usage_revert
    AFTER DELETE ON vendor_voucher_usages
    FOR EACH ROW
    EXECUTE FUNCTION revert_vendor_voucher_usage_count();

-- Auto-expire active vendor vouchers past end_date
CREATE OR REPLACE FUNCTION update_vendor_voucher_status()
RETURNS void AS $$
BEGIN
    UPDATE vendor_vouchers
    SET status = 'expired',
        updated_at = NOW()
    WHERE status = 'active'
      AND end_date <= NOW()
      AND deleted_at IS NULL;
END;
$$ LANGUAGE plpgsql;

-- Generate vendor voucher code with cross-table uniqueness check
CREATE OR REPLACE FUNCTION generate_vendor_voucher_code(
    p_prefix VARCHAR DEFAULT 'VCH'
)
RETURNS VARCHAR AS $$
DECLARE
    v_code VARCHAR;
    v_exists BOOLEAN;
BEGIN
    LOOP
        v_code := p_prefix || '-' || UPPER(SUBSTRING(MD5(RANDOM()::TEXT) FROM 1 FOR 8));

        -- Check uniqueness across vendor_vouchers AND coupons
        SELECT EXISTS(
            SELECT 1 FROM vendor_vouchers WHERE code = v_code
            UNION ALL
            SELECT 1 FROM coupons WHERE code = v_code
        ) INTO v_exists;

        IF NOT v_exists THEN
            RETURN v_code;
        END IF;
    END LOOP;
END;
$$ LANGUAGE plpgsql;
