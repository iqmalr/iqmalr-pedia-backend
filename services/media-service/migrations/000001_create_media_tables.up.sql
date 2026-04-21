-- Enable pgcrypto for gen_random_uuid() if not already enabled.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ============================================================
-- media_files
-- Stores Cloudinary upload metadata for all media assets.
-- ============================================================
CREATE TABLE IF NOT EXISTS media_files (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    public_id        VARCHAR(500) NOT NULL,
    resource_type    VARCHAR(50)  NOT NULL DEFAULT 'image',
    format           VARCHAR(20),
    original_filename VARCHAR(255),
    url              TEXT         NOT NULL,
    secure_url       TEXT         NOT NULL,
    width            INTEGER,
    height           INTEGER,
    file_size        BIGINT,
    folder           VARCHAR(255),
    tags             JSONB        NOT NULL DEFAULT '[]',
    context          JSONB        NOT NULL DEFAULT '{}',
    owner_type       VARCHAR(50),
    owner_id         UUID,
    access           VARCHAR(20)  NOT NULL DEFAULT 'public',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ,

    CONSTRAINT uq_media_files_public_id UNIQUE (public_id)
);

CREATE INDEX IF NOT EXISTS idx_media_files_public_id   ON media_files(public_id)          WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_media_files_folder      ON media_files(folder)              WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_media_files_owner       ON media_files(owner_type, owner_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_media_files_deleted_at  ON media_files(deleted_at);
CREATE INDEX IF NOT EXISTS idx_media_files_created_at  ON media_files(created_at DESC)     WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_media_files_tags        ON media_files USING gin(tags);

-- ============================================================
-- media_variants
-- Stores Cloudinary-derived transformation URLs linked to a parent media_file.
-- ============================================================
CREATE TABLE IF NOT EXISTS media_variants (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    media_file_id UUID        NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    name          VARCHAR(50) NOT NULL,
    url           TEXT        NOT NULL,
    width         INTEGER,
    height        INTEGER,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_media_variants_file_name UNIQUE (media_file_id, name)
);

CREATE INDEX IF NOT EXISTS idx_media_variants_media_file_id ON media_variants(media_file_id);

-- ============================================================
-- Trigger: keep updated_at current on every UPDATE.
-- ============================================================
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_media_files_updated_at
    BEFORE UPDATE ON media_files
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
