-- Enable uuid-ossp extension for uuid_generate_v7()
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================
-- Enum types
-- ============================================================
CREATE TYPE coupon_type AS ENUM ('percentage', 'fixed', 'shipping', 'bogo');
CREATE TYPE coupon_applicable_type AS ENUM ('all', 'products', 'categories', 'vendors');
CREATE TYPE coupon_status AS ENUM ('draft', 'active', 'expired', 'disabled');

CREATE TYPE promotion_type AS ENUM ('discount', 'bundle', 'gift', 'cashback');
CREATE TYPE discount_type AS ENUM ('percentage', 'fixed');
CREATE TYPE promotion_status AS ENUM ('draft', 'scheduled', 'active', 'ended', 'cancelled');

CREATE TYPE flash_sale_status AS ENUM ('draft', 'scheduled', 'active', 'ended', 'cancelled');
CREATE TYPE flash_sale_product_status AS ENUM ('active', 'sold_out', 'disabled');

CREATE TYPE banner_position AS ENUM ('hero', 'carousel', 'sidebar', 'footer', 'popup', 'category', 'product');
CREATE TYPE banner_status AS ENUM ('draft', 'scheduled', 'active', 'ended', 'disabled');
CREATE TYPE banner_target_type AS ENUM ('all', 'new_user', 'registered', 'segment', 'premium');

CREATE TYPE voucher_type AS ENUM ('percentage', 'fixed', 'shipping', 'cashback');
CREATE TYPE voucher_source AS ENUM ('welcome', 'referral', 'loyalty', 'campaign', 'manual', 'birthday', 'anniversary');
CREATE TYPE voucher_status AS ENUM ('active', 'used', 'expired', 'cancelled');

-- ============================================================
-- uuid_generate_v7 polyfill (if not already available)
-- ============================================================
CREATE OR REPLACE FUNCTION uuid_generate_v7()
RETURNS UUID AS $$
DECLARE
    unix_ts_ms BIGINT;
    uuid_bytes BYTEA;
