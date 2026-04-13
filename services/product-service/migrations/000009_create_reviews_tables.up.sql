CREATE TYPE review_status AS ENUM ('pending', 'approved', 'rejected', 'spam');

CREATE TABLE product_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    vendor_id UUID NOT NULL,
    order_id UUID,
    rating INTEGER NOT NULL,
    title VARCHAR(200),
    content TEXT NOT NULL,
    pros JSONB DEFAULT '[]',
    cons JSONB DEFAULT '[]',
    is_verified_purchase BOOLEAN NOT NULL DEFAULT FALSE,
    is_anonymous BOOLEAN NOT NULL DEFAULT FALSE,
    status review_status NOT NULL DEFAULT 'pending',
    helpful_count INTEGER NOT NULL DEFAULT 0,
    not_helpful_count INTEGER NOT NULL DEFAULT 0,
    vendor_response TEXT,
    vendor_responded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_product_reviews_rating CHECK (rating >= 1 AND rating <= 5),
    CONSTRAINT chk_product_reviews_content CHECK (LENGTH(content) >= 10)
);

CREATE UNIQUE INDEX uq_product_reviews_product_user ON product_reviews(product_id, user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_reviews_product_id ON product_reviews(product_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_product_reviews_rating ON product_reviews(product_id, rating) WHERE status = 'approved' AND deleted_at IS NULL;

CREATE TABLE product_review_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    review_id UUID NOT NULL REFERENCES product_reviews(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    thumbnail_url TEXT,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE product_review_helpful (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    review_id UUID NOT NULL REFERENCES product_reviews(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    is_helpful BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_product_review_helpful UNIQUE (review_id, user_id)
);
