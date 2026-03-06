# IqmalrPedia - Media Service API Contract

## 📋 Service Information

| Property | Value |
|----------|-------|
| Service Name | Media Service |
| Port | 8010 |
| Base URL | `/api/v1/media` |
| Storage Provider | **Cloudinary** |
| Description | Media files upload, transformation, optimization |

---

## ☁️ Cloudinary Integration

Media Service menggunakan **Cloudinary** sebagai storage dan image processing provider:

### Features
- **Auto-format**: Otomatis konversi ke WebP/AVIF untuk browser modern
- **Responsive images**: Generate multiple sizes secara otomatis
- **Lazy loading**: Blur placeholder untuk lazy loading
- **CDN delivery**: Asset delivery via Cloudinary CDN
- **Transformations**: On-the-fly image transformations

### Cloudinary Configuration
```
Cloud Name: iqmalrpedia
Upload Preset: ecommerce_upload
Folder Structure:
  - iqmalrpedia/products/
  - iqmalrpedia/vendors/
  - iqmalrpedia/users/
  - iqmalrpedia/banners/
  - iqmalrpedia/reviews/
  - iqmalrpedia/misc/
```

---

## 📡 Endpoints

### 1. Upload Media

Upload file ke Cloudinary.

**Endpoint:** `POST /media/upload`

**Authentication:** Required

**Request:** multipart/form-data

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| file | file | Yes | File to upload (image/video) |
| folder | string | No | Folder path (default: misc) |
| public_id | string | No | Custom public ID |
| entity_type | string | No | Associated entity type |
| entity_id | string | No | Associated entity ID |
| tags | string | No | Comma-separated tags |
| context | string | No | JSON context metadata |
| alt_text | string | No | Alt text for accessibility |
| title | string | No | Image title |

**Allowed Folders:**
- `products` - Product images
- `vendors` - Vendor logos, banners
- `users` - User avatars
- `banners` - Promotional banners
- `reviews` - Review images
- `misc` - Miscellaneous files

