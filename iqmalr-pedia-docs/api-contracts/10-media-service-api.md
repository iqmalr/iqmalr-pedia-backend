# API Contract: Media Service (Cloudinary Integration)

## Service Overview

| Attribute | Value |
|-----------|-------|
| Service Name | Media Service |
| Base URL | `http://media-service:3010/api/v1` |
| Version | 1.0.0 |
| Description | Manages media assets using Cloudinary for storage, transformation, and delivery |

---

## Authentication

All endpoints require JWT authentication via API Gateway.

```
Authorization: Bearer {jwt_token}
```

### Role-based Access

| Endpoint Type | Roles |
|---------------|-------|
| Customer endpoints | customer |
| Vendor endpoints | vendor |
| Admin endpoints | admin |
| Internal endpoints | service |

---

## Cloudinary Configuration

### Folder Structure

```
iqmalrpedia/
├── products/
│   ├── original/
│   ├── thumbnails/
│   └── variants/
├── vendors/
│   ├── logos/
│   ├── banners/
│   └── documents/
├── users/
│   ├── avatars/
│   └── documents/
├── reviews/
│   └── images/
├── promotions/
│   ├── banners/
│   └── flash-sales/
└── misc/
    └── general/
```

### Upload Presets

| Preset | Use Case | Transformations |
|--------|----------|-----------------|
| product_image | Product images | Auto quality, webp format |
| vendor_logo | Vendor logos | Square crop, 200x200 |
| user_avatar | User avatars | Square crop, 150x150 |
| review_image | Review images | Max 800x800 |
| banner_image | Banner/promo | Max 1920x600 |

---

## Endpoints

### 1. Upload Media (Direct Upload)

**POST** `/media/upload`

Upload a single media file using base64 or multipart form.

#### Request (Multipart)

```http
POST /media/upload
Content-Type: multipart/form-data
Authorization: Bearer {token}
```

```
file: [binary file]
folder: products
resourceType: image
tags: product,electronics
context: productId=prod_123|variantId=var_456
transformation: {width: 1000, height: 1000, crop: "limit"}
```

#### Request (Base64)

```http
POST /media/upload
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "file": "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQAAAQ...",
  "folder": "products",
  "resourceType": "image",
  "publicId": "prod_123_main",
  "tags": ["product", "electronics"],
  "context": {
    "productId": "prod_123",
    "type": "main"
  },
  "transformation": {
    "width": 1000,
    "height": 1000,
    "crop": "limit",
    "quality": "auto"
  },
  "overwrite": false
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "mediaId": "med_abcdefgh123456",
    "publicId": "iqmalrpedia/products/prod_123_main",
    "resourceType": "image",
    "format": "webp",
    "originalFilename": "laptop-photo.jpg",
    "url": "https://res.cloudinary.com/dxyz123/image/upload/v1234567890/iqmalrpedia/products/prod_123_main.webp",
    "secureUrl": "https://res.cloudinary.com/dxyz123/image/upload/v1234567890/iqmalrpedia/products/prod_123_main.webp",
    "thumbnail": {
      "url": "https://res.cloudinary.com/dxyz123/image/upload/w_200,h_200,c_fill/iqmalrpedia/products/prod_123_main.webp",
      "width": 200,
      "height": 200
    },
    "dimensions": {
      "width": 1000,
      "height": 800
    },
    "fileSize": 125000,
    "bytes": 125000,
    "folder": "iqmalrpedia/products",
    "tags": ["product", "electronics"],
    "context": {
      "productId": "prod_123",
      "type": "main"
    },
    "createdAt": "2024-01-15T10:30:00Z",
    "etag": "abc123def456"
  }
}
```

---

### 2. Generate Upload Signature (Client Upload)

**GET** `/media/upload-signature`

Generate signature for direct client-side upload to Cloudinary.

#### Request

