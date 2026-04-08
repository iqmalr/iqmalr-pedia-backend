-- Reverse migration: drop disputes table and its indexes.

DROP INDEX IF EXISTS idx_disputes_created_at;
DROP INDEX IF EXISTS idx_disputes_opened_by;
DROP INDEX IF EXISTS idx_disputes_status;
DROP INDEX IF EXISTS idx_disputes_order_id;

DROP TABLE IF EXISTS disputes;
