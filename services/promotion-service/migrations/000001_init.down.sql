-- Drop triggers
DROP TRIGGER IF EXISTS trigger_flash_sale_product_stock ON flash_sale_products;
DROP TRIGGER IF EXISTS trigger_coupon_usage_count ON coupon_usages;
DROP TRIGGER IF EXISTS trigger_vouchers_updated_at ON vouchers;
DROP TRIGGER IF EXISTS trigger_banners_updated_at ON banners;
DROP TRIGGER IF EXISTS trigger_flash_sale_products_updated_at ON flash_sale_products;
DROP TRIGGER IF EXISTS trigger_flash_sales_updated_at ON flash_sales;
DROP TRIGGER IF EXISTS trigger_promotion_products_updated_at ON promotion_products;
DROP TRIGGER IF EXISTS trigger_promotions_updated_at ON promotions;
DROP TRIGGER IF EXISTS trigger_coupons_updated_at ON coupons;

-- Drop functions
DROP FUNCTION IF EXISTS update_coupon_status();
DROP FUNCTION IF EXISTS update_banner_status();
DROP FUNCTION IF EXISTS update_flash_sale_status();
DROP FUNCTION IF EXISTS update_promotion_status();
DROP FUNCTION IF EXISTS update_flash_sale_stock();
DROP FUNCTION IF EXISTS update_coupon_usage_count();
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP FUNCTION IF EXISTS uuid_generate_v7();

-- Drop tables (reverse order)
DROP TABLE IF EXISTS vouchers;
DROP TABLE IF EXISTS banners;
DROP TABLE IF EXISTS flash_sale_products;
DROP TABLE IF EXISTS flash_sales;
DROP TABLE IF EXISTS promotion_products;
DROP TABLE IF EXISTS promotions;
DROP TABLE IF EXISTS coupon_usages;
DROP TABLE IF EXISTS coupons;

-- Drop enum types
DROP TYPE IF EXISTS voucher_status;
DROP TYPE IF EXISTS voucher_source;
DROP TYPE IF EXISTS voucher_type;
DROP TYPE IF EXISTS banner_target_type;
DROP TYPE IF EXISTS banner_status;
DROP TYPE IF EXISTS banner_position;
DROP TYPE IF EXISTS flash_sale_product_status;
DROP TYPE IF EXISTS flash_sale_status;
DROP TYPE IF EXISTS promotion_status;
DROP TYPE IF EXISTS discount_type;
DROP TYPE IF EXISTS promotion_type;
DROP TYPE IF EXISTS coupon_status;
DROP TYPE IF EXISTS coupon_applicable_type;
DROP TYPE IF EXISTS coupon_type;