```http
GET /media/upload-signature?folder=products&tags=product&timestamp=1705315800
Authorization: Bearer {token}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| folder | string | yes | Target folder |
| tags | string | no | Comma-separated tags |
| timestamp | integer | no | Unix timestamp |
| transformation | string | no | Transformation string |
| publicId | string | no | Custom public ID |

#### Response

```json
{
  "success": true,
  "data": {
    "signature": "abcdefgh123456789abcdef",
    "timestamp": 1705315800,
    "apiKey": "123456789012345",
    "cloudName": "dxyz123",
    "uploadUrl": "https://api.cloudinary.com/v1_1/dxyz123/image/upload",
    "expiresAt": "2024-01-15T10:45:00Z",
    "params": {
      "folder": "iqmalrpedia/products",
      "tags": "product",
      "timestamp": 1705315800,
      "api_key": "123456789012345",
      "signature": "abcdefgh123456789abcdef"
    }
  }
}
```

---

### 3. Upload Multiple Media

**POST** `/media/upload-batch`

Upload multiple media files in a single request.

#### Request

```http
POST /media/upload-batch
Content-Type: multipart/form-data
Authorization: Bearer {token}
```

```
files: [binary file 1], [binary file 2], [binary file 3]
folder: products
tags: product,electronics
context: productId=prod_123
```

#### Response

```json
{
  "success": true,
  "data": {
    "batchId": "batch_abcdefgh123456",
    "totalFiles": 3,
    "uploaded": [
      {
        "mediaId": "med_abc123",
        "publicId": "iqmalrpedia/products/prod_123_1",
        "url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_1.webp",
        "position": 1
      },
      {
        "mediaId": "med_def456",
        "publicId": "iqmalrpedia/products/prod_123_2",
        "url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_2.webp",
        "position": 2
      },
      {
        "mediaId": "med_ghi789",
        "publicId": "iqmalrpedia/products/prod_123_3",
        "url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_3.webp",
        "position": 3
      }
    ],
    "failed": [],
    "createdAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 4. Get Media Details

**GET** `/media/{mediaId}`

Get detailed information about a media asset.

#### Request

```http
GET /media/med_abcdefgh123456
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "mediaId": "med_abcdefgh123456",
    "publicId": "iqmalrpedia/products/prod_123_main",
    "resourceType": "image",
    "format": "webp",
    "originalFormat": "jpg",
    "originalFilename": "laptop-photo.jpg",
    "url": "https://res.cloudinary.com/dxyz123/image/upload/v1234567890/iqmalrpedia/products/prod_123_main.webp",
    "secureUrl": "https://res.cloudinary.com/dxyz123/image/upload/v1234567890/iqmalrpedia/products/prod_123_main.webp",
    "versions": {
      "thumbnail": {
        "url": "https://res.cloudinary.com/dxyz123/image/upload/w_200,h_200,c_fill/.../prod_123_main.webp",
        "width": 200,
        "height": 200
      },
      "medium": {
        "url": "https://res.cloudinary.com/dxyz123/image/upload/w_500/.../prod_123_main.webp",
        "width": 500,
        "height": 400
      },
      "large": {
        "url": "https://res.cloudinary.com/dxyz123/image/upload/w_1000/.../prod_123_main.webp",
        "width": 1000,
        "height": 800
      },
      "original": {
        "url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_main.jpg",
        "width": 2000,
        "height": 1600
      }
    },
    "dimensions": {
      "width": 1000,
      "height": 800
    },
    "fileSize": 125000,
    "folder": "iqmalrpedia/products",
    "tags": ["product", "electronics"],
    "context": {
      "productId": "prod_123",
      "type": "main"
    },
    "metadata": {
      "colorspace": "sRGB",
      "orientation": "horizontal",
      "dominantColors": ["#2C3E50", "#E74C3C", "#ECF0F1"]
    },
    "owner": {
      "type": "vendor",
      "id": "vnd_123"
    },
    "access": "public",
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 5. Transform Media (On-the-fly)

**POST** `/media/{mediaId}/transform`

Generate transformed URL for media asset.

#### Request

```http
POST /media/med_abcdefgh123456/transform
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "transformations": [
    {
      "width": 300,
      "height": 300,
      "crop": "fill",
      "gravity": "auto"
    },
    {
      "quality": "auto:good"
    },
    {
      "format": "webp"
    },
    {
      "effect": "sharpen:100"
    }
  ],
  "signed": true,
  "expiresIn": 3600
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "mediaId": "med_abcdefgh123456",
    "transformedUrl": "https://res.cloudinary.com/dxyz123/image/upload/w_300,h_300,c_fill,g_auto,q_auto:good,f_webp,e_sharpen:100/v1234567890/iqmalrpedia/products/prod_123_main.webp",
    "signedUrl": "https://res.cloudinary.com/dxyz123/image/upload/s--abc123--/w_300,h_300,c_fill,g_auto,q_auto:good,f_webp,e_sharpen:100/v1234567890/iqmalrpedia/products/prod_123_main.webp",
    "expiresAt": "2024-01-15T11:30:00Z",
    "transformations": {
      "width": 300,
      "height": 300,
      "crop": "fill",
      "format": "webp"
    }
  }
}
```

---

### 6. Update Media Metadata

**PUT** `/media/{mediaId}`

Update media metadata (tags, context, access control).

#### Request

```http
PUT /media/med_abcdefgh123456
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "tags": ["product", "electronics", "laptop", "featured"],
  "context": {
    "productId": "prod_123",
    "type": "main",
    "alt": "ASUS ROG Laptop - Main Product Image"
  },
  "access": "public"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "mediaId": "med_abcdefgh123456",
    "publicId": "iqmalrpedia/products/prod_123_main",
    "tags": ["product", "electronics", "laptop", "featured"],
    "context": {
      "productId": "prod_123",
      "type": "main",
      "alt": "ASUS ROG Laptop - Main Product Image"
    },
    "access": "public",
    "updatedAt": "2024-01-15T11:00:00Z"
  }
}
```

---

### 7. Delete Media

**DELETE** `/media/{mediaId}`

Delete a media asset from Cloudinary.

#### Request

```http
DELETE /media/med_abcdefgh123456
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "mediaId": "med_abcdefgh123456",
    "publicId": "iqmalrpedia/products/prod_123_main",
    "deleted": true,
    "deletedAt": "2024-01-15T11:00:00Z"
  }
}
```

---

### 8. Delete Multiple Media

**POST** `/media/delete-batch`

Delete multiple media assets.

#### Request

```http
POST /media/delete-batch
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "mediaIds": ["med_abc123", "med_def456", "med_ghi789"]
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "deleted": [
      {
        "mediaId": "med_abc123",
        "publicId": "iqmalrpedia/products/prod_123_1"
      },
      {
        "mediaId": "med_def456",
        "publicId": "iqmalrpedia/products/prod_123_2"
      }
    ],
    "failed": [
      {
        "mediaId": "med_ghi789",
        "reason": "NOT_FOUND"
      }
    ],
    "deletedCount": 2,
    "failedCount": 1,
    "deletedAt": "2024-01-15T11:00:00Z"
  }
}
```

---

### 9. List Media

**GET** `/media`

List media assets with filtering and pagination.

#### Request

```http
GET /media?folder=products&tags=electronics&type=image&page=1&limit=20
Authorization: Bearer {token}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| folder | string | no | Filter by folder |
| tags | string | no | Filter by tags (comma-separated) |
| type | string | no | Filter by type: image, video, raw |
| context | string | no | Filter by context key=value |
| ownerId | string | no | Filter by owner ID |
| startDate | date | no | Filter from date |
| endDate | date | no | Filter to date |
| page | integer | no | Page number |
| limit | integer | no | Items per page |
| sort | string | no | Sort field (default: -createdAt) |

