-- Product views tracking for recently_viewed feed section
CREATE TABLE IF NOT EXISTS product_views (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    viewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_product_views UNIQUE (user_id, product_id)
);

CREATE INDEX idx_product_views_user ON product_views(user_id, viewed_at DESC);
