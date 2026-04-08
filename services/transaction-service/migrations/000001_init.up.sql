-- Initial schema for transaction-service.
-- Creates all base tables previously managed by GORM AutoMigrate.
-- Schema is authoritative; GORM is used only for queries.
--
-- Table creation order respects FK dependencies:
--   coupons → carts → cart_items
--   payment_methods → orders → order_items → order_status_histories
--   payments → checkout_sessions → stock_reservations
--   transactions → withdrawals

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ─────────────────────────────────────────
-- coupons
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS coupons (
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),
    code            VARCHAR(50) NOT NULL,
    name            VARCHAR(255) NOT NULL,
    type            VARCHAR(50) NOT NULL,
    value           DECIMAL(15, 2) NOT NULL,
    min_order_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    max_discount    DECIMAL(15, 2),
    usage_limit     INTEGER,
    usage_per_user  INTEGER     NOT NULL DEFAULT 1,
    used_count      INTEGER     NOT NULL DEFAULT 0,
    valid_from      TIMESTAMPTZ NOT NULL,
    valid_until     TIMESTAMPTZ NOT NULL,
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    deleted_at      TIMESTAMPTZ,

    CONSTRAINT coupons_pkey PRIMARY KEY (id),
    CONSTRAINT coupons_code_key UNIQUE (code)
);

CREATE INDEX IF NOT EXISTS idx_coupons_deleted_at ON coupons (deleted_at);

-- ─────────────────────────────────────────
-- coupon_usages
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS coupon_usages (
    id                  UUID        NOT NULL DEFAULT gen_random_uuid(),
    coupon_id           UUID        NOT NULL,
    order_id            UUID        NOT NULL,
    user_id             UUID        NOT NULL,
    discount_amount     DECIMAL(15, 2) NOT NULL,
    discount_type       VARCHAR(50) NOT NULL,
    discount_value      DECIMAL(15, 2) NOT NULL,
    order_amount        DECIMAL(15, 2) NOT NULL,
    is_valid            BOOLEAN     NOT NULL DEFAULT TRUE,
    invalidated_at      TIMESTAMPTZ,
    invalidation_reason VARCHAR(500),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT coupon_usages_pkey PRIMARY KEY (id),
    CONSTRAINT idx_coupon_order UNIQUE (coupon_id, order_id)
);

