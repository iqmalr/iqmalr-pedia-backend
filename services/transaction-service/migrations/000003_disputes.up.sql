-- Create disputes table for order dispute tracking.
-- Disputes are opened by users against orders and resolved by admins.

CREATE TABLE IF NOT EXISTS disputes (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id              UUID        NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    opened_by_user_id     UUID        NOT NULL,
    reason                TEXT        NOT NULL,
    status                VARCHAR(30) NOT NULL DEFAULT 'open',
    resolution_notes      TEXT,
    resolved_by_admin_id  UUID,
    resolved_at           TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT disputes_status_check CHECK (status IN ('open', 'under_review', 'resolved', 'rejected'))
);

CREATE INDEX IF NOT EXISTS idx_disputes_order_id      ON disputes (order_id);
CREATE INDEX IF NOT EXISTS idx_disputes_status        ON disputes (status);
CREATE INDEX IF NOT EXISTS idx_disputes_opened_by     ON disputes (opened_by_user_id);
CREATE INDEX IF NOT EXISTS idx_disputes_created_at    ON disputes (created_at);