#### Response

```json
{
  "success": true,
  "data": {
    "media": [
      {
        "mediaId": "med_abc123",
        "publicId": "iqmalrpedia/products/prod_123_main",
        "resourceType": "image",
        "format": "webp",
        "url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_main.webp",
        "thumbnail": "https://res.cloudinary.com/dxyz123/image/upload/w_200,h_200,c_fill/.../prod_123_main.webp",
        "fileSize": 125000,
        "dimensions": {
          "width": 1000,
          "height": 800
        },
        "tags": ["product", "electronics"],
        "createdAt": "2024-01-15T10:30:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "totalItems": 145,
      "totalPages": 8,
      "hasNextPage": true
    },
    "summary": {
      "byType": {
        "image": 120,
        "video": 15,
        "raw": 10
      },
      "totalSize": 52428800
    }
  }
}
```

---

### 10. Search Media

**POST** `/media/search`

Advanced search for media assets.

#### Request

```http
POST /media/search
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "query": "laptop",
  "folder": "products",
  "tags": ["electronics"],
  "resourceType": "image",
  "context": {
    "productId": "prod_123"
  },
  "dateRange": {
    "start": "2024-01-01",
    "end": "2024-01-31"
  },
  "page": 1,
  "limit": 20
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "results": [
      {
        "mediaId": "med_abc123",
        "publicId": "iqmalrpedia/products/prod_123_main",
        "url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_main.webp",
        "thumbnail": "https://res.cloudinary.com/dxyz123/image/upload/w_200,h_200,c_fill/.../prod_123_main.webp",
        "context": {
          "productId": "prod_123",
          "alt": "Laptop ASUS ROG"
        },
        "relevanceScore": 0.95
      }
    ],
    "totalResults": 25,
    "page": 1,
    "limit": 20,
    "aggregations": {
      "folders": [
        {"name": "products", "count": 20},
        {"name": "reviews", "count": 5}
      ],
      "tags": [
        {"name": "electronics", "count": 18},
        {"name": "laptop", "count": 15}
      ]
    }
  }
}
```