-- ─────────────────────────────────────────
-- carts
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS carts (
    id              UUID           NOT NULL DEFAULT gen_random_uuid(),
    user_id         UUID,
    session_id      VARCHAR(255),
    coupon_id       UUID,
    subtotal        DECIMAL(15, 2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    shipping_cost   DECIMAL(15, 2) NOT NULL DEFAULT 0,
    tax_amount      DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_amount    DECIMAL(15, 2) NOT NULL DEFAULT 0,
    currency        VARCHAR(3)     NOT NULL DEFAULT 'IDR',
    status          VARCHAR(50)    NOT NULL DEFAULT 'active',
    notes           TEXT,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT carts_pkey PRIMARY KEY (id),
    CONSTRAINT carts_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES coupons (id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_carts_user_id    ON carts (user_id);
CREATE INDEX IF NOT EXISTS idx_carts_session_id ON carts (session_id);

-- ─────────────────────────────────────────
-- cart_items
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS cart_items (
    id            UUID           NOT NULL DEFAULT gen_random_uuid(),
    cart_id       UUID           NOT NULL,
    product_id    UUID           NOT NULL,
    variant_id    UUID,
    vendor_id     UUID           NOT NULL,
    product_name  VARCHAR(255)   NOT NULL,
    product_slug  VARCHAR(255),
    variant_name  VARCHAR(255),
    product_image VARCHAR(500),
    quantity      INTEGER        NOT NULL DEFAULT 1,
    price         DECIMAL(15, 2) NOT NULL,
    discount_price DECIMAL(15, 2),
    subtotal      DECIMAL(15, 2) NOT NULL,
    weight        DECIMAL(8, 2),
    is_available  BOOLEAN        NOT NULL DEFAULT TRUE,
    is_digital    BOOLEAN        NOT NULL DEFAULT FALSE,
    notes         TEXT,
    created_at    TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT cart_items_pkey PRIMARY KEY (id),
    CONSTRAINT cart_items_cart_id_fkey FOREIGN KEY (cart_id) REFERENCES carts (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cart_items_cart_id    ON cart_items (cart_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_product_id ON cart_items (product_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_vendor_id  ON cart_items (vendor_id);

-- ─────────────────────────────────────────
-- payment_methods
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS payment_methods (
    id             UUID           NOT NULL DEFAULT gen_random_uuid(),
    code           VARCHAR(50)    NOT NULL,
    name           VARCHAR(100)   NOT NULL,
    type           VARCHAR(50)    NOT NULL,
    provider       VARCHAR(50)    NOT NULL,
    fee_type       VARCHAR(20)    NOT NULL DEFAULT 'percentage',
    fee_percentage DECIMAL(5, 2)  NOT NULL DEFAULT 0,
    fee_fixed      DECIMAL(15, 2) NOT NULL DEFAULT 0,
    min_amount     DECIMAL(15, 2) NOT NULL DEFAULT 0,
    max_amount     DECIMAL(15, 2),
    config         JSONB          NOT NULL DEFAULT '{}',
    icon_url       VARCHAR(500),
    description    TEXT,
    instructions   TEXT,
    is_active      BOOLEAN        NOT NULL DEFAULT TRUE,
    sort_order     INTEGER        NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT payment_methods_pkey PRIMARY KEY (id),
    CONSTRAINT payment_methods_code_key UNIQUE (code)
);

CREATE INDEX IF NOT EXISTS idx_payment_methods_type ON payment_methods (type);

-- ─────────────────────────────────────────
-- orders
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS orders (
    id                  UUID           NOT NULL DEFAULT gen_random_uuid(),
    user_id             UUID           NOT NULL,
    order_number        VARCHAR(20)    NOT NULL,
    status              VARCHAR(30)    NOT NULL DEFAULT 'pending',
    payment_status      VARCHAR(30)    NOT NULL DEFAULT 'pending',
    fulfillment_status  VARCHAR(30)    NOT NULL DEFAULT 'unfulfilled',
    shipping_address    JSONB          NOT NULL,
    billing_address     JSONB,
    shipping_method     VARCHAR(100),
    shipping_provider   VARCHAR(100),
    shipping_service    VARCHAR(100),
    tracking_number     VARCHAR(100),
    tracking_url        VARCHAR(500),
    estimated_delivery  DATE,
    subtotal            DECIMAL(15, 2) NOT NULL,
    discount_amount     DECIMAL(15, 2) NOT NULL DEFAULT 0,
    shipping_cost       DECIMAL(15, 2) NOT NULL DEFAULT 0,
    tax_amount          DECIMAL(15, 2) NOT NULL DEFAULT 0,
    service_fee         DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_amount        DECIMAL(15, 2) NOT NULL,
    currency            VARCHAR(3)     NOT NULL DEFAULT 'IDR',
    coupon_id           UUID,
    coupon_code         VARCHAR(50),
    notes               TEXT,
    internal_notes      TEXT,
    confirmed_at        TIMESTAMPTZ,
    processed_at        TIMESTAMPTZ,
    shipped_at          TIMESTAMPTZ,
    delivered_at        TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    refunded_at         TIMESTAMPTZ,
    cancelled_by        UUID,
    cancellation_reason TEXT,
    source              VARCHAR(50)    NOT NULL DEFAULT 'web',
    ip_address          VARCHAR(45),
    user_agent          TEXT,
    created_at          TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ    NOT NULL DEFAULT now(),
    deleted_at          TIMESTAMPTZ,

    CONSTRAINT orders_pkey PRIMARY KEY (id),
    CONSTRAINT orders_order_number_key UNIQUE (order_number),
    CONSTRAINT orders_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES coupons (id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_orders_user_id           ON orders (user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status            ON orders (status);
CREATE INDEX IF NOT EXISTS idx_orders_payment_status    ON orders (payment_status);
CREATE INDEX IF NOT EXISTS idx_orders_fulfillment_status ON orders (fulfillment_status);
CREATE INDEX IF NOT EXISTS idx_orders_coupon_id         ON orders (coupon_id);
CREATE INDEX IF NOT EXISTS idx_orders_deleted_at        ON orders (deleted_at);
-- indexes also added by 000002_order_stats_indexes (IF NOT EXISTS — no-op if already present)
CREATE INDEX IF NOT EXISTS idx_orders_created_at        ON orders (created_at);
CREATE INDEX IF NOT EXISTS idx_orders_status_created_at ON orders (status, created_at);

-- ─────────────────────────────────────────
-- order_items
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS order_items (
    id                 UUID           NOT NULL DEFAULT gen_random_uuid(),
    order_id           UUID           NOT NULL,
    product_id         UUID           NOT NULL,
    variant_id         UUID,
    vendor_id          UUID           NOT NULL,
    product_name       VARCHAR(255)   NOT NULL,
    product_slug       VARCHAR(255),
    variant_name       VARCHAR(255),
    product_image      VARCHAR(500),
    sku                VARCHAR(100),
    quantity           INTEGER        NOT NULL,
    price              DECIMAL(15, 2) NOT NULL,
    discount_price     DECIMAL(15, 2),
    subtotal           DECIMAL(15, 2) NOT NULL,
    weight             DECIMAL(8, 2),
    total_weight       DECIMAL(10, 2),
    status             VARCHAR(30)    NOT NULL DEFAULT 'pending',
    is_digital         BOOLEAN        NOT NULL DEFAULT FALSE,
    download_url       VARCHAR(500),
    download_expiry    TIMESTAMPTZ,
    download_count     INTEGER        NOT NULL DEFAULT 0,
    max_downloads      INTEGER,
    fulfilled_quantity INTEGER        NOT NULL DEFAULT 0,
    fulfilled_at       TIMESTAMPTZ,
    tracking_number    VARCHAR(100),
    tracking_url       VARCHAR(500),
    shipped_at         TIMESTAMPTZ,
    delivered_at       TIMESTAMPTZ,
    vendor_amount      DECIMAL(15, 2),
    refund_quantity    INTEGER        NOT NULL DEFAULT 0,
    refund_amount      DECIMAL(15, 2) NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT order_items_pkey PRIMARY KEY (id),
    CONSTRAINT order_items_order_id_fkey FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id   ON order_items (order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items (product_id);
CREATE INDEX IF NOT EXISTS idx_order_items_variant_id ON order_items (variant_id);
CREATE INDEX IF NOT EXISTS idx_order_items_vendor_id  ON order_items (vendor_id);
CREATE INDEX IF NOT EXISTS idx_order_items_status     ON order_items (status);

-- ─────────────────────────────────────────
-- order_status_histories
-- GORM default table name for OrderStatusHistory (no TableName() override).
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS order_status_histories (
    id                      UUID        NOT NULL DEFAULT gen_random_uuid(),
    order_id                UUID        NOT NULL,
    order_item_id           UUID,
    status_from             VARCHAR(30),
    status_to               VARCHAR(30) NOT NULL,
    payment_status_from     VARCHAR(30),
    payment_status_to       VARCHAR(30),
    fulfillment_status_from VARCHAR(30),
    fulfillment_status_to   VARCHAR(30),
    item_status_from        VARCHAR(30),
    item_status_to          VARCHAR(30),
    reason                  TEXT,
    notes                   TEXT,
    changed_by              UUID,
    changed_by_type         VARCHAR(50) NOT NULL DEFAULT 'system',
    changed_by_name         VARCHAR(255),
    metadata                JSONB       NOT NULL DEFAULT '{}',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT order_status_histories_pkey PRIMARY KEY (id),
    CONSTRAINT order_status_histories_order_id_fkey FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_order_status_histories_order_id      ON order_status_histories (order_id);
CREATE INDEX IF NOT EXISTS idx_order_status_histories_order_item_id ON order_status_histories (order_item_id);

-- ─────────────────────────────────────────
-- payments
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS payments (
    id                   UUID           NOT NULL DEFAULT gen_random_uuid(),
    order_id             UUID           NOT NULL,
    payment_number       VARCHAR(30)    NOT NULL,
    reference_number     VARCHAR(100),
    payment_method_id    UUID           NOT NULL,
    payment_method_code  VARCHAR(50)    NOT NULL,
    payment_method_name  VARCHAR(100)   NOT NULL,
    provider             VARCHAR(50)    NOT NULL,
    provider_payment_id  VARCHAR(255),
    provider_response    JSONB,
    type                 VARCHAR(30)    NOT NULL DEFAULT 'payment',
    amount               DECIMAL(15, 2) NOT NULL,
    fee                  DECIMAL(15, 2) NOT NULL DEFAULT 0,
    net_amount           DECIMAL(15, 2) NOT NULL,
    currency             VARCHAR(3)     NOT NULL DEFAULT 'IDR',
    status               VARCHAR(30)    NOT NULL DEFAULT 'pending',
    payment_details      JSONB          NOT NULL DEFAULT '{}',
    paid_at              TIMESTAMPTZ,
    expired_at           TIMESTAMPTZ,
    cancelled_at         TIMESTAMPTZ,
    refunded_at          TIMESTAMPTZ,
    verified_at          TIMESTAMPTZ,
    verified_by          UUID,
    notes                TEXT,
    failure_reason       TEXT,
    failure_code         VARCHAR(50),
    callback_received_at TIMESTAMPTZ,
    callback_data        JSONB,
    created_at           TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT payments_pkey PRIMARY KEY (id),
    CONSTRAINT payments_payment_number_key UNIQUE (payment_number),
    CONSTRAINT payments_order_id_fkey FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_payments_order_id           ON payments (order_id);
CREATE INDEX IF NOT EXISTS idx_payments_reference_number   ON payments (reference_number);
CREATE INDEX IF NOT EXISTS idx_payments_provider           ON payments (provider);
CREATE INDEX IF NOT EXISTS idx_payments_provider_payment_id ON payments (provider_payment_id);
CREATE INDEX IF NOT EXISTS idx_payments_status             ON payments (status);

-- ─────────────────────────────────────────
-- checkout_sessions
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS checkout_sessions (
    id               UUID           NOT NULL DEFAULT gen_random_uuid(),
    user_id          UUID,
    session_id       VARCHAR(255),
    cart_id          UUID           NOT NULL,
    cart_snapshot    JSONB          NOT NULL,
    shipping_address JSONB,
    shipping_method  VARCHAR(100),
    shipping_cost    DECIMAL(15, 2) NOT NULL DEFAULT 0,
    promo_code       VARCHAR(50),
    discount_amount  DECIMAL(15, 2) NOT NULL DEFAULT 0,
    status           VARCHAR(50)    NOT NULL DEFAULT 'active',
    expires_at       TIMESTAMPTZ    NOT NULL,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT checkout_sessions_pkey PRIMARY KEY (id),
    CONSTRAINT checkout_sessions_cart_id_fkey FOREIGN KEY (cart_id) REFERENCES carts (id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_checkout_sessions_user_id    ON checkout_sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_checkout_sessions_session_id ON checkout_sessions (session_id);
CREATE INDEX IF NOT EXISTS idx_checkout_sessions_cart_id    ON checkout_sessions (cart_id);
CREATE INDEX IF NOT EXISTS idx_checkout_sessions_status     ON checkout_sessions (status);
CREATE INDEX IF NOT EXISTS idx_checkout_sessions_expires_at ON checkout_sessions (expires_at);

-- ─────────────────────────────────────────
-- stock_reservations
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS stock_reservations (
    id                  UUID        NOT NULL DEFAULT gen_random_uuid(),
    checkout_session_id UUID        NOT NULL,
    product_id          UUID        NOT NULL,
    variant_id          UUID,
    quantity            INTEGER     NOT NULL,
    released            BOOLEAN     NOT NULL DEFAULT FALSE,
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT stock_reservations_pkey PRIMARY KEY (id),
    CONSTRAINT stock_reservations_checkout_session_id_fkey
        FOREIGN KEY (checkout_session_id) REFERENCES checkout_sessions (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_stock_reservations_checkout_session_id ON stock_reservations (checkout_session_id);
CREATE INDEX IF NOT EXISTS idx_stock_reservations_product_id          ON stock_reservations (product_id);
CREATE INDEX IF NOT EXISTS idx_stock_reservations_released            ON stock_reservations (released);
CREATE INDEX IF NOT EXISTS idx_stock_reservations_expires_at          ON stock_reservations (expires_at);

-- ─────────────────────────────────────────
-- transactions  (vendor ledger)
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS transactions (
    id                 UUID           NOT NULL DEFAULT gen_random_uuid(),
    vendor_id          UUID           NOT NULL,
    order_id           UUID,
    order_item_id      UUID,
    withdrawal_id      UUID,
    transaction_number VARCHAR(30)    NOT NULL,
    type               VARCHAR(50)    NOT NULL,
    amount             DECIMAL(15, 2) NOT NULL,
    balance_before     DECIMAL(15, 2) NOT NULL,
    balance_after      DECIMAL(15, 2) NOT NULL,
    currency           VARCHAR(3)     NOT NULL DEFAULT 'IDR',
    status             VARCHAR(50)    NOT NULL DEFAULT 'completed',
    description        TEXT           NOT NULL,
    metadata           JSONB          NOT NULL DEFAULT '{}',
    scheduled_at       TIMESTAMPTZ,
    processed_at       TIMESTAMPTZ,
    created_at         TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT transactions_pkey PRIMARY KEY (id),
    CONSTRAINT transactions_transaction_number_key UNIQUE (transaction_number),
    CONSTRAINT transactions_order_item_id_fkey
        FOREIGN KEY (order_item_id) REFERENCES order_items (id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_transactions_vendor_id          ON transactions (vendor_id);
CREATE INDEX IF NOT EXISTS idx_transactions_order_id           ON transactions (order_id);
CREATE INDEX IF NOT EXISTS idx_transactions_order_item_id      ON transactions (order_item_id);
CREATE INDEX IF NOT EXISTS idx_transactions_withdrawal_id      ON transactions (withdrawal_id);
CREATE INDEX IF NOT EXISTS idx_transactions_type               ON transactions (type);
CREATE INDEX IF NOT EXISTS idx_transactions_status             ON transactions (status);

-- ─────────────────────────────────────────
-- withdrawals
-- vendor_id is a cross-service UUID (no FK to an external service table).
-- ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS withdrawals (
    id                 UUID           NOT NULL DEFAULT gen_random_uuid(),
    vendor_id          UUID           NOT NULL,
    bank_account_id    UUID,
    withdrawal_number  VARCHAR(20)    NOT NULL,
    requested_amount   DECIMAL(15, 2) NOT NULL,
    fee                DECIMAL(15, 2) NOT NULL DEFAULT 0,
    net_amount         DECIMAL(15, 2) NOT NULL,
    currency           VARCHAR(3)     NOT NULL DEFAULT 'IDR',
    status             VARCHAR(50)    NOT NULL DEFAULT 'pending',
    bank_name          VARCHAR(100)   NOT NULL,
    bank_code          VARCHAR(10),
    account_number     VARCHAR(50)    NOT NULL,
    account_holder     VARCHAR(255)   NOT NULL,
    transfer_reference VARCHAR(255),
    transfer_receipt   VARCHAR(500),
    approved_by        UUID,
    approved_at        TIMESTAMPTZ,
    processed_by       UUID,
    processed_at       TIMESTAMPTZ,
    completed_at       TIMESTAMPTZ,
    failed_at          TIMESTAMPTZ,
    failure_reason     TEXT,
    failure_code       VARCHAR(50),
    rejected_by        UUID,
    rejected_at        TIMESTAMPTZ,
    rejection_reason   TEXT,
    notes              TEXT,
    internal_notes     TEXT,
    created_at         TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ    NOT NULL DEFAULT now(),

    CONSTRAINT withdrawals_pkey PRIMARY KEY (id),
    CONSTRAINT withdrawals_withdrawal_number_key UNIQUE (withdrawal_number)
);

CREATE INDEX IF NOT EXISTS idx_withdrawals_vendor_id       ON withdrawals (vendor_id);
CREATE INDEX IF NOT EXISTS idx_withdrawals_bank_account_id ON withdrawals (bank_account_id);
CREATE INDEX IF NOT EXISTS idx_withdrawals_status          ON withdrawals (status);