**Success Response (201 Created):**
```json
{
  "success": true,
  "message": "Media uploaded successfully",
  "data": {
    "id": "media-001",
    "public_id": "iqmalrpedia/products/laptop-asus-rog-abc123",
    "original_filename": "laptop-photo.jpg",
    "resource_type": "image",
    "format": "jpg",
    "original_url": "https://res.cloudinary.com/iqmalrpedia/image/upload/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
    "secure_url": "https://res.cloudinary.com/iqmalrpedia/image/upload/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
    "transformations": {
      "thumbnail": {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_150,w_150/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
        "width": 150,
        "height": 150
      },
      "small": {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_300,w_300/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
        "width": 300,
        "height": 300
      },
      "medium": {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_600,w_600/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
        "width": 600,
        "height": 600
      },
      "large": {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_1200,w_1200/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
        "width": 1200,
        "height": 1200
      },
      "webp": {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/f_webp/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.webp"
      },
      "avif": {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/f_avif/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.avif"
      },
      "blur_placeholder": {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_20,w_20,e_blur:1000/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg"
      }
    },
    "metadata": {
      "width": 1920,
      "height": 1080,
      "bytes": 524288,
      "aspect_ratio": 1.78
    },
    "folder": "products",
    "entity_type": "product",
    "entity_id": "product-id",
    "alt_text": "Laptop ASUS ROG Strix G15",
    "title": "ASUS ROG Laptop",
    "tags": ["laptop", "gaming", "asus"],
    "created_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 2. Upload Multiple Media

Upload multiple files sekaligus.

**Endpoint:** `POST /media/upload-multiple`

**Authentication:** Required

**Request:** multipart/form-data

| Field | Type | Required |
|-------|------|----------|
| files | file[] | Yes (max 10 files) |
| folder | string | No |
| entity_type | string | No |
| entity_id | string | No |

**Success Response (201 Created):**
```json
{
  "success": true,
  "message": "Media uploaded successfully",
  "data": {
    "uploaded": [
      {
        "id": "media-001",
        "public_id": "iqmalrpedia/products/img-1",
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/.../img-1.jpg",
        "thumbnail": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_150,w_150/.../img-1.jpg"
      },
      {
        "id": "media-002",
        "public_id": "iqmalrpedia/products/img-2",
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/.../img-2.jpg",
        "thumbnail": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_150,w_150/.../img-2.jpg"
      }
    ],
    "failed": [],
    "total_uploaded": 2,
    "total_failed": 0
  }
}
```

---

### 3. Get Media by ID

Detail media.

**Endpoint:** `GET /media/:id`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Media retrieved successfully",
  "data": {
    "id": "media-001",
    "public_id": "iqmalrpedia/products/laptop-asus-rog-abc123",
    "original_filename": "laptop-photo.jpg",
    "resource_type": "image",
    "format": "jpg",
    "original_url": "https://res.cloudinary.com/iqmalrpedia/image/upload/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
    "secure_url": "https://res.cloudinary.com/iqmalrpedia/image/upload/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
    "urls": {
      "original": "https://res.cloudinary.com/iqmalrpedia/image/upload/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
      "thumbnail": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_150,w_150/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
      "small": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_300,w_300/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
      "medium": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_600,w_600/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
      "large": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_1200,w_1200/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
      "webp": "https://res.cloudinary.com/iqmalrpedia/image/upload/f_webp/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.webp",
      "avif": "https://res.cloudinary.com/iqmalrpedia/image/upload/f_avif/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.avif",
      "blur_placeholder": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_20,w_20,e_blur:1000/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg"
    },
    "metadata": {
      "width": 1920,
      "height": 1080,
      "bytes": 524288,
      "aspect_ratio": 1.78,
      "format": "jpg",
      "resource_type": "image",
      "created_at_cloudinary": "2025-01-18T14:00:00Z"
    },
    "user_id": "user-id",
    "vendor_id": "vendor-id",
    "entity_type": "product",
    "entity_id": "product-id",
    "alt_text": "Laptop ASUS ROG Strix G15",
    "title": "ASUS ROG Laptop",
    "tags": ["laptop", "gaming"],
    "download_count": 0,
    "created_at": "2025-01-18T14:00:00Z",
    "updated_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 4. Update Media Metadata

Update metadata media (bukan file-nya).

**Endpoint:** `PUT /media/:id`

**Authentication:** Required (Owner)

**Request Body:**
```json
{
  "alt_text": "Updated alt text",
  "title": "Updated title",
  "tags": ["new", "tags"]
}
```

---

### 5. Delete Media

Hapus media dari Cloudinary.

**Endpoint:** `DELETE /media/:id`

**Authentication:** Required (Owner)

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Media deleted successfully",
  "data": {
    "id": "media-001",
    "public_id": "iqmalrpedia/products/laptop-asus-rog-abc123",
    "deleted": true,
    "deleted_at": "2025-01-18T15:00:00Z"
  }
}
```

---

### 6. Get Media by Entity

Daftar media berdasarkan entity.

**Endpoint:** `GET /media/entity/:entityType/:entityId`

**Authentication:** Optional