---

### 11. Get Optimized URLs

**POST** `/media/optimized-urls`

Generate multiple optimized URLs for different use cases.

#### Request

```http
POST /media/optimized-urls
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "mediaIds": ["med_abc123", "med_def456"],
  "sizes": [
    {"name": "thumbnail", "width": 150, "height": 150, "crop": "fill"},
    {"name": "small", "width": 300},
    {"name": "medium", "width": 500},
    {"name": "large", "width": 1000},
    {"name": "original", "width": null}
  ],
  "format": "webp",
  "quality": "auto"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "media": [
      {
        "mediaId": "med_abc123",
        "urls": {
          "thumbnail": "https://res.cloudinary.com/dxyz123/image/upload/w_150,h_150,c_fill,f_webp,q_auto/.../prod_123_main.webp",
          "small": "https://res.cloudinary.com/dxyz123/image/upload/w_300,f_webp,q_auto/.../prod_123_main.webp",
          "medium": "https://res.cloudinary.com/dxyz123/image/upload/w_500,f_webp,q_auto/.../prod_123_main.webp",
          "large": "https://res.cloudinary.com/dxyz123/image/upload/w_1000,f_webp,q_auto/.../prod_123_main.webp",
          "original": "https://res.cloudinary.com/dxyz123/image/upload/f_webp,q_auto/.../prod_123_main.webp"
        }
      }
    ]
  }
}
```

---

### 12. Video Upload

**POST** `/media/video/upload`

Upload and process video files.

#### Request

```http
POST /media/video/upload
Content-Type: multipart/form-data
Authorization: Bearer {token}
```

```
file: [video file]
folder: products/videos
publicId: prod_123_video
transformation: {width: 1280, height: 720, crop: "limit"}
generateThumbnail: true
```

#### Response

