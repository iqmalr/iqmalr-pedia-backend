-- product_images: product gallery
CREATE TABLE product_images (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_id UUID REFERENCES product_variants(id) ON DELETE SET NULL,

    image_url VARCHAR(500) NOT NULL,
    thumbnail_url VARCHAR(500),
    alt_text VARCHAR(255),

    position INTEGER NOT NULL DEFAULT 0,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,

    width INTEGER,
    height INTEGER,
    file_size INTEGER,
    file_type VARCHAR(50),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_product_images_position CHECK (position >= 0)
);

CREATE INDEX idx_product_images_product_id ON product_images(product_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_images_variant_id ON product_images(variant_id) WHERE variant_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_product_images_is_primary ON product_images(product_id) WHERE is_primary = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_product_images_position ON product_images(product_id, position) WHERE deleted_at IS NULL;

CREATE TRIGGER trigger_product_images_updated_at
    BEFORE UPDATE ON product_images
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();
