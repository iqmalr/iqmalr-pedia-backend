ALTER TABLE media_variants
    DROP COLUMN IF EXISTS format,
    DROP COLUMN IF EXISTS quality,
    DROP COLUMN IF EXISTS file_size;