```json
{
  "success": true,
  "data": {
    "mediaId": "med_video_abc123",
    "publicId": "iqmalrpedia/products/videos/prod_123_video",
    "resourceType": "video",
    "format": "mp4",
    "url": "https://res.cloudinary.com/dxyz123/video/upload/.../prod_123_video.mp4",
    "thumbnail": {
      "url": "https://res.cloudinary.com/dxyz123/video/upload/.../prod_123_video.jpg",
      "width": 1280,
      "height": 720
    },
    "dimensions": {
      "width": 1280,
      "height": 720
    },
    "duration": 45.5,
    "fileSize": 12582912,
    "bitrate": 2211840,
    "codec": "h264",
    "streaming": {
      "hls": "https://res.cloudinary.com/dxyz123/video/upload/.../prod_123_video.m3u8",
      "dash": "https://res.cloudinary.com/dxyz123/video/upload/.../prod_123_video.mpd"
    },
    "createdAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 13. Create Video Thumbnail

**POST** `/media/video/{mediaId}/thumbnail`

Generate thumbnail from video at specific timestamp.

#### Request

```http
POST /media/video/med_video_abc123/thumbnail
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "timestamp": 5.5,
  "width": 640,
  "height": 360,
  "format": "jpg",
  "save": true
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "thumbnailId": "med_thumb_xyz789",
    "url": "https://res.cloudinary.com/dxyz13/video/upload/so_5.5,w_640,h_360/.../prod_123_video.jpg",
    "timestamp": 5.5,
    "dimensions": {
      "width": 640,
      "height": 360
    },
    "createdAt": "2024-01-15T10:35:00Z"
  }
}
```

---

### 14. Get Media Statistics

**GET** `/media/statistics`

Get storage and usage statistics.

#### Request

```http
GET /media/statistics?startDate=2024-01-01&endDate=2024-01-31
Authorization: Bearer {admin_token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "period": {
      "start": "2024-01-01",
      "end": "2024-01-31"
    },
    "storage": {
      "totalBytes": 1073741824,
      "totalGB": 1.0,
      "limit": 10737418240,
      "usedPercentage": 10.0,
      "byType": {
        "image": {
          "bytes": 536870912,
          "count": 1500
        },
        "video": {
          "bytes": 483183820,
          "count": 50
        },
        "raw": {
          "bytes": 53687091,
          "count": 100
        }
      }
    },
    "bandwidth": {
      "totalBytes": 10737418240,
      "totalGB": 10.0,
      "limit": 107374182400,
      "usedPercentage": 10.0
    },
    "transformations": {
      "total": 125000,
      "limit": 500000,
      "usedPercentage": 25.0,
      "byType": {
        "resize": 80000,
        "format": 30000,
        "effect": 15000
      }
    },
    "uploads": {
      "total": 250,
      "byType": {
        "image": 200,
        "video": 30,
        "raw": 20
      }
    },
    "deletions": {
      "total": 45,
      "freedBytes": 52428800
    }
  }
}
```

---

### 15. Media Webhook (Cloudinary)

**POST** `/media/webhook/cloudinary`

Receive notifications from Cloudinary.

#### Request

```http
POST /media/webhook/cloudinary
Content-Type: application/json
X-Cloudinary-Notification-Signature: {signature}
```

```json
{
  "notification_type": "upload",
  "timestamp": 1705315800,
  "public_id": "iqmalrpedia/products/prod_123_main",
  "resource_type": "image",
  "type": "upload",
  "url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_main.webp",
  "secure_url": "https://res.cloudinary.com/dxyz123/image/upload/.../prod_123_main.webp",
  "width": 1000,
  "height": 800,
  "bytes": 125000,
  "format": "webp"
}
```

#### Response

```json
{
  "success": true,
  "message": "Webhook processed"
}
```

---

## Transformation Reference

### Resize Options

| Transformation | Description | Example |
|----------------|-------------|---------|
| `scale` | Scale to exact dimensions | `w_300,h_200,c_scale` |
| `fill` | Fill dimensions, crop excess | `w_300,h_200,c_fill` |
| `fit` | Fit within dimensions | `w_300,h_200,c_fit` |
| `limit` | Only scale down | `w_300,h_200,c_limit` |
| `pad` | Pad to exact dimensions | `w_300,h_200,c_pad` |
| `thumb` | Thumbnail generation | `w_150,h_150,c_thumb` |

### Quality Options

| Value | Description |
|-------|-------------|
| `auto` | Automatic quality selection |
| `auto:best` | Highest quality |
| `auto:good` | Good quality |
| `auto:eco` | Economy quality |
| `auto:low` | Low quality |
| `1-100` | Specific quality level |

### Format Options

| Format | Description |
|--------|-------------|
| `auto` | Automatic format (WebP if supported) |
| `webp` | WebP format |
| `jpg` | JPEG format |
| `png` | PNG format |
| `avif` | AVIF format |
| `gif` | GIF format |

### Effects

| Effect | Description | Example |
|--------|-------------|---------|
| `sharpen` | Sharpen image | `e_sharpen:100` |
| `blur` | Blur image | `e_blur:100` |
| `grayscale` | Convert to grayscale | `e_grayscale` |
| `sepia` | Apply sepia tone | `e_sepia:50` |
| `brightness` | Adjust brightness | `e_brightness:30` |
| `contrast` | Adjust contrast | `e_contrast:30` |
| `saturation` | Adjust saturation | `e_saturation:-50` |
| `vibrance` | Adjust vibrance | `e_vibrance:70` |
| `art` | Artistic filter | `e_art:athena` |
| `shadow` | Add shadow | `e_shadow:50` |

---

## Error Codes

| Code | Description |
|------|-------------|
| MEDIA_001 | File not provided |
| MEDIA_002 | Invalid file type |
| MEDIA_003 | File too large |
| MEDIA_004 | Upload failed |
| MEDIA_005 | Media not found |
| MEDIA_006 | Unauthorized access |
| MEDIA_007 | Invalid transformation |
| MEDIA_008 | Signature verification failed |
| MEDIA_009 | Rate limit exceeded |
| MEDIA_010 | Storage limit exceeded |
| MEDIA_011 | Bandwidth limit exceeded |
| MEDIA_012 | Transformation limit exceeded |
| MEDIA_013 | Invalid public ID |
| MEDIA_014 | Folder not found |
| MEDIA_015 | Video processing failed |

---

## gRPC Service Methods

### MediaService

```protobuf
service MediaService {
  // Upload media
  rpc UploadMedia(UploadMediaRequest) returns (UploadMediaResponse);
  
  // Get media by ID
  rpc GetMedia(GetMediaRequest) returns (GetMediaResponse);
  
  // Get media by context (e.g., productId)
  rpc GetMediaByContext(GetMediaByContextRequest) returns (GetMediaByContextResponse);
  
  // Delete media
  rpc DeleteMedia(DeleteMediaRequest) returns (DeleteMediaResponse);
  
  // Generate upload signature
  rpc GenerateUploadSignature(GenerateUploadSignatureRequest) returns (GenerateUploadSignatureResponse);
  
  // Transform media
  rpc TransformMedia(TransformMediaRequest) returns (TransformMediaResponse);
  
  // Validate media URL
  rpc ValidateMediaUrl(ValidateMediaUrlRequest) returns (ValidateMediaUrlResponse);
  
  // Get optimized URLs
  rpc GetOptimizedUrls(GetOptimizedUrlsRequest) returns (GetOptimizedUrlsResponse);
}
```

---

## Events Published

| Event | Description | Payload |
|-------|-------------|---------|
| media.uploaded | Media uploaded | `{mediaId, publicId, url, type}` |
| media.updated | Media metadata updated | `{mediaId, changes}` |
| media.deleted | Media deleted | `{mediaId, publicId}` |
| media.transformed | Media transformed | `{mediaId, transformation, url}` |
| media.failed | Upload/transform failed | `{reason, error}` |
| video.processed | Video processing complete | `{mediaId, duration, streamingUrls}` |

---

## File Size Limits

| Resource Type | Max Size |
|---------------|----------|
| Image | 10 MB |
| Video | 100 MB |
| Raw | 20 MB |

## Supported Formats

### Images

| Format | Extensions |
|--------|------------|
| JPEG | .jpg, .jpeg |
| PNG | .png |
| WebP | .webp |
| GIF | .gif |
| BMP | .bmp |
| TIFF | .tiff, .tif |
| SVG | .svg |
| AVIF | .avif |
| HEIC | .heic, .heif |

### Videos

| Format | Extensions |
|--------|------------|
| MP4 | .mp4 |
| WebM | .webm |
| MOV | .mov |
| AVI | .avi |
| MKV | .mkv |
| FLV | .flv |
| MPEG | .mpg, .mpeg |

---

## Caching Strategy

| Data | Cache Key | TTL | Invalidation |
|------|-----------|-----|--------------|
| Media Metadata | `media:{mediaId}` | 24 hours | On update/delete |
| Upload Signature | `upload:sig:{hash}` | 15 min | Time-based |
| Optimized URLs | `media:urls:{mediaId}:{hash}` | 1 hour | On update |
| Transformation | `media:transform:{hash}` | 7 days | Never |

---

## Security Considerations

### Access Control
- Signed URLs for private content
- Expiring URLs for sensitive content
- Context-based access validation

### Upload Restrictions
- File type validation (MIME type check)
- File size limits per user type
- Rate limiting per IP/user
- Virus scanning for raw files

### Content Moderation
- Automatic moderation via Cloudinary
- Manual review queue for flagged content
- NSFW detection integration

---

## Cloudinary SDK Integration

### Go Example

```go
package handler

