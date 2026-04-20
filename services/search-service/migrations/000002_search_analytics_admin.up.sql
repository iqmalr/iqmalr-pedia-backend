-- US-013 analytics + US-012 admin config (PRD M3 §5.4)

CREATE TABLE IF NOT EXISTS search_query_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    query_norm TEXT NOT NULL,
    result_count INT NOT NULL DEFAULT 0,
    user_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_search_query_logs_created ON search_query_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_search_query_logs_query ON search_query_logs (query_norm);

CREATE TABLE IF NOT EXISTS search_click_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    query_norm TEXT NOT NULL,
    product_id TEXT NOT NULL,
    position INT NOT NULL,
    session_id TEXT,
    user_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_search_clicks_created ON search_click_events (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_search_clicks_position ON search_click_events (position);

CREATE TABLE IF NOT EXISTS search_synonyms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    synonym_set TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS search_stop_words (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    word TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS search_stop_words_word_uidx ON search_stop_words (LOWER(word));

CREATE TABLE IF NOT EXISTS search_field_boost (
    field_key TEXT PRIMARY KEY,
    weight DOUBLE PRECISION NOT NULL DEFAULT 1.0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO search_field_boost (field_key, weight) VALUES
    ('name', 3.0),
    ('description', 1.0),
    ('short_description', 1.0),
    ('sku', 1.5)
ON CONFLICT (field_key) DO NOTHING;
