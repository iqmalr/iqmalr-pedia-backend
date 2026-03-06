# IqmalrPedia - Media Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `media_db` |
| Service | Media Service |
| Port | 5441 |
| Purpose | Media files metadata, image variants, storage management |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `media_files` | Metadata file yang diupload |
| `media_variants` | Variants/resize dari image |
| `media_folders` | Folder organization untuk media |
| `media_access_logs` | Access tracking untuk analytics |

---

## 📊 Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                          media_db ERD                                    │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                        media_folders                              │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │ FK  parent_id       UUID (self-ref)                               │   │
│  │     user_id         UUID (owner, ref auth_db.users)               │   │
│  │     name            VARCHAR(255)                                  │   │
│  │     path            VARCHAR(500)                                  │   │
│  │     description     TEXT                                          │   │
│  │     is_public       BOOLEAN                                       │   │
│  │     file_count      INTEGER                                       │   │
│  │     total_size      BIGINT                                        │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  │     updated_at      TIMESTAMPTZ                                   │   │
│  │     deleted_at      TIMESTAMPTZ                                   │   │
│  └───────────────────────┬──────────────────────────────────────────┘   │
│                          │                                               │
│                          │ 1:N                                           │
│                          ▼                                               │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                         media_files                               │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │ FK  folder_id       UUID                                          │   │
│  │     user_id         UUID (ref auth_db.users)                      │   │
│  │     vendor_id       UUID (ref vendor_db.vendors)                  │   │
│  │     original_name   VARCHAR(255)                                  │   │
│  │     stored_name     VARCHAR(255)                                  │   │
│  │     file_path       VARCHAR(500)                                  │   │
│  │     file_url        VARCHAR(500)                                  │   │
│  │     mime_type       VARCHAR(100)                                  │   │
│  │     file_size       BIGINT                                        │   │
│  │     file_hash       VARCHAR(64) (SHA256)                          │   │
│  │     file_extension  VARCHAR(20)                                   │   │
│  │     storage_driver  ENUM (local, s3, minio)                       │   │
│  │     storage_bucket  VARCHAR(100)                                  │   │
│  │     entity_type     VARCHAR(50)                                   │   │
│  │     entity_id       UUID                                          │   │
│  │     is_image        BOOLEAN                                       │   │
│  │     width           INTEGER                                       │   │
│  │     height          INTEGER                                       │   │
│  │     aspect_ratio    DECIMAL(5,2)                                  │   │
│  │     alt_text        VARCHAR(255)                                  │   │
│  │     title           VARCHAR(255)                                  │   │
│  │     metadata        JSONB                                         │   │
│  │     is_public       BOOLEAN                                       │   │
│  │     is_temporary    BOOLEAN                                       │   │
│  │     download_count  INTEGER                                       │   │
│  │     last_accessed   TIMESTAMPTZ                                   │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  │     updated_at      TIMESTAMPTZ                                   │   │
│  │     deleted_at      TIMESTAMPTZ                                   │   │
│  └───────────────────────┬──────────────────────────────────────────┘   │
│                          │                                               │
│                          │ 1:N                                           │
│                          ▼                                               │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                        media_variants                             │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │ FK  file_id         UUID                                          │   │
│  │     variant_name    VARCHAR(50) (thumbnail, medium, large, etc)   │   │
│  │     file_path       VARCHAR(500)                                  │   │
│  │     file_url        VARCHAR(500)                                  │   │
│  │     file_size       BIGINT                                        │   │
│  │     width           INTEGER                                       │   │
│  │     height          INTEGER                                       │   │
│  │     quality         INTEGER                                       │   │
│  │     format          VARCHAR(10) (webp, jpg, png)                  │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                      media_access_logs                            │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │ FK  file_id         UUID                                          │   │
│  │     user_id         UUID                                          │   │
│  │     ip_address      VARCHAR(45)                                   │   │
│  │     user_agent      TEXT                                          │   │
│  │     referer         VARCHAR(500)                                  │   │
│  │     action          ENUM (view, download, share)                  │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. media_folders

Folder organization untuk media files.