import (
	"context"
	"os"
	
	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// Upload file ke Cloudinary
func UploadToCloudinary(ctx context.Context, filePath string) (string, error) {
	cld, _ := cloudinary.NewFromURL(os.Getenv("CLOUDINARY_URL"))
	
	uploadResult, err := cld.Upload.Upload(ctx, filePath, uploader.UploadParams{
		Folder: "iqmalrpedia/products",
		Transformation: []interface{}{
			map[string]interface{}{
				"width":  1000,
				"height": 1000,
				"crop":   "limit",
			},
			map[string]interface{}{
				"quality": "auto:good",
			},
			map[string]interface{}{
				"format": "webp",
			},
		},
	})
	
	if err != nil {
		return "", err
	}
	
	return uploadResult.SecureURL, nil
}

// Generate transformation URL
func GenerateTransformURL(cld *cloudinary.Cloudinary, publicID string) string {
	url, _ := url.UserCacheable(
		cld.Video.URL(context.Background(), publicID),
		cld.Video.Transformation().
			Width(300).
			Height(300).
			Crop("fill").
			Quality("auto").
			Build(),
	)
	return url
}
```

---

## Cost Optimization

### Strategies

1. **Lazy Transformation**: Generate transformations on-demand, not on upload
2. **Format Selection**: Use WebP/AVIF for better compression
3. **Quality Automation**: Use `auto:good` quality setting
4. **CDN Caching**: Leverage Cloudinary's CDN for cached delivery
5. **Cleanup Jobs**: Regular cleanup of unused media

### Monitoring

```http
GET /media/cost-analysis?period=month
Authorization: Bearer {admin_token}
```

```json
{
  "success": true,
  "data": {
    "estimatedCost": {
      "storage": 12.50,
      "bandwidth": 45.00,
      "transformations": 8.00,
      "total": 65.50
    },
    "optimization": {
      "potentialSavings": 15.00,
      "recommendations": [
        "Enable WebP format for 20% bandwidth reduction",
        "Reduce video quality for preview thumbnails"
      ]
    }
  }
}
```
