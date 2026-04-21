-- Add missing columns to media_variants per spec review.
ALTER TABLE media_variants
    ADD COLUMN IF NOT EXISTS file_size BIGINT,
    ADD COLUMN IF NOT EXISTS quality   INTEGER,
    ADD COLUMN IF NOT EXISTS format    VARCHAR(20);

COMMENT ON COLUMN media_variants.file_size IS 'Variant file size in bytes';
COMMENT ON COLUMN media_variants.quality IS 'Cloudinary quality setting (1-100 or auto)';
COMMENT ON COLUMN media_variants.format IS 'Output format: webp, jpg, png, avif';