```sql
CREATE TABLE media_folders (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Parent folder (for nested folders)
    parent_id UUID REFERENCES media_folders(id) ON DELETE SET NULL,
    
    -- Owner
    user_id UUID,  -- Reference ke auth_db.users.id (NULL if system folder)
    
    -- Folder Info
    name VARCHAR(255) NOT NULL,
    path VARCHAR(500) NOT NULL,        -- Full path: /products/images
    description TEXT,
    
    -- Permissions
    is_public BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Statistics
    file_count INTEGER NOT NULL DEFAULT 0,
    total_size BIGINT NOT NULL DEFAULT 0,  -- in bytes
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT uq_media_folders_parent_name UNIQUE (parent_id, name)
);

-- Comments
COMMENT ON TABLE media_folders IS 'Folder organization untuk media files';
COMMENT ON COLUMN media_folders.path IS 'Full folder path: /products/images';
COMMENT ON COLUMN media_folders.is_public IS 'Whether folder contents are publicly accessible';

-- Indexes
CREATE INDEX idx_media_folders_parent_id ON media_folders(parent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_media_folders_user_id ON media_folders(user_id);
CREATE INDEX idx_media_folders_path ON media_folders(path) WHERE deleted_at IS NULL;
```

### 2. media_files

Metadata file yang diupload.

```sql
-- Create enum for storage driver
CREATE TYPE storage_driver AS ENUM ('local', 's3', 'minio', 'gcs');

-- Create media_files table
CREATE TABLE media_files (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Folder reference
    folder_id UUID REFERENCES media_folders(id) ON DELETE SET NULL,
    
    -- Owner references (no FK constraints, cross-service)
    user_id UUID,    -- Reference ke auth_db.users.id
    vendor_id UUID,  -- Reference ke vendor_db.vendors.id
    
    -- File Info
    original_name VARCHAR(255) NOT NULL,     -- Original filename from upload
    stored_name VARCHAR(255) NOT NULL,       -- Generated unique filename
    file_path VARCHAR(500) NOT NULL,         -- Path in storage
    file_url VARCHAR(500) NOT NULL,          -- Full public URL
    mime_type VARCHAR(100) NOT NULL,         -- image/jpeg, image/png, etc.
    file_size BIGINT NOT NULL,               -- Size in bytes
    file_hash VARCHAR(64),                   -- SHA256 hash for deduplication
    file_extension VARCHAR(20),              -- jpg, png, pdf, etc.
    
    -- Storage Info
    storage_driver storage_driver NOT NULL DEFAULT 'minio',
    storage_bucket VARCHAR(100),             -- Bucket/container name
    storage_path VARCHAR(500),               -- Full path in storage
    
    -- Entity Association (for linking to specific entities)
    entity_type VARCHAR(50),                 -- product, vendor, user, etc.
    entity_id UUID,                          -- Reference to associated entity
    
    -- Image-specific metadata
    is_image BOOLEAN NOT NULL DEFAULT FALSE,
    width INTEGER,
    height INTEGER,
    aspect_ratio DECIMAL(5, 2),
    
    -- SEO/Accessibility
    alt_text VARCHAR(255),
    title VARCHAR(255),
    
    -- Additional metadata
    metadata JSONB DEFAULT '{}',             -- EXIF data, custom fields, etc.
    
    -- Permissions
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    is_temporary BOOLEAN NOT NULL DEFAULT FALSE,  -- Temporary upload, will be deleted
    
    -- Statistics
    download_count INTEGER NOT NULL DEFAULT 0,
    view_count INTEGER NOT NULL DEFAULT 0,
    last_accessed TIMESTAMPTZ,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_media_files_file_size CHECK (file_size > 0),
    CONSTRAINT chk_media_files_dimensions CHECK (
        (is_image = TRUE AND width IS NOT NULL AND height IS NOT NULL) OR
        (is_image = FALSE)
    )
);

-- Comments
COMMENT ON TABLE media_files IS 'Metadata file yang diupload';
COMMENT ON COLUMN media_files.original_name IS 'Original filename from user upload';
COMMENT ON COLUMN media_files.stored_name IS 'Generated unique filename (UUID-based)';
COMMENT ON COLUMN media_files.entity_type IS 'Associated entity type: product, vendor, user, category, etc.';
COMMENT ON COLUMN media_files.is_temporary IS 'Temporary file, will be deleted if not associated';

-- Indexes
CREATE INDEX idx_media_files_folder_id ON media_files(folder_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_media_files_user_id ON media_files(user_id);
CREATE INDEX idx_media_files_vendor_id ON media_files(vendor_id);
CREATE INDEX idx_media_files_entity ON media_files(entity_type, entity_id);
CREATE INDEX idx_media_files_mime_type ON media_files(mime_type);
CREATE INDEX idx_media_files_is_image ON media_files(is_image) WHERE is_image = TRUE;
CREATE INDEX idx_media_files_hash ON media_files(file_hash);
CREATE INDEX idx_media_files_created_at ON media_files(created_at DESC);
CREATE INDEX idx_media_files_temporary ON media_files(created_at) WHERE is_temporary = TRUE;
```