**Query Parameters:**
| Param | Type | Description |
|-------|------|-------------|
| page | int | Page number |
| limit | int | Items per page |
| sort | string | created_at, filename |

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Media retrieved successfully",
  "data": {
    "entity_type": "product",
    "entity_id": "product-id",
    "media": [
      {
        "id": "media-001",
        "public_id": "iqmalrpedia/products/img-1",
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/.../img-1.jpg",
        "thumbnail": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_150,w_150/.../img-1.jpg",
        "alt_text": "Product image 1",
        "is_primary": true
      }
    ],
    "pagination": {...}
  }
}
```

---

### 7. Get Transformation URL

Generate transformation URL on-the-fly.

**Endpoint:** `POST /media/transform`

**Authentication:** Optional

**Request Body:**
```json
{
  "public_id": "iqmalrpedia/products/laptop-asus-rog-abc123",
  "transformations": {
    "width": 500,
    "height": 500,
    "crop": "fill",
    "gravity": "auto",
    "quality": "auto",
    "format": "webp",
    "effects": [
      {
        "effect": "sharpen",
        "value": 100
      },
      {
        "effect": "blur",
        "value": 0
      }
    ]
  }
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Transformation URL generated",
  "data": {
    "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,g_auto,h_500,q_auto,w_500,e_sharpen:100,f_webp/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.webp",
    "secure_url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,g_auto,h_500,q_auto,w_500,e_sharpen:100,f_webp/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.webp",
    "transformation_string": "c_fill,g_auto,h_500,q_auto,w_500,e_sharpen:100,f_webp"
  }
}
```

---

### 8. Generate Responsive Image

Generate responsive image srcset.

**Endpoint:** `GET /media/:id/responsive`

**Authentication:** Optional

**Query Parameters:**
| Param | Type | Description |
|-------|------|-------------|
| sizes | string | Comma-separated widths (e.g., "300,600,1200") |
| format | string | webp, avif, auto |

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Responsive image data generated",
  "data": {
    "public_id": "iqmalrpedia/products/laptop-asus-rog-abc123",
    "src": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_1200/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
    "srcset": [
      {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_300/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
        "width": 300
      },
      {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_600/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
        "width": 600
      },
      {
        "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_1200/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
        "width": 1200
      }
    ],
    "srcset_webp": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_300,f_webp/... 300w, https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_600,f_webp/... 600w, ...",
    "sizes": "(max-width: 600px) 300px, (max-width: 1200px) 600px, 1200px",
    "blur_placeholder": "https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_20,w_20,e_blur:1000/v1705576800/iqmalrpedia/products/laptop-asus-rog-abc123.jpg",
    "aspect_ratio": 1.78
  }
}
```

---

### 9. Get Signed Upload URL

Generate signed URL untuk direct upload ke Cloudinary (client-side upload).

**Endpoint:** `POST /media/signed-upload`

**Authentication:** Required

**Request Body:**
```json
{
  "folder": "products",
  "public_id": "custom-filename",
  "tags": ["product", "upload"],
  "context": {
    "user_id": "user-id",
    "entity_type": "product"
  },
  "max_file_size": 5242880
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Signed upload URL generated",
  "data": {
    "upload_url": "https://api.cloudinary.com/v1_1/iqmalrpedia/image/upload",
    "api_key": "123456789012345",
    "signature": "abc123def456...",
    "timestamp": 1705576800,
    "params": {
      "folder": "iqmalrpedia/products",
      "public_id": "custom-filename",
      "tags": "product,upload",
      "context": "user_id=user-id|entity_type=product",
      "upload_preset": "ecommerce_upload"
    },
    "expires_at": "2025-01-18T14:30:00Z",
    "max_file_size": 5242880,
    "allowed_formats": ["jpg", "png", "webp", "gif"]
  }
}
```

---

### 10. Confirm Upload

Konfirmasi upload yang dilakukan client-side.

**Endpoint:** `POST /media/confirm-upload`

**Authentication:** Required

**Request Body:**
```json
{
  "public_id": "iqmalrpedia/products/custom-filename",
  "entity_type": "product",
  "entity_id": "product-id",
  "alt_text": "Product image"
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Upload confirmed and registered",
  "data": {
    "id": "media-new",
    "public_id": "iqmalrpedia/products/custom-filename",
    "url": "https://res.cloudinary.com/iqmalrpedia/image/upload/.../custom-filename.jpg"
  }
}
```

---

## 🔧 Predefined Transformations

### Product Images
```javascript
// Thumbnail (150x150)
c_fill,h_150,w_150,q_auto,f_auto

// Small (300x300)
c_fill,h_300,w_300,q_auto,f_auto

// Medium (600x600)
c_fill,h_600,w_600,q_auto,f_auto

// Large (1200x1200)
c_fill,h_1200,w_1200,q_auto,f_auto

// Hero/Detail (1920x1920)
c_limit,w_1920,q_auto,f_auto
```

### Vendor Logo
```javascript
// Logo square (200x200)
c_fill,h_200,w_200,q_auto,f_auto

// Logo thumbnail (100x100)
c_fill,h_100,w_100,q_auto,f_auto
```

### Vendor Banner
```javascript
// Banner desktop (1920x400)
c_fill,h_400,w_1920,q_auto,f_auto

// Banner mobile (800x400)
c_fill,h_400,w_800,q_auto,f_auto
```