BEGIN
    unix_ts_ms = (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::BIGINT;
    uuid_bytes = SET_BYTE(
        SET_BYTE(
            overlay(
                gen_random_uuid()::TEXT::BYTEA
                PLACING substring(int8send(unix_ts_ms) FROM 3)
                FROM 1 FOR 6
            ),
            6, (GET_BYTE(gen_random_uuid()::TEXT::BYTEA, 6) & 15) | 112
        ),
        8, (GET_BYTE(gen_random_uuid()::TEXT::BYTEA, 8) & 63) | 128
    );
    RETURN encode(uuid_bytes, 'hex')::UUID;
END;
$$ LANGUAGE plpgsql VOLATILE;

-- ============================================================
-- 1. coupons
-- ============================================================
CREATE TABLE coupons (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type coupon_type NOT NULL DEFAULT 'percentage',
    value DECIMAL(15, 2) NOT NULL,
    max_discount DECIMAL(15, 2),
    min_order_value DECIMAL(15, 2) NOT NULL DEFAULT 0,
    usage_limit INTEGER,
    usage_count INTEGER NOT NULL DEFAULT 0,
    usage_per_user INTEGER NOT NULL DEFAULT 1,
    applicable_type coupon_applicable_type NOT NULL DEFAULT 'all',
    applicable_ids JSONB DEFAULT '[]',
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    status coupon_status NOT NULL DEFAULT 'draft',
    is_first_purchase BOOLEAN NOT NULL DEFAULT FALSE,
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    is_stackable BOOLEAN NOT NULL DEFAULT FALSE,
    applicable_regions JSONB DEFAULT '[]',
    applicable_payment_methods JSONB DEFAULT '[]',
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_coupons_code UNIQUE (code),
    CONSTRAINT chk_coupons_value CHECK (value > 0),
    CONSTRAINT chk_coupons_percentage CHECK (
        (type = 'percentage' AND value <= 100) OR type != 'percentage'
    ),
    CONSTRAINT chk_coupons_max_discount CHECK (max_discount IS NULL OR max_discount > 0),
    CONSTRAINT chk_coupons_dates CHECK (end_date > start_date),
    CONSTRAINT chk_coupons_usage_limit CHECK (usage_limit IS NULL OR usage_limit > 0),
    CONSTRAINT chk_coupons_usage_per_user CHECK (usage_per_user > 0)
);

CREATE INDEX idx_coupons_code ON coupons(code) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_status ON coupons(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_dates ON coupons(start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_type ON coupons(type) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_applicable_type ON coupons(applicable_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_created_at ON coupons(created_at DESC);
CREATE INDEX idx_coupons_active ON coupons(status, start_date, end_date)
    WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_coupons_applicable_ids ON coupons USING gin(applicable_ids)
    WHERE deleted_at IS NULL;

-- ============================================================
-- 2. coupon_usages
-- ============================================================
CREATE TABLE coupon_usages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    coupon_id UUID NOT NULL REFERENCES coupons(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL,
    order_id UUID NOT NULL,
    discount_amount DECIMAL(15, 2) NOT NULL,
    order_value DECIMAL(15, 2) NOT NULL,
    applied_products JSONB DEFAULT '[]',
    ip_address VARCHAR(45),
    user_agent TEXT,
    used_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_coupon_usages_discount CHECK (discount_amount >= 0),
    CONSTRAINT chk_coupon_usages_order_value CHECK (order_value >= 0),
    CONSTRAINT uq_coupon_usages_order UNIQUE (order_id, coupon_id)
);

CREATE INDEX idx_coupon_usages_coupon_id ON coupon_usages(coupon_id);
CREATE INDEX idx_coupon_usages_user_id ON coupon_usages(user_id);
CREATE INDEX idx_coupon_usages_order_id ON coupon_usages(order_id);
CREATE INDEX idx_coupon_usages_used_at ON coupon_usages(used_at DESC);
CREATE INDEX idx_coupon_usages_user_coupon ON coupon_usages(user_id, coupon_id);

-- ============================================================
-- 3. promotions
-- ============================================================
CREATE TABLE promotions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    type promotion_type NOT NULL DEFAULT 'discount',
    discount_type discount_type,
    discount_value DECIMAL(15, 2),
    max_discount DECIMAL(15, 2),
    min_order_value DECIMAL(15, 2) DEFAULT 0,
    min_quantity INTEGER DEFAULT 1,
    bundle_settings JSONB,
    gift_product_ids JSONB DEFAULT '[]',
    cashback_percentage DECIMAL(5, 2),
    max_cashback DECIMAL(15, 2),
    cashback_validity_days INTEGER DEFAULT 30,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    status promotion_status NOT NULL DEFAULT 'draft',
    banner_url VARCHAR(500),
    banner_mobile_url VARCHAR(500),
    thumbnail_url VARCHAR(500),
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    show_countdown BOOLEAN NOT NULL DEFAULT TRUE,
    show_badge BOOLEAN NOT NULL DEFAULT TRUE,
    badge_text VARCHAR(50),
    badge_color VARCHAR(20),
    meta_title VARCHAR(60),
    meta_description VARCHAR(160),
    target_audience VARCHAR(50) DEFAULT 'all',
    applicable_regions JSONB DEFAULT '[]',
    applicable_platforms JSONB DEFAULT '["web", "mobile", "api"]',
    total_views INTEGER NOT NULL DEFAULT 0,
    total_participations INTEGER NOT NULL DEFAULT 0,
    total_revenue DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_discount_given DECIMAL(15, 2) NOT NULL DEFAULT 0,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_promotions_slug UNIQUE (slug),
    CONSTRAINT chk_promotions_discount_value CHECK (discount_value IS NULL OR discount_value > 0),
    CONSTRAINT chk_promotions_max_discount CHECK (max_discount IS NULL OR max_discount > 0),
    CONSTRAINT chk_promotions_dates CHECK (end_date > start_date),
    CONSTRAINT chk_promotions_percentage CHECK (
        discount_type != 'percentage' OR discount_value <= 100
    )
);

CREATE INDEX idx_promotions_slug ON promotions(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_status ON promotions(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_dates ON promotions(start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_type ON promotions(type) WHERE deleted_at IS NULL;
CREATE INDEX idx_promotions_featured ON promotions(is_featured)
    WHERE is_featured = TRUE AND status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_promotions_active ON promotions(status, start_date, end_date)
    WHERE status IN ('scheduled', 'active') AND deleted_at IS NULL;
CREATE INDEX idx_promotions_created_at ON promotions(created_at DESC);

-- ============================================================
-- 4. promotion_products
-- ============================================================
CREATE TABLE promotion_products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    promotion_id UUID NOT NULL REFERENCES promotions(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    variant_id UUID,
    discount_type discount_type,
    discount_value DECIMAL(15, 2),
    max_discount DECIMAL(15, 2),
    is_bundle_main BOOLEAN DEFAULT FALSE,
    is_bundle_bonus BOOLEAN DEFAULT FALSE,
    is_gift BOOLEAN DEFAULT FALSE,
    bundle_quantity INTEGER DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_promotion_products_discount CHECK (discount_value IS NULL OR discount_value > 0),
    CONSTRAINT uq_promotion_products UNIQUE (promotion_id, product_id, variant_id)
);

CREATE INDEX idx_promotion_products_promotion_id ON promotion_products(promotion_id);
CREATE INDEX idx_promotion_products_product_id ON promotion_products(product_id);
CREATE INDEX idx_promotion_products_variant_id ON promotion_products(variant_id);
CREATE INDEX idx_promotion_products_sort ON promotion_products(promotion_id, sort_order);

-- ============================================================
-- 5. flash_sales
-- ============================================================
CREATE TABLE flash_sales (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    status flash_sale_status NOT NULL DEFAULT 'draft',
    banner_url VARCHAR(500),
    banner_mobile_url VARCHAR(500),
    background_color VARCHAR(20) DEFAULT '#FF0000',
    text_color VARCHAR(20) DEFAULT '#FFFFFF',
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    show_timer BOOLEAN NOT NULL DEFAULT TRUE,
    show_stock_progress BOOLEAN NOT NULL DEFAULT TRUE,
    notify_before_minutes INTEGER DEFAULT 30,
    is_notification_sent BOOLEAN NOT NULL DEFAULT FALSE,
    max_items_per_user INTEGER DEFAULT 5,
    allow_cart BOOLEAN NOT NULL DEFAULT TRUE,
    total_products INTEGER NOT NULL DEFAULT 0,
    total_stock INTEGER NOT NULL DEFAULT 0,
    total_sold INTEGER NOT NULL DEFAULT 0,
    total_revenue DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_visitors INTEGER NOT NULL DEFAULT 0,
    peak_concurrent_users INTEGER NOT NULL DEFAULT 0,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_flash_sales_slug UNIQUE (slug),
    CONSTRAINT chk_flash_sales_times CHECK (end_time > start_time),
    CONSTRAINT chk_flash_sales_notify_before CHECK (
        notify_before_minutes IS NULL OR notify_before_minutes >= 0
    )
);

CREATE INDEX idx_flash_sales_slug ON flash_sales(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_flash_sales_status ON flash_sales(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_flash_sales_times ON flash_sales(start_time, end_time) WHERE deleted_at IS NULL;
CREATE INDEX idx_flash_sales_featured ON flash_sales(is_featured)
    WHERE is_featured = TRUE AND status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_flash_sales_active ON flash_sales(status, start_time, end_time)
    WHERE status IN ('scheduled', 'active') AND deleted_at IS NULL;
CREATE INDEX idx_flash_sales_created_at ON flash_sales(created_at DESC);

-- ============================================================
-- 6. flash_sale_products
-- ============================================================
CREATE TABLE flash_sale_products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    flash_sale_id UUID NOT NULL REFERENCES flash_sales(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    variant_id UUID,
    original_price DECIMAL(15, 2) NOT NULL,
    flash_price DECIMAL(15, 2) NOT NULL,
    discount_percentage DECIMAL(5, 2) NOT NULL,
    stock_limit INTEGER NOT NULL,
    stock_sold INTEGER NOT NULL DEFAULT 0,
    stock_reserved INTEGER NOT NULL DEFAULT 0,
    max_per_user INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0,
    highlight_badge VARCHAR(50),
    status flash_sale_product_status NOT NULL DEFAULT 'active',
    view_count INTEGER NOT NULL DEFAULT 0,
    cart_add_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_flash_sale_products_price CHECK (flash_price > 0 AND flash_price < original_price),
    CONSTRAINT chk_flash_sale_products_discount CHECK (discount_percentage > 0 AND discount_percentage <= 100),
    CONSTRAINT chk_flash_sale_products_stock CHECK (stock_limit > 0),
    CONSTRAINT chk_flash_sale_products_max_per_user CHECK (max_per_user > 0),
    CONSTRAINT uq_flash_sale_products UNIQUE (flash_sale_id, product_id, variant_id)
);

CREATE INDEX idx_flash_sale_products_flash_sale_id ON flash_sale_products(flash_sale_id);
CREATE INDEX idx_flash_sale_products_product_id ON flash_sale_products(product_id);
CREATE INDEX idx_flash_sale_products_variant_id ON flash_sale_products(variant_id);
CREATE INDEX idx_flash_sale_products_status ON flash_sale_products(flash_sale_id, status);
CREATE INDEX idx_flash_sale_products_sort ON flash_sale_products(flash_sale_id, sort_order);
CREATE INDEX idx_flash_sale_products_discount ON flash_sale_products(discount_percentage DESC);
CREATE INDEX idx_flash_sale_products_available ON flash_sale_products(flash_sale_id, status)
    WHERE status = 'active';

-- ============================================================
-- 7. banners
-- ============================================================
CREATE TABLE banners (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    title VARCHAR(255) NOT NULL,
    subtitle VARCHAR(500),
    description TEXT,
    image_url VARCHAR(500) NOT NULL,
    image_mobile_url VARCHAR(500),
    image_alt VARCHAR(255),
    video_url VARCHAR(500),
    link_url VARCHAR(500),
    link_target VARCHAR(20) DEFAULT '_self',
    link_type VARCHAR(50),
    position banner_position NOT NULL DEFAULT 'hero',
    sort_order INTEGER NOT NULL DEFAULT 0,
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    status banner_status NOT NULL DEFAULT 'draft',
    target_type banner_target_type NOT NULL DEFAULT 'all',
    target_ids JSONB DEFAULT '[]',
    target_regions JSONB DEFAULT '[]',
    target_countries JSONB DEFAULT '[]',
    target_devices JSONB DEFAULT '["desktop", "mobile", "tablet"]',
    background_color VARCHAR(20),
    text_color VARCHAR(20),
    overlay_opacity DECIMAL(3, 2) DEFAULT 0,
    custom_css TEXT,
    animation_type VARCHAR(50),
    animation_duration INTEGER DEFAULT 500,
    popup_trigger VARCHAR(50),
    popup_delay_seconds INTEGER DEFAULT 0,
    popup_show_frequency VARCHAR(50) DEFAULT 'once_per_session',
    popup_dismiss_cookie_days INTEGER DEFAULT 7,
    impression_count INTEGER NOT NULL DEFAULT 0,
    click_count INTEGER NOT NULL DEFAULT 0,
    close_count INTEGER DEFAULT 0,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_banners_dates CHECK (
        start_date IS NULL OR end_date IS NULL OR end_date > start_date
    ),
    CONSTRAINT chk_banners_overlay CHECK (overlay_opacity >= 0 AND overlay_opacity <= 1)
);

CREATE INDEX idx_banners_position ON banners(position) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_status ON banners(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_dates ON banners(start_date, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_sort ON banners(position, sort_order)
    WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_banners_active ON banners(status, start_date, end_date, position)
    WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_banners_target_type ON banners(target_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_banners_created_at ON banners(created_at DESC);
CREATE INDEX idx_banners_target_ids ON banners USING gin(target_ids) WHERE deleted_at IS NULL;

-- ============================================================
-- 8. vouchers
-- ============================================================
CREATE TABLE vouchers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    code VARCHAR(50) NOT NULL,
    user_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type voucher_type NOT NULL DEFAULT 'percentage',
    value DECIMAL(15, 2) NOT NULL,
    max_discount DECIMAL(15, 2),
    min_order_value DECIMAL(15, 2) DEFAULT 0,
    applicable_product_ids JSONB DEFAULT '[]',
    applicable_category_ids JSONB DEFAULT '[]',
    applicable_vendor_ids JSONB DEFAULT '[]',
    source voucher_source NOT NULL DEFAULT 'manual',
    source_ref_id UUID,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    status voucher_status NOT NULL DEFAULT 'active',
    used_at TIMESTAMPTZ,
    order_id UUID,
    bonus_points INTEGER DEFAULT 0,
    cashback_amount DECIMAL(15, 2) DEFAULT 0,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_vouchers_code UNIQUE (code),
    CONSTRAINT chk_vouchers_value CHECK (value > 0),
    CONSTRAINT chk_vouchers_percentage CHECK (type != 'percentage' OR value <= 100),
    CONSTRAINT chk_vouchers_max_discount CHECK (max_discount IS NULL OR max_discount > 0),
    CONSTRAINT chk_vouchers_dates CHECK (end_date > start_date)
);

CREATE INDEX idx_vouchers_code ON vouchers(code);
CREATE INDEX idx_vouchers_user_id ON vouchers(user_id);
CREATE INDEX idx_vouchers_status ON vouchers(user_id, status);
CREATE INDEX idx_vouchers_dates ON vouchers(start_date, end_date);
CREATE INDEX idx_vouchers_source ON vouchers(source);
CREATE INDEX idx_vouchers_active ON vouchers(user_id, status, end_date) WHERE status = 'active';
CREATE INDEX idx_vouchers_created_at ON vouchers(created_at DESC);
CREATE INDEX idx_vouchers_applicable_products ON vouchers USING gin(applicable_product_ids);
CREATE INDEX idx_vouchers_applicable_categories ON vouchers USING gin(applicable_category_ids);
CREATE INDEX idx_vouchers_applicable_vendors ON vouchers USING gin(applicable_vendor_ids);

-- ============================================================
-- Triggers: auto-update updated_at
-- ============================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_coupons_updated_at
    BEFORE UPDATE ON coupons FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_promotions_updated_at
    BEFORE UPDATE ON promotions FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_promotion_products_updated_at
    BEFORE UPDATE ON promotion_products FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_flash_sales_updated_at
    BEFORE UPDATE ON flash_sales FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_flash_sale_products_updated_at
    BEFORE UPDATE ON flash_sale_products FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_banners_updated_at
    BEFORE UPDATE ON banners FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_vouchers_updated_at
    BEFORE UPDATE ON vouchers FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================
-- Trigger: auto-increment coupon usage_count
-- ============================================================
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
    AFTER INSERT ON coupon_usages FOR EACH ROW
    EXECUTE FUNCTION update_coupon_usage_count();

-- ============================================================
-- Trigger: flash sale stock statistics
-- ============================================================
CREATE OR REPLACE FUNCTION update_flash_sale_stock()
RETURNS TRIGGER AS $$
BEGIN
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

    IF NEW.stock_sold >= NEW.stock_limit THEN
        NEW.status := 'sold_out';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_flash_sale_product_stock
    BEFORE UPDATE ON flash_sale_products FOR EACH ROW
    EXECUTE FUNCTION update_flash_sale_stock();

-- ============================================================
-- Functions: auto-update statuses (called by cron or app)
-- ============================================================
CREATE OR REPLACE FUNCTION update_promotion_status()
RETURNS void AS $$
BEGIN
    UPDATE promotions SET status = 'active', updated_at = NOW()
    WHERE status = 'scheduled' AND start_date <= NOW() AND end_date > NOW();

    UPDATE promotions SET status = 'ended', updated_at = NOW()
    WHERE status = 'active' AND end_date <= NOW();
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION update_flash_sale_status()
RETURNS void AS $$
BEGIN
    UPDATE flash_sales SET status = 'active', updated_at = NOW()
    WHERE status = 'scheduled' AND start_time <= NOW() AND end_time > NOW();

    UPDATE flash_sales SET status = 'ended', updated_at = NOW()
    WHERE status = 'active' AND end_time <= NOW();
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION update_banner_status()
RETURNS void AS $$
BEGIN
    UPDATE banners SET status = 'active', updated_at = NOW()
    WHERE status = 'scheduled'
      AND (start_date IS NULL OR start_date <= NOW())
      AND (end_date IS NULL OR end_date > NOW());

    UPDATE banners SET status = 'ended', updated_at = NOW()
    WHERE status = 'active' AND end_date IS NOT NULL AND end_date <= NOW();
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION update_coupon_status()
RETURNS void AS $$
BEGIN
    UPDATE coupons SET status = 'expired', updated_at = NOW()
    WHERE status = 'active' AND end_date <= NOW() AND deleted_at IS NULL;
END;
$$ LANGUAGE plpgsql;