### 3. media_variants

Variants/resize dari image.

```sql
-- Create enum for variant type
CREATE TYPE media_variant_type AS ENUM (
    'thumbnail',     -- 150x150
    'small',         -- 300x300
    'medium',        -- 600x600
    'large',         -- 1200x1200
    'xlarge',        -- 1920x1920
    'original',      -- Original size (maybe compressed)
    'webp',          -- WebP format
    'avatar',        -- Profile avatar size
    'banner',        -- Banner size
    'icon'           -- Favicon/icon size
);

-- Create media_variants table
CREATE TABLE media_variants (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Parent file
    file_id UUID NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    
    -- Variant Info
    variant_name media_variant_type NOT NULL,
    
    -- File Info
    file_path VARCHAR(500) NOT NULL,
    file_url VARCHAR(500) NOT NULL,
    file_size BIGINT NOT NULL,
    
    -- Dimensions
    width INTEGER NOT NULL,
    height INTEGER NOT NULL,
    quality INTEGER,                        -- JPEG/WebP quality (1-100)
    
    -- Format
    format VARCHAR(10) NOT NULL,            -- webp, jpg, png
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_media_variants_file_variant UNIQUE (file_id, variant_name)
);

-- Comments
COMMENT ON TABLE media_variants IS 'Variants/resize dari image';
COMMENT ON COLUMN media_variants.variant_name IS 'Variant type: thumbnail, small, medium, large, etc.';
COMMENT ON COLUMN media_variants.quality IS 'Compression quality (1-100)';

-- Indexes
CREATE INDEX idx_media_variants_file_id ON media_variants(file_id);
CREATE INDEX idx_media_variants_variant_name ON media_variants(variant_name);
```

### 4. media_access_logs

Access tracking untuk analytics.

```sql
-- Create enum for access action
CREATE TYPE media_access_action AS ENUM ('view', 'download', 'share', 'delete');

-- Create media_access_logs table
CREATE TABLE media_access_logs (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- File reference
    file_id UUID NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    
    -- User reference (optional, for anonymous access)
    user_id UUID,  -- Reference ke auth_db.users.id
    
    -- Request info
    ip_address VARCHAR(45) NOT NULL,
    user_agent TEXT,
    referer VARCHAR(500),
    
    -- Action
    action media_access_action NOT NULL DEFAULT 'view',
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE media_access_logs IS 'Access tracking untuk media analytics';

-- Indexes
CREATE INDEX idx_media_access_logs_file_id ON media_access_logs(file_id);
CREATE INDEX idx_media_access_logs_user_id ON media_access_logs(user_id);
CREATE INDEX idx_media_access_logs_created_at ON media_access_logs(created_at DESC);
CREATE INDEX idx_media_access_logs_action ON media_access_logs(action);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
CREATE TRIGGER trigger_media_folders_updated_at
    BEFORE UPDATE ON media_folders
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_media_files_updated_at
    BEFORE UPDATE ON media_files
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Update folder statistics

```sql
CREATE OR REPLACE FUNCTION update_folder_statistics()
RETURNS TRIGGER AS $$
DECLARE
    old_folder_id UUID;
    new_folder_id UUID;
BEGIN
    old_folder_id := OLD.folder_id;
    new_folder_id := NEW.folder_id;
    
    -- If folder changed or file deleted
    IF TG_OP = 'DELETE' OR (TG_OP = 'UPDATE' AND old_folder_id IS DISTINCT FROM new_folder_id) THEN
        IF old_folder_id IS NOT NULL THEN
            UPDATE media_folders
            SET file_count = (
                    SELECT COUNT(*) FROM media_files 
                    WHERE folder_id = old_folder_id AND deleted_at IS NULL
                ),
                total_size = COALESCE((
                    SELECT SUM(file_size) FROM media_files 
                    WHERE folder_id = old_folder_id AND deleted_at IS NULL
                ), 0)
            WHERE id = old_folder_id;
        END IF;
    END IF;
    
    -- If new file added or folder changed
    IF TG_OP = 'INSERT' OR (TG_OP = 'UPDATE' AND old_folder_id IS DISTINCT FROM new_folder_id) THEN
        IF new_folder_id IS NOT NULL THEN
            UPDATE media_folders
            SET file_count = (
                    SELECT COUNT(*) FROM media_files 
                    WHERE folder_id = new_folder_id AND deleted_at IS NULL
                ),
                total_size = COALESCE((
                    SELECT SUM(file_size) FROM media_files 
                    WHERE folder_id = new_folder_id AND deleted_at IS NULL
                ), 0)
            WHERE id = new_folder_id;
        END IF;
    END IF;
    
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_folder_statistics
    AFTER INSERT OR UPDATE OR DELETE ON media_files
    FOR EACH ROW
    EXECUTE FUNCTION update_folder_statistics();
