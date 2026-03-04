# IqmalrPedia - Product Service API Contract

## Service Information


| Property     | Value                                           |
| ------------ | ----------------------------------------------- |
| Service Name | Product Service                                 |
| Port         | 8085                                            |
| Base URL     | `/api/v1/products`, `/api/v1/categories`        |
| Description  | Products, variants, images, categories, reviews |


---

## Categories Endpoints

### 1. List Categories

Daftar kategori produk.

**Endpoint:** `GET /categories`

**Authentication:** Optional

**Query Parameters:**


| Param     | Type   | Description                   |
| --------- | ------ | ----------------------------- |
| parent_id | string | Filter by parent category ID  |
| level     | int    | Filter by level (1, 2, 3)     |
| is_active | bool   | Filter active categories      |
| sort      | string | Sort field (sort_order, name) |
| order     | string | Sort order (asc, desc)        |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Categories retrieved successfully",
  "data": {
    "categories": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "parent_id": null,
        "name": "Elektronik",
        "slug": "elektronik",
        "description": "Produk elektronik dan gadget",
        "icon": "electronics",
        "image_url": "https://cdn.iqmalrpedia.com/categories/elektronik.jpg",
        "level": 1,
        "sort_order": 1,
        "is_active": true,
        "product_count": 500,
        "children_count": 5,
        "created_at": "2025-01-01T00:00:00Z"
      }
    ]
  }
}
```

---

### 2. Get Category Tree

Tree struktur kategori.

**Endpoint:** `GET /categories/tree`

**Authentication:** Optional

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Category tree retrieved successfully",
  "data": {
    "categories": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "Elektronik",
        "slug": "elektronik",
        "level": 1,
        "children": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440001",
            "name": "Laptop",
            "slug": "laptop",
            "level": 2,
            "children": [
              {
                "id": "550e8400-e29b-41d4-a716-446655440002",
                "name": "Laptop Gaming",
                "slug": "laptop-gaming",
                "level": 3,
                "children": []
              }
            ]
          }
        ]
      }
    ]
  }
}
```

---

### 3. Get Category by ID/Slug

Detail kategori.

**Endpoint:** `GET /categories/:id` atau `GET /categories/slug/:slug`

**Authentication:** Optional

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Category retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "parent_id": null,
    "name": "Elektronik",
    "slug": "elektronik",
    "description": "Produk elektronik dan gadget",
    "icon": "electronics",
    "image_url": "https://cdn.iqmalrpedia.com/categories/elektronik.jpg",
    "level": 1,
    "sort_order": 1,
    "is_active": true,
    "product_count": 500,
    "path": "/elektronik",
    "parent": null,
    "children": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440001",
        "name": "Laptop",
        "slug": "laptop"
      }
    ]
  }
}
```

---

### 4. Create Category (Admin)

Buat kategori baru.

**Endpoint:** `POST /categories`

**Authentication:** Required (Admin)

**Request Body:**

```json
{
  "parent_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Laptop Gaming",
  "description": "Laptop untuk gaming",
  "icon": "gaming-laptop",
  "image_url": "https://cdn.iqmalrpedia.com/categories/laptop-gaming.jpg",
  "sort_order": 1,
  "is_active": true
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Category created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440002",
    "name": "Laptop Gaming",
    "slug": "laptop-gaming",
    "level": 3,
    "path": "/elektronik/laptop/laptop-gaming"
  }
}
```

---

### 5. Update Category (Admin)

Update kategori.

**Endpoint:** `PUT /categories/:id`

**Authentication:** Required (Admin)

**Request Body:**

```json
{
  "name": "Laptop Gaming Updated",
  "description": "Updated description"
}
```

---

### 6. Delete Category (Admin)

Hapus kategori.

**Endpoint:** `DELETE /categories/:id`

**Authentication:** Required (Admin)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Category deleted successfully"
}
```

---

## Products Endpoints

### 7. List Products

