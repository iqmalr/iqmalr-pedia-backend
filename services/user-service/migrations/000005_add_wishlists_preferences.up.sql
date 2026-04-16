-- Wishlists: user's saved products for later purchase.
CREATE TABLE IF NOT EXISTS user_wishlists (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID         NOT NULL,
    product_id UUID         NOT NULL,
    variant_id UUID,
    notes      TEXT,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT uq_wishlist_user_product UNIQUE (user_id, product_id, variant_id)
);

CREATE INDEX idx_user_wishlists_user_id ON user_wishlists(user_id);
CREATE INDEX idx_user_wishlists_product_id ON user_wishlists(product_id);

-- User preferences: notification settings, locale, theme.
CREATE TABLE IF NOT EXISTS user_preferences (
    user_id              UUID PRIMARY KEY,
    notification_order   BOOLEAN NOT NULL DEFAULT true,
    notification_promo   BOOLEAN NOT NULL DEFAULT true,
    notification_review  BOOLEAN NOT NULL DEFAULT true,
    notification_price   BOOLEAN NOT NULL DEFAULT false,
    language             VARCHAR(10) NOT NULL DEFAULT 'id',
    currency             VARCHAR(5)  NOT NULL DEFAULT 'IDR',
    theme                VARCHAR(10) NOT NULL DEFAULT 'light',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
