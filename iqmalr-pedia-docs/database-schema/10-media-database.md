# IqmalrPedia - Media Service Database Schema

## Database Information

| Property | Value |
|----------|-------|
| Database Name | `media_db` |
| Service | Media Service |
| Port | 5432 |
| Purpose | Cloudinary media metadata, image variants, access tracking |
| Storage Backend | Cloudinary CDN (upload, transform, deliver) |

> **ADR Note (2026-04-13):** This schema follows a Cloudinary-first design. All media
> is stored in Cloudinary; the database tracks metadata, URLs, and ownership only.
> The original storage-agnostic design (local/S3/MinIO) was superseded because
> product-service and vendor-service already use Cloudinary exclusively.

---

## Tables Overview

| Table | Description |
|-------|-------------|
| `media_files` | Cloudinary upload metadata (public_id, URLs, dimensions, tags) |
| `media_variants` | Cloudinary-derived transformation URLs (thumbnail, medium, large) |

---

## 1. media_files

Stores metadata for every media asset uploaded to Cloudinary.

```sql
CREATE TABLE media_files (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    public_id         VARCHAR(500) NOT NULL,
    resource_type     VARCHAR(50)  NOT NULL DEFAULT 'image',
    format            VARCHAR(20),
    original_filename VARCHAR(255),
    url               TEXT         NOT NULL,
    secure_url        TEXT         NOT NULL,
    width             INTEGER,
    height            INTEGER,
    file_size         BIGINT,
    folder            VARCHAR(255),
    tags              JSONB        NOT NULL DEFAULT '[]',
    context           JSONB        NOT NULL DEFAULT '{}',
    owner_type        VARCHAR(50),
    owner_id          UUID,
    access            VARCHAR(20)  NOT NULL DEFAULT 'public',
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ,

    CONSTRAINT uq_media_files_public_id UNIQUE (public_id)
);
```

### Column Reference

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID PK | Auto-generated primary key |
| `public_id` | VARCHAR(500) UNIQUE | Cloudinary public ID (e.g. `iqmalrpedia/products/uuid/uuid`) |
| `resource_type` | VARCHAR(50) | `image`, `video`, `raw` |
| `format` | VARCHAR(20) | File format after upload (webp, jpg, png, mp4) |
| `original_filename` | VARCHAR(255) | Original filename from upload |
| `url` | TEXT | Cloudinary HTTP URL |
| `secure_url` | TEXT | Cloudinary HTTPS URL |
| `width` | INTEGER | Image/video width in pixels |
| `height` | INTEGER | Image/video height in pixels |
| `file_size` | BIGINT | File size in bytes |
| `folder` | VARCHAR(255) | Cloudinary folder (e.g. `products`, `vendors/logos`) |
| `tags` | JSONB | Array of tags for filtering `["product", "electronics"]` |
| `context` | JSONB | Key-value metadata `{"productId": "uuid", "type": "main"}` |
| `owner_type` | VARCHAR(50) | Owner entity type (`vendor`, `user`, `admin`) |
| `owner_id` | UUID | Owner entity ID (cross-service reference) |
| `access` | VARCHAR(20) | Access level: `public` or `private` |
| `deleted_at` | TIMESTAMPTZ | Soft delete timestamp |

### Indexes

```sql
CREATE INDEX idx_media_files_public_id  ON media_files(public_id)           WHERE deleted_at IS NULL;
CREATE INDEX idx_media_files_folder     ON media_files(folder)              WHERE deleted_at IS NULL;
CREATE INDEX idx_media_files_owner      ON media_files(owner_type, owner_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_media_files_deleted_at ON media_files(deleted_at);
CREATE INDEX idx_media_files_created_at ON media_files(created_at DESC)     WHERE deleted_at IS NULL;
CREATE INDEX idx_media_files_tags       ON media_files USING gin(tags);
```

---

## 2. media_variants

Stores Cloudinary-derived transformation URLs linked to a parent media_file.
Each variant is a named transformation (thumbnail, small, medium, large, etc.)
generated via Cloudinary URL transformation parameters.

```sql
CREATE TABLE media_variants (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    media_file_id UUID        NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    name          VARCHAR(50) NOT NULL,
    url           TEXT        NOT NULL,
    width         INTEGER,
    height        INTEGER,
    file_size     BIGINT,
    quality       INTEGER,
    format        VARCHAR(20),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_media_variants_file_name UNIQUE (media_file_id, name)
);
```

### Column Reference

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID PK | Auto-generated primary key |
| `media_file_id` | UUID FK | Reference to parent media_files.id |
| `name` | VARCHAR(50) | Variant name: `thumbnail`, `small`, `medium`, `large`, `avatar`, `banner` |
| `url` | TEXT | Full Cloudinary transformation URL |
| `width` | INTEGER | Variant width in pixels |
| `height` | INTEGER | Variant height in pixels |
| `file_size` | BIGINT | Variant file size in bytes |
| `quality` | INTEGER | Compression quality (1-100) |
| `format` | VARCHAR(20) | Variant format (webp, jpg, png) |

### Indexes

```sql
CREATE INDEX idx_media_variants_media_file_id ON media_variants(media_file_id);
```

---

## Triggers

### Auto-update updated_at

```sql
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
```

---

## Cloudinary Folder Structure

```
iqmalrpedia/
├── products/{product_id}/{image_id}     # Product images
├── vendors/{vendor_id}/logo             # Vendor logos
├── vendors/{vendor_id}/banner           # Vendor banners
├── users/{user_id}/avatar               # User avatars (future)
├── reviews/{review_id}/{image_id}       # Review images (future)
└── misc/                                # General uploads
```

---

## Common Queries

### List media by folder
```sql
SELECT * FROM media_files
WHERE folder = 'products' AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT 20 OFFSET 0;
```

### Filter by tags (JSONB containment)
```sql
SELECT * FROM media_files
WHERE tags @> '["product"]' AND deleted_at IS NULL;
```

### Get media with variants
```sql
SELECT f.*, v.name AS variant_name, v.url AS variant_url, v.width AS variant_width, v.height AS variant_height
FROM media_files f
LEFT JOIN media_variants v ON v.media_file_id = f.id
WHERE f.id = $1 AND f.deleted_at IS NULL;
```

---

## Migration Files

| File | Description |
|------|-------------|
| `000001_create_media_tables.up.sql` | Creates media_files, media_variants, indexes, trigger |
| `000001_create_media_tables.down.sql` | Drops all tables and functions |
| `000002_add_variant_columns.up.sql` | Adds file_size, quality, format to media_variants |
| `000002_add_variant_columns.down.sql` | Drops file_size, quality, format columns |