```

### 3. Update file access statistics

```sql
CREATE OR REPLACE FUNCTION update_file_access_stats()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE media_files
    SET 
        view_count = view_count + CASE WHEN NEW.action = 'view' THEN 1 ELSE 0 END,
        download_count = download_count + CASE WHEN NEW.action = 'download' THEN 1 ELSE 0 END,
        last_accessed = NOW()
    WHERE id = NEW.file_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_file_access_stats
    AFTER INSERT ON media_access_logs
    FOR EACH ROW
    EXECUTE FUNCTION update_file_access_stats();
```

### 4. Cleanup temporary files

```sql
CREATE OR REPLACE FUNCTION cleanup_temporary_files()
RETURNS void AS $$
DECLARE
    file_record RECORD;
BEGIN
    -- Delete temporary files older than 24 hours
    FOR file_record IN 
        SELECT id, file_path, storage_driver, storage_bucket
        FROM media_files 
        WHERE is_temporary = TRUE 
          AND created_at < NOW() - INTERVAL '24 hours'
          AND deleted_at IS NULL
    LOOP
        -- Mark as deleted (actual file deletion handled by application)
        UPDATE media_files SET deleted_at = NOW() WHERE id = file_record.id;
        
        -- Note: Actual file deletion from storage should be handled by application
        -- This could trigger a message to a cleanup worker
    END LOOP;
END;
$$ LANGUAGE plpgsql;
```

### 5. Auto-create image variants

```sql
CREATE OR REPLACE FUNCTION queue_image_variant_creation()
RETURNS TRIGGER AS $$
BEGIN
    -- Only for images
    IF NEW.is_image = TRUE AND (TG_OP = 'INSERT' OR OLD.is_image = FALSE) THEN
        -- Insert placeholder records for variants to be created
        INSERT INTO media_variants (file_id, variant_name, file_path, file_url, file_size, width, height, format)
        SELECT 
            NEW.id,
            unnest(ARRAY['thumbnail'::media_variant_type, 'small', 'medium', 'large']),
            '',  -- Will be updated after processing
            '',
            0,
            0,
            0,
            'webp'
        ON CONFLICT (file_id, variant_name) DO NOTHING;
        
        -- Note: Actual variant creation should be handled by async worker
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_queue_image_variants
    AFTER INSERT OR UPDATE ON media_files
    FOR EACH ROW
    EXECUTE FUNCTION queue_image_variant_creation();
```

---

## 📊 Views

### 1. Media Files with Variants

```sql
CREATE VIEW v_media_files_with_variants AS
SELECT 
    mf.id,
    mf.original_name,
    mf.file_url AS original_url,
    mf.mime_type,
    mf.file_size,
    mf.width,
    mf.height,
    mf.is_image,
    mf.entity_type,
    mf.entity_id,
    mf.created_at,
    -- Variant URLs
    MAX(CASE WHEN mv.variant_name = 'thumbnail' THEN mv.file_url END) AS thumbnail_url,
    MAX(CASE WHEN mv.variant_name = 'small' THEN mv.file_url END) AS small_url,
    MAX(CASE WHEN mv.variant_name = 'medium' THEN mv.file_url END) AS medium_url,
    MAX(CASE WHEN mv.variant_name = 'large' THEN mv.file_url END) AS large_url
FROM media_files mf
LEFT JOIN media_variants mv ON mf.id = mv.file_id
WHERE mf.deleted_at IS NULL
GROUP BY mf.id;
```

### 2. User Media Summary

```sql
CREATE VIEW v_user_media_summary AS
SELECT 
    user_id,
    COUNT(*) AS total_files,
    COUNT(*) FILTER (WHERE is_image = TRUE) AS image_count,
    COUNT(*) FILTER (WHERE is_image = FALSE) AS document_count,
    SUM(file_size) AS total_size,
    MAX(created_at) AS last_upload_at
FROM media_files
WHERE deleted_at IS NULL
GROUP BY user_id;
```

### 3. Storage Statistics

```sql
CREATE VIEW v_storage_statistics AS
SELECT 
    storage_driver,
    mime_type,
    COUNT(*) AS file_count,
    SUM(file_size) AS total_size,
    AVG(file_size) AS avg_file_size,
    MIN(file_size) AS min_file_size,
    MAX(file_size) AS max_file_size