### User Avatar
```javascript
// Avatar (200x200)
c_fill,h_200,w_200,g_face,q_auto,f_auto

// Avatar small (50x50)
c_fill,h_50,w_50,g_face,q_auto,f_auto
```

---

## 📐 File Validation

### Allowed MIME Types
| Type | Extensions | Max Size |
|------|------------|----------|
| Image | jpg, jpeg, png, webp, gif | 5 MB |
| Image (vendor) | jpg, jpeg, png, webp | 5 MB |
| Video | mp4, webm, mov | 50 MB |

### Image Requirements
| Use Case | Min Width | Min Height | Recommended Ratio |
|----------|-----------|------------|-------------------|
| Product image | 500px | 500px | 1:1 |
| Vendor logo | 200px | 200px | 1:1 |
| Vendor banner | 1920px | 400px | 4.8:1 |
| User avatar | 200px | 200px | 1:1 |
| Banner promo | 1200px | 400px | 3:1 |

---

## 📊 Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `MEDIA_NOT_FOUND` | 404 | Media not found |
| `INVALID_FILE_TYPE` | 400 | File type not allowed |
| `FILE_TOO_LARGE` | 400 | File exceeds size limit |
| `UPLOAD_FAILED` | 500 | Upload to Cloudinary failed |
| `TRANSFORMATION_FAILED` | 400 | Image transformation failed |
| `INVALID_PUBLIC_ID` | 400 | Invalid Cloudinary public ID |
| `UNAUTHORIZED_ACCESS` | 403 | Not authorized to access media |
| `RATE_LIMIT_EXCEEDED` | 429 | Upload rate limit exceeded |

---

## ⚡ Cloudinary URL Examples

### Basic Transformations
```
# Resize to 300x300, auto quality, auto format
https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_300,w_300,q_auto,f_auto/v1705576800/iqmalrpedia/products/laptop.jpg

# Crop face detection
https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,g_face,h_200,w_200/v1705576800/iqmalrpedia/users/avatar.jpg

# WebP format
https://res.cloudinary.com/iqmalrpedia/image/upload/f_webp,q_auto/v1705576800/iqmalrpedia/products/laptop.webp

# Blur placeholder
https://res.cloudinary.com/iqmalrpedia/image/upload/c_fill,h_20,w_20,e_blur:1000/v1705576800/iqmalrpedia/products/laptop.jpg
```

---

## 💡 Client-Side Integration

### Direct Upload Example (JavaScript)
```javascript
// 1. Get signed upload URL
const { upload_url, api_key, signature, timestamp, params } = await fetch('/api/v1/media/signed-upload', {
  method: 'POST',
  headers: { 'Authorization': `Bearer ${token}` },
  body: JSON.stringify({ folder: 'products' })
}).then(r => r.json());

// 2. Upload directly to Cloudinary
const formData = new FormData();
formData.append('file', file);
formData.append('api_key', api_key);
formData.append('signature', signature);
formData.append('timestamp', timestamp);
formData.append('folder', params.folder);
formData.append('public_id', params.public_id);

const result = await fetch(upload_url, {
  method: 'POST',
  body: formData
}).then(r => r.json());

// 3. Confirm upload
await fetch('/api/v1/media/confirm-upload', {
  method: 'POST',
  headers: { 'Authorization': `Bearer ${token}` },
  body: JSON.stringify({
    public_id: result.public_id,
    entity_type: 'product',
    entity_id: productId
  })
});
```

### Responsive Image HTML
```html
<img
  src="https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_1200/q_auto/f_auto/products/laptop.jpg"
  srcset="
    https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_300/products/laptop.jpg 300w,
    https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_600/products/laptop.jpg 600w,
    https://res.cloudinary.com/iqmalrpedia/image/upload/c_limit,w_1200/products/laptop.jpg 1200w
  "
  sizes="(max-width: 600px) 300px, (max-width: 1200px) 600px, 1200px"
  alt="Product image"
  loading="lazy"
/>
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Previous:** [08-promotion-service-api.md](./08-promotion-service-api.md)
**Next:** [10-notification-service-api.md](./10-notification-service-api.md)
