-- ============================================================
-- Loyalty enum types
-- ============================================================
CREATE TYPE loyalty_tier AS ENUM ('BRONZE', 'SILVER', 'GOLD', 'PLATINUM');
CREATE TYPE loyalty_transaction_type AS ENUM ('earn', 'redeem', 'expire', 'adjust');

-- ============================================================
-- loyalty_accounts: per-user loyalty balance and tier
-- ============================================================
CREATE TABLE loyalty_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    user_id UUID NOT NULL,
    total_points INTEGER NOT NULL DEFAULT 0,
    available_points INTEGER NOT NULL DEFAULT 0,
    lifetime_points INTEGER NOT NULL DEFAULT 0,
    tier loyalty_tier NOT NULL DEFAULT 'BRONZE',
    tier_updated_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_loyalty_accounts_user UNIQUE (user_id),
    CONSTRAINT chk_loyalty_available_points CHECK (available_points >= 0),
    CONSTRAINT chk_loyalty_total_points CHECK (total_points >= 0)
);

CREATE INDEX idx_loyalty_accounts_user_id ON loyalty_accounts(user_id);
CREATE INDEX idx_loyalty_accounts_tier ON loyalty_accounts(tier);

-- ============================================================
-- loyalty_transactions: earn/redeem/expire/adjust log
-- ============================================================
CREATE TABLE loyalty_transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    user_id UUID NOT NULL,
    type loyalty_transaction_type NOT NULL,
    points INTEGER NOT NULL,
    balance_after INTEGER NOT NULL,
    order_id UUID,
    description TEXT,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_loyalty_transactions_user_id ON loyalty_transactions(user_id);
CREATE INDEX idx_loyalty_transactions_type ON loyalty_transactions(user_id, type);
CREATE INDEX idx_loyalty_transactions_order_id ON loyalty_transactions(order_id);
CREATE INDEX idx_loyalty_transactions_created_at ON loyalty_transactions(created_at DESC);
CREATE INDEX idx_loyalty_transactions_expires ON loyalty_transactions(expires_at)
    WHERE expires_at IS NOT NULL AND type = 'earn';

-- ============================================================
-- Trigger: auto-update updated_at on loyalty_accounts
-- ============================================================
CREATE TRIGGER trigger_loyalty_accounts_updated_at
    BEFORE UPDATE ON loyalty_accounts FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