FROM media_files
WHERE deleted_at IS NULL
GROUP BY storage_driver, mime_type
ORDER BY storage_driver, total_size DESC;
```

---

## 📁 Predefined Folders

```sql
-- System folders
INSERT INTO media_folders (id, name, path, description, is_public) VALUES
(uuid_generate_v7(), 'Products', '/products', 'Product images', TRUE),
(uuid_generate_v7(), 'Vendors', '/vendors', 'Vendor logos and banners', TRUE),
(uuid_generate_v7(), 'Users', '/users', 'User avatars', TRUE),
(uuid_generate_v7(), 'Categories', '/categories', 'Category images', TRUE),
(uuid_generate_v7(), 'Banners', '/banners', 'Promotional banners', TRUE),
(uuid_generate_v7(), 'Reviews', '/reviews', 'Review images', TRUE),
(uuid_generate_v7(), 'Temp', '/temp', 'Temporary uploads', FALSE);
```

---

## 🖼️ Image Variant Presets

```javascript
// Application-level configuration for image variants
const IMAGE_PRESETS = {
    thumbnail: { width: 150, height: 150, quality: 75, format: 'webp' },
    small: { width: 300, height: 300, quality: 80, format: 'webp' },
    medium: { width: 600, height: 600, quality: 85, format: 'webp' },
    large: { width: 1200, height: 1200, quality: 85, format: 'webp' },
    xlarge: { width: 1920, height: 1920, quality: 90, format: 'webp' },
    avatar: { width: 200, height: 200, quality: 85, format: 'webp' },
    banner: { width: 1920, height: 400, quality: 90, format: 'webp' },
    icon: { width: 64, height: 64, quality: 80, format: 'webp' }
};
```

---

## 🧪 Sample Data

```sql
-- Insert media file
INSERT INTO media_files (
    folder_id, user_id, vendor_id, original_name, stored_name, 
    file_path, file_url, mime_type, file_size, file_extension,
    storage_driver, storage_bucket, entity_type, entity_id,
    is_image, width, height, alt_text
) VALUES (
    'folder-uuid',
    'user-uuid',
    'vendor-uuid',
    'product-image.jpg',
    'a1b2c3d4-e5f6-7890-abcd-ef1234567890.jpg',
    '/products/a1b2c3d4-e5f6-7890-abcd-ef1234567890.jpg',
    'https://cdn.iqmalrpedia.com/products/a1b2c3d4-e5f6-7890-abcd-ef1234567890.jpg',
    'image/jpeg',
    524288,
    'jpg',
    'minio',
    'iqmalrpedia-media',
    'product',
    'product-uuid',
    TRUE,
    1920,
    1080,
    'Product image for XYZ item'
);

-- Insert media variant
INSERT INTO media_variants (file_id, variant_name, file_path, file_url, file_size, width, height, format)
VALUES (
    'media-file-uuid',
    'thumbnail',
    '/products/thumb/a1b2c3d4-e5f6-7890-abcd-ef1234567890.webp',
    'https://cdn.iqmalrpedia.com/products/thumb/a1b2c3d4-e5f6-7890-abcd-ef1234567890.webp',
    15360,
    150,
    150,
    'webp'
);
```

---

## 🔒 File Type Validation

```sql
-- Allowed MIME types
CREATE TABLE allowed_mime_types (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    mime_type VARCHAR(100) NOT NULL UNIQUE,
    extension VARCHAR(20) NOT NULL,
    category VARCHAR(50) NOT NULL,  -- image, document, video, audio
    max_size BIGINT NOT NULL,       -- Max size in bytes
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

-- Insert allowed types
INSERT INTO allowed_mime_types (mime_type, extension, category, max_size) VALUES
-- Images
('image/jpeg', 'jpg', 'image', 5242880),      -- 5MB
('image/jpeg', 'jpeg', 'image', 5242880),
('image/png', 'png', 'image', 5242880),
('image/webp', 'webp', 'image', 5242880),
('image/gif', 'gif', 'image', 5242880),

-- Documents
('application/pdf', 'pdf', 'document', 10485760),  -- 10MB
('application/msword', 'doc', 'document', 10485760),
('application/vnd.openxmlformats-officedocument.wordprocessingml.document', 'docx', 'document', 10485760),
('application/vnd.ms-excel', 'xls', 'document', 10485760),
('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet', 'xlsx', 'document', 10485760);
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [02-auth-database.md](./02-auth-database.md)
