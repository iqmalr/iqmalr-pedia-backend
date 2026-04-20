DROP TRIGGER IF EXISTS trg_media_files_updated_at ON media_files;
DROP FUNCTION IF EXISTS set_updated_at();

DROP TABLE IF EXISTS media_variants;
DROP TABLE IF EXISTS media_files;