Daftar produk dengan filter dan pagination.

**Endpoint:** `GET /products`

**Authentication:** Optional

**Query Parameters:**


| Param        | Type   | Description                                            |
| ------------ | ------ | ------------------------------------------------------ |
| page         | int    | Page number (default: 1)                               |
| limit        | int    | Items per page (default: 20, max: 100)                 |
| search       | string | Search by name/description                             |
| vendor_id    | string | Filter by vendor                                       |
| category_id  | string | Filter by category                                     |
| min_price    | number | Minimum price                                          |
| max_price    | number | Maximum price                                          |
| status       | string | Filter by status (active, draft)                       |
| is_featured  | bool   | Filter featured products                               |
| is_published | bool   | Filter published products                              |
| sort         | string | Sort field (created_at, price, rating_avg, sold_count) |
| order        | string | Sort order (asc, desc)                                 |
| cursor       | string | Cursor for cursor-based pagination                     |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Products retrieved successfully",
  "data": {
    "products": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440010",
        "vendor_id": "550e8400-e29b-41d4-a716-446655440000",
        "vendor": {
          "id": "550e8400-e29b-41d4-a716-446655440000",
          "name": "Toko Elektronik Jaya",
          "slug": "toko-elektronik-jaya",
          "rating_avg": 4.5
        },
        "name": "Laptop ASUS ROG Strix G15",
        "slug": "laptop-asus-rog-strix-g15",
        "sku": "ROG-G15-2024",
        "short_description": "Laptop gaming powerful dengan RTX 4060",
        "price": 15000000,
        "compare_price": 17000000,
        "discount_percentage": 12,
        "stock": 25,
        "stock_status": "in_stock",
        "status": "active",
        "is_published": true,
        "is_featured": true,
        "rating_avg": 4.8,
        "review_count": 45,
        "sold_count": 120,
        "primary_image": {
          "id": "img-001",
          "url": "https://cdn.iqmalrpedia.com/products/laptop-1.jpg",
          "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg",
          "alt_text": "Laptop ASUS ROG Strix G15"
        },
        "categories": [
          {
            "id": "cat-001",
            "name": "Laptop Gaming",
            "slug": "laptop-gaming"
          }
        ],
        "created_at": "2025-01-01T00:00:00Z"
      }
    ],
    "pagination": {
      "total": 500,
      "page": 1,
      "limit": 20,
      "total_pages": 25,
      "next_cursor": "eyJpZCI6IjU1MGU4NDAwLWUyOWItNDFkNC1hNzE2LTQ0NjY1NTQ0MDAxMCIsImNyZWF0ZWRfYXQiOiIyMDI1LTAxLTAxVDAwOjAwOjAwWiJ9"
    }
  }
}
```

---

### 8. Get Product by ID

Detail produk lengkap.

**Endpoint:** `GET /products/:id`

**Authentication:** Optional

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Product retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440010",
    "vendor_id": "550e8400-e29b-41d4-a716-446655440000",
    "vendor": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Toko Elektronik Jaya",
      "slug": "toko-elektronik-jaya",
      "logo_url": "https://cdn.iqmalrpedia.com/vendors/logo.jpg",
      "rating_avg": 4.5,
      "is_verified": true
    },
    "name": "Laptop ASUS ROG Strix G15",
    "slug": "laptop-asus-rog-strix-g15",
    "sku": "ROG-G15-2024",
    "description": "<p>Laptop gaming ASUS ROG Strix G15 dengan spesifikasi:</p><ul><li>Processor: AMD Ryzen 7 7735HS</li><li>RAM: 16GB DDR5</li><li>Storage: 512GB NVMe SSD</li><li>GPU: NVIDIA RTX 4060 8GB</li><li>Display: 15.6\" FHD 144Hz</li></ul>",
    "short_description": "Laptop gaming powerful dengan RTX 4060",
    "price": 15000000,
    "compare_price": 17000000,
    "discount_percentage": 12,
    "cost_per_item": 12000000,
    "stock": 25,
    "stock_status": "in_stock",
    "low_stock_threshold": 5,
    "track_inventory": true,
    "allow_backorder": false,
    "weight": 2.3,
    "weight_unit": "kg",
    "length": 35.4,
    "width": 25.9,
    "height": 2.7,
    "dimension_unit": "cm",
    "status": "active",
    "is_published": true,
    "is_featured": true,
    "published_at": "2025-01-01T00:00:00Z",
    "meta_title": "Laptop ASUS ROG Strix G15 Gaming | IqmalrPedia",
    "meta_description": "Beli Laptop ASUS ROG Strix G15 dengan RTX 4060. Harga terbaik, garasi resmi.",
    "tags": ["laptop", "gaming", "asus", "rog"],
    "rating_avg": 4.8,
    "review_count": 45,
    "view_count": 1250,
    "sold_count": 120,
    "categories": [
      {
        "id": "cat-001",
        "name": "Laptop Gaming",
        "slug": "laptop-gaming",
        "path": "/elektronik/laptop/laptop-gaming"
      }
    ],
    "images": [
      {
        "id": "img-001",
        "url": "https://cdn.iqmalrpedia.com/products/laptop-1.jpg",
        "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg",
        "medium": "https://cdn.iqmalrpedia.com/products/medium/laptop-1.jpg",
        "alt_text": "Laptop ASUS ROG Strix G15 - Front view",
        "sort_order": 1,
        "is_primary": true
      }
    ],
    "variants": [
      {
        "id": "var-001",
        "name": "RAM 32GB + SSD 1TB",
        "sku": "ROG-G15-2024-32GB",
        "price": 17500000,
        "stock": 10,
        "is_available": true,
        "options": {
          "ram": "32GB",
          "storage": "1TB SSD"
        },
        "image_url": "https://cdn.iqmalrpedia.com/products/laptop-1-32gb.jpg"
      }
    ],
    "attributes": [
      {
        "key": "Processor",
        "value": "AMD Ryzen 7 7735HS"
      },
      {
        "key": "RAM",
        "value": "16GB DDR5"
      },
      {
        "key": "Storage",
        "value": "512GB NVMe SSD"
      },
      {
        "key": "GPU",
        "value": "NVIDIA RTX 4060 8GB"
      }
    ],
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 9. Get Product by Slug

Detail produk berdasarkan slug.

**Endpoint:** `GET /products/slug/:slug`

**Response:** Same as Get Product by ID

---

### 10. Get Products by Vendor

Produk berdasarkan vendor.

**Endpoint:** `GET /products/vendor/:vendorId`

**Query Parameters:** Same as List Products

---

### 11. Create Product

Buat produk baru.

**Endpoint:** `POST /products`

**Authentication:** Required (Vendor)

**Request Body:**

```json
{
  "name": "Laptop ASUS ROG Strix G15",
  "description": "<p>Laptop gaming ASUS ROG Strix G15...</p>",
  "short_description": "Laptop gaming powerful dengan RTX 4060",
  "category_ids": ["cat-001", "cat-002"],
  "price": 15000000,
  "compare_price": 17000000,
  "cost_per_item": 12000000,
  "stock": 25,
  "low_stock_threshold": 5,
  "sku": "ROG-G15-2024",
  "weight": 2.3,
  "weight_unit": "kg",
  "length": 35.4,
  "width": 25.9,
  "height": 2.7,
  "meta_title": "Laptop ASUS ROG Strix G15 Gaming",
  "meta_description": "Beli Laptop ASUS ROG Strix G15...",
  "tags": ["laptop", "gaming", "asus"],
  "status": "draft",
  "is_featured": false,
  "attributes": [
    {"key": "Processor", "value": "AMD Ryzen 7 7735HS"},
    {"key": "RAM", "value": "16GB DDR5"}
  ]
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Product created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440010",
    "name": "Laptop ASUS ROG Strix G15",
    "slug": "laptop-asus-rog-strix-g15",
    "status": "draft",
    "created_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 12. Update Product

Update produk.

**Endpoint:** `PUT /products/:id`

**Authentication:** Required (Vendor owner)

**Request Body:** Same fields as Create (partial update allowed)

---

### 13. Delete Product

Hapus produk (soft delete).

**Endpoint:** `DELETE /products/:id`

**Authentication:** Required (Vendor owner or Admin)

---

### 14. Update Product Status (Admin)

Update status produk.

**Endpoint:** `PUT /products/:id/status`

**Authentication:** Required (Admin)

**Request Body:**

```json
{
  "status": "active"
}
```

---

### 15. Publish Product

Publish produk.

**Endpoint:** `PUT /products/:id/publish`

**Authentication:** Required (Vendor owner)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Product published successfully",
  "data": {
    "id": "product-id",
    "is_published": true,
    "published_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 16. Unpublish Product

Unpublish produk.

**Endpoint:** `PUT /products/:id/unpublish`

**Authentication:** Required (Vendor owner)

---

## Product Variants

### 17. List Variants

Daftar varian produk.

**Endpoint:** `GET /products/:id/variants`

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Variants retrieved successfully",
  "data": {
    "variants": [
      {
        "id": "var-001",
        "product_id": "product-id",
        "name": "RAM 32GB + SSD 1TB",
        "sku": "ROG-G15-2024-32GB",
        "price": 17500000,
        "price_adjustment": 2500000,
        "stock": 10,
        "is_available": true,
        "options": {
          "ram": "32GB",
          "storage": "1TB SSD"
        },
        "image_url": "https://cdn.iqmalrpedia.com/products/variant-1.jpg",
        "created_at": "2025-01-01T00:00:00Z"
      }
    ]
  }
}
```

---

### 18. Add Variant

Tambah varian.

**Endpoint:** `POST /products/:id/variants`

**Request Body:**

```json
{
  "name": "RAM 32GB + SSD 1TB",
  "sku": "ROG-G15-2024-32GB",
  "price": 17500000,
  "stock": 10,
  "options": {
    "ram": "32GB",
    "storage": "1TB SSD"
  },
  "image_url": "https://cdn.iqmalrpedia.com/products/variant-1.jpg"
}
```

---

### 19. Update Variant

Update varian.

**Endpoint:** `PUT /products/:productId/variants/:variantId`

---

### 20. Delete Variant

Hapus varian.

**Endpoint:** `DELETE /products/:productId/variants/:variantId`

---

## Product Images

### 21. List Images

Daftar gambar produk.

**Endpoint:** `GET /products/:id/images`

---

### 22. Upload Image

Upload gambar produk.

**Endpoint:** `POST /products/:id/images`

**Request:** multipart/form-data


| Field      | Type   | Required | Validation                      |
| ---------- | ------ | -------- | ------------------------------- |
| file       | file   | Yes      | Image (jpg, png, webp), max 5MB |
| alt_text   | string | No       | Max 255 chars                   |
| sort_order | int    | No       | Sort order                      |
| is_primary | bool   | No       | Set as primary image            |


**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Image uploaded successfully",
  "data": {
    "id": "img-001",
    "url": "https://cdn.iqmalrpedia.com/products/laptop-1.jpg",
    "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg",
    "medium": "https://cdn.iqmalrpedia.com/products/medium/laptop-1.jpg",
    "alt_text": "Product image",
    "is_primary": false
  }
}
```

---

### 23. Update Image

Update info gambar.

**Endpoint:** `PUT /products/:productId/images/:imageId`

---

### 24. Delete Image

Hapus gambar.

**Endpoint:** `DELETE /products/:productId/images/:imageId`

---

### 25. Set Primary Image

Set gambar utama.

**Endpoint:** `PUT /products/:productId/images/:imageId/primary`

---

## Product Reviews

### 26. List Reviews

Daftar review produk.

**Endpoint:** `GET /products/:id/reviews`

**Query Parameters:**


| Param  | Type   | Description                                    |
| ------ | ------ | ---------------------------------------------- |
| page   | int    | Page number                                    |
| limit  | int    | Items per page                                 |
| rating | int    | Filter by rating (1-5)                         |
| sort   | string | Sort field (created_at, rating, helpful_count) |
| order  | string | Sort order                                     |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Reviews retrieved successfully",
  "data": {
    "reviews": [
      {
        "id": "review-001",
        "product_id": "product-id",
        "user_id": "user-id",
        "user": {
          "id": "user-id",
          "name": "John D.",
          "avatar_url": "https://cdn.iqmalrpedia.com/avatars/user.jpg"
        },
        "rating": 5,
        "title": "Laptop bagus untuk gaming!",
        "comment": "Laptop sangat powerful untuk gaming. RTX 4060 bisa handle semua game AAA di setting high...",
        "pros": ["Performa bagus", "Layar 144Hz smooth", "Keyboard RGB"],
        "cons": ["Baterai kurang tahan lama", "Fan agak berisik"],
        "is_verified_purchase": true,
        "is_approved": true,
        "helpful_count": 25,
        "images": [
          {
            "id": "rev-img-001",
            "url": "https://cdn.iqmalrpedia.com/reviews/img1.jpg",
            "thumbnail": "https://cdn.iqmalrpedia.com/reviews/thumb/img1.jpg"
          }
        ],
        "vendor_response": {
          "comment": "Terima kasih atas reviewnya! Kami senang Anda puas dengan produk kami.",
          "responded_at": "2025-01-10T10:00:00Z"
        },
        "created_at": "2025-01-08T14:00:00Z"
      }
    ],
    "summary": {
      "total": 45,
      "rating_avg": 4.8,
      "rating_distribution": {
        "5": 30,
        "4": 10,
        "3": 3,
        "2": 1,
        "1": 1
      }
    },
    "pagination": {
      "total": 45,
      "page": 1,
      "limit": 10,
      "total_pages": 5
    }
  }
}
```

---

### 27. Create Review

Buat review produk.

**Endpoint:** `POST /products/:id/reviews`

**Authentication:** Required

**Request Body:**

```json
{
  "rating": 5,
  "title": "Laptop bagus untuk gaming!",
  "comment": "Laptop sangat powerful untuk gaming...",
  "pros": ["Performa bagus", "Layar 144Hz smooth"],
  "cons": ["Baterai kurang tahan lama"],
  "order_item_id": "order-item-id"
}
```

---

### 28. Mark Review Helpful

Tandai review helpful.

**Endpoint:** `POST /products/:productId/reviews/:reviewId/helpful`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Review marked as helpful",
  "data": {
    "helpful_count": 26
  }
}
```

---

## Error Codes


| Code                    | HTTP Status | Description                          |
| ----------------------- | ----------- | ------------------------------------ |
| `PRODUCT_NOT_FOUND`     | 404         | Product not found                    |
| `CATEGORY_NOT_FOUND`    | 404         | Category not found                   |
| `SLUG_CONFLICT`         | 409         | Product slug already exists          |
| `SKU_CONFLICT`          | 409         | SKU already exists                   |
| `NOT_PRODUCT_OWNER`     | 403         | Not the product owner                |
| `VARIANT_NOT_FOUND`     | 404         | Variant not found                    |
| `REVIEW_NOT_FOUND`      | 404         | Review not found                     |
| `ALREADY_REVIEWED`      | 409         | User already reviewed this product   |
| `IMAGE_LIMIT_EXCEEDED`  | 400         | Maximum images limit exceeded        |
| `CATEGORY_HAS_PRODUCTS` | 400         | Cannot delete category with products |


---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Previous:** [03-vendor-service-api.md](./03-vendor-service-api.md)
**Next:** [05-search-service-api.md](./05-search-service-api.md)