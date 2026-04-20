# IqmalrPedia - Search Service API Contract

## Service Information


| Property     | Value                                        |
| ------------ | -------------------------------------------- |
| Service Name | Search Service                               |
| Port         | 8085                                         |
| Base URL     | `/api/v1/search`                             |
| Description  | Full-text search, autocomplete, aggregations |


---

## Endpoints

### 1. Search Products

Pencarian produk dengan filter dan aggregations.

**Endpoint:** `GET /search`

**Authentication:** Optional

**Query Parameters:**


| Param            | Type   | Description                                                    |
| ---------------- | ------ | -------------------------------------------------------------- |
| q                | string | Search query                                                   |
| category_id      | string | Filter by category ID                                          |
| vendor_id        | string | Filter by vendor ID                                            |
| min_price        | number | Minimum price                                                  |
| max_price        | number | Maximum price                                                  |
| rating_min       | number | Minimum rating (1-5)                                           |
| is_free_shipping | bool   | Free shipping filter                                           |
| is_discounted    | bool   | Has discount filter                                            |
| condition        | string | new, used, refurbished                                         |
| location         | string | City or province                                               |
| sort             | string | relevance, newest, price_asc, price_desc, best_selling, rating |
| cursor           | string | Cursor for pagination                                          |
| limit            | int    | Items per page (default: 20, max: 100)                         |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Search completed successfully",
  "data": {
    "query": "laptop gaming",
    "hits": [
      {
        "id": "product-id-001",
        "name": "Laptop ASUS ROG Strix G15 Gaming",
        "slug": "laptop-asus-rog-strix-g15",
        "price": 15000000,
        "compare_price": 17000000,
        "discount_percentage": 12,
        "stock": 25,
        "is_available": true,
        "primary_image": {
          "url": "https://cdn.iqmalrpedia.com/products/laptop-1.jpg",
          "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg"
        },
        "vendor": {
          "id": "vendor-id",
          "name": "Toko Elektronik Jaya",
          "slug": "toko-elektronik-jaya",
          "city": "Jakarta Utara",
          "is_verified": true
        },
        "category": {
          "id": "cat-id",
          "name": "Laptop Gaming",
          "slug": "laptop-gaming"
        },
        "rating_avg": 4.8,
        "review_count": 45,
        "sold_count": 120,
        "_score": 15.5
      }
    ],
    "aggregations": {
      "categories": [
        {
          "id": "cat-001",
          "name": "Laptop Gaming",
          "slug": "laptop-gaming",
          "count": 150,
          "is_selected": false
        },
        {
          "id": "cat-002",
          "name": "Laptop Bisnis",
          "slug": "laptop-bisnis",
          "count": 75,
          "is_selected": false
        }
      ],
      "brands": [
        {"name": "ASUS", "count": 85},
        {"name": "MSI", "count": 60},
        {"name": "Lenovo", "count": 45}
      ],
      "price_ranges": [
        {"key": "under_10m", "label": "Di bawah Rp10.000.000", "from": 0, "to": 10000000, "count": 45},
        {"key": "10m_20m", "label": "Rp10.000.000 - Rp20.000.000", "from": 10000000, "to": 20000000, "count": 120},
        {"key": "above_20m", "label": "Di atas Rp20.000.000", "from": 20000000, "to": null, "count": 35}
      ],
      "locations": [
        {"name": "Jakarta", "count": 150},
        {"name": "Surabaya", "count": 45},
        {"name": "Bandung", "count": 30}
      ],
      "rating_distribution": [
        {"rating": 4, "label": "4★ & above", "count": 85},
        {"rating": 3, "label": "3★ & above", "count": 120}
      ],
      "price_stats": {
        "min": 5000000,
        "max": 50000000,
        "avg": 18500000
      }
    },
    "pagination": {
      "total": 200,
      "cursor": "eyJpZCI6InByb2R1Y3QtaWQtMTAwIiwic29ydF92YWx1ZSI6MTUuNX0=",
      "has_more": true,
      "limit": 20
    },
    "took_ms": 45
  }
}
```

---

### 2. Search Suggestions (Autocomplete)

Autocomplete suggestions untuk search.

**Endpoint:** `GET /search/suggest`

**Authentication:** Optional

**Query Parameters:**


| Param | Type   | Description                   |
| ----- | ------ | ----------------------------- |
| q     | string | Search query (min 2 chars)    |
| limit | int    | Max suggestions (default: 10) |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Suggestions retrieved successfully",
  "data": {
    "query": "lap",
    "suggestions": [
      {
        "text": "laptop gaming",
        "type": "query",
        "highlight": "<b>lap</b>top gaming",
        "count": 150
      },
      {
        "text": "laptop asus",
        "type": "query",
        "highlight": "<b>lap</b>top asus",
        "count": 85
      },
      {
        "text": "laptop bagus untuk kerja",
        "type": "query",
        "highlight": "<b>lap</b>top bagus untuk kerja",
        "count": 45
      }
    ],
    "products": [
      {
        "id": "product-id",
        "name": "Laptop ASUS ROG Strix G15",
        "slug": "laptop-asus-rog-strix-g15",
        "price": 15000000,
        "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg",
        "highlight": "<b>Lap</b>top ASUS ROG Strix G15"
      }
    ],
    "categories": [
      {
        "id": "cat-id",
        "name": "Laptop Gaming",
        "slug": "laptop-gaming",
        "highlight": "<b>Lap</b>top Gaming"
      }
    ]
  }
}
```

---

### 3. Search Vendors

Pencarian vendor/toko.

**Endpoint:** `GET /search/vendors`

**Authentication:** Optional

**Query Parameters:**


| Param       | Type   | Description                            |
| ----------- | ------ | -------------------------------------- |
| q           | string | Search query                           |
| category    | string | Filter by category                     |
| location    | string | Filter by location                     |
| rating_min  | number | Minimum rating                         |
| is_verified | bool   | Verified vendors only                  |
| sort        | string | relevance, rating, total_sales, newest |
| page        | int    | Page number                            |
| limit       | int    | Items per page                         |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Vendor search completed successfully",
  "data": {
    "query": "elektronik",
    "hits": [
      {
        "id": "vendor-id-001",
        "name": "Toko Elektronik Jaya",
        "slug": "toko-elektronik-jaya",
        "logo_url": "https://cdn.iqmalrpedia.com/vendors/logo.jpg",
        "description": "Menyediakan berbagai produk elektronik berkualitas",
        "city": "Jakarta Utara",
        "state": "DKI Jakarta",
        "rating_avg": 4.5,
        "total_reviews": 89,
        "total_products": 150,
        "total_sales": 5000,
        "is_verified": true,
        "categories": ["Elektronik", "Laptop", "Gadget"],
        "_score": 12.3
      }
    ],
    "pagination": {
      "total": 50,
      "page": 1,
      "limit": 20,
      "total_pages": 3
    }
  }
}
```

---

### 4. Search Categories

Pencarian kategori.

**Endpoint:** `GET /search/categories`

**Authentication:** Optional

**Query Parameters:**


| Param | Type   | Description  |
| ----- | ------ | ------------ |
| q     | string | Search query |
| limit | int    | Max results  |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Category search completed successfully",
  "data": {
    "categories": [
      {
        "id": "cat-001",
        "name": "Elektronik",
        "slug": "elektronik",
        "level": 1,
        "product_count": 500,
        "path": "/elektronik"
      },
      {
        "id": "cat-002",
        "name": "Elektronik > Laptop",
        "slug": "laptop",
        "level": 2,
        "product_count": 200,
        "path": "/elektronik/laptop"
      }
    ]
  }
}
```

---

### 5. Popular Searches

Daftar pencarian populer.

**Endpoint:** `GET /search/popular`

**Authentication:** Optional

**Query Parameters:**


| Param  | Type   | Description               |
| ------ | ------ | ------------------------- |
| limit  | int    | Max results (default: 10) |
| period | string | day, week, month          |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Popular searches retrieved successfully",
  "data": {
    "keywords": [
      {"keyword": "laptop gaming", "count": 15000},
      {"keyword": "iphone 15", "count": 12500},
      {"keyword": "samsung galaxy", "count": 10000},
      {"keyword": "headphone bluetooth", "count": 8500},
      {"keyword": "monitor gaming", "count": 7500}
    ],
    "period": "week"
  }
}
```

---

### 6. Recent Searches

Riwayat pencarian user.

**Endpoint:** `GET /search/recent`

**Authentication:** Required

**Query Parameters:**


| Param | Type | Description               |
| ----- | ---- | ------------------------- |
| limit | int  | Max results (default: 10) |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Recent searches retrieved successfully",
  "data": {
    "searches": [
      {
        "id": "search-001",
        "query": "laptop gaming",
        "searched_at": "2025-01-18T10:00:00Z"
      },
      {
        "id": "search-002",
        "query": "iphone 15",
        "searched_at": "2025-01-17T14:00:00Z"
      }
    ]
  }
}
```

---

### 7. Clear Recent Searches

Hapus riwayat pencarian.

**Endpoint:** `DELETE /search/recent`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Recent searches cleared successfully"
}
```

---

### 8. Trending Products

Produk trending.

**Endpoint:** `GET /search/trending`

**Authentication:** Optional

**Query Parameters:**


| Param       | Type   | Description        |
| ----------- | ------ | ------------------ |
| category_id | string | Filter by category |
| period      | string | day, week, month   |
| limit       | int    | Max results        |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Trending products retrieved successfully",
  "data": {
    "period": "week",
    "products": [
      {
        "id": "product-id",
        "name": "iPhone 15 Pro Max",
        "slug": "iphone-15-pro-max",
        "price": 22000000,
        "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/iphone.jpg",
        "vendor": {
          "name": "Apple Store Indonesia"
        },
        "trend_score": 95,
        "sold_last_period": 500,
        "growth_percentage": 25.5
      }
    ]
  }
}
```

---

### 9. Faceted Search

Search dengan filter facets detail.

**Endpoint:** `POST /search/facets`

**Authentication:** Optional

**Request Body:**

```json
{
  "query": "laptop",
  "filters": {
    "categories": ["laptop-gaming", "laptop-bisnis"],
    "brands": ["ASUS", "MSI"],
    "price_range": {
      "min": 10000000,
      "max": 30000000
    },
    "rating_min": 4,
    "locations": ["Jakarta", "Surabaya"],
    "attributes": [
      {
        "key": "RAM",
        "values": ["16GB", "32GB"]
      },
      {
        "key": "Storage",
        "values": ["512GB SSD", "1TB SSD"]
      }
    ]
  },
  "sort": {
    "field": "price",
    "order": "asc"
  },
  "cursor": null,
  "limit": 20
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Faceted search completed successfully",
  "data": {
    "hits": [...],
    "applied_filters": {
      "categories": ["laptop-gaming", "laptop-bisnis"],
      "brands": ["ASUS", "MSI"],
      "price_range": {"min": 10000000, "max": 30000000}
    },
    "available_facets": {
      "attributes": [
        {
          "key": "RAM",
          "values": [
            {"value": "8GB", "count": 25, "is_applied": false},
            {"value": "16GB", "count": 85, "is_applied": true},
            {"value": "32GB", "count": 45, "is_applied": true}
          ]
        },
        {
          "key": "Storage",
          "values": [
            {"value": "256GB SSD", "count": 15},
            {"value": "512GB SSD", "count": 60},
            {"value": "1TB SSD", "count": 80}
          ]
        }
      ]
    },
    "pagination": {...}
  }
}
```

---

### 10. Search analytics — result click (US-013)

**Endpoint:** `POST /search/analytics/click`

**Authentication:** Optional (user_id tercatat jika Bearer valid)

**Request body:**

```json
{
  "query": "laptop gaming",
  "product_id": "product-uuid",
  "position": 1,
  "session_id": "optional-session"
}
```

**Success:** `200 OK` — `data` kosong atau ringkasan konfirmasi.

---

### 11. Admin — search analytics (US-013)

**Endpoint:** `GET /admin/search/analytics`

**Authentication:** Required — JWT dengan role `admin` (atau `super_admin`)

**Query:** `days` (default `7`, max ~1 tahun) — rentang agregasi.

**Success:** `200 OK` — ringkasan: total pencarian, klik, CTR perkiraan, zero-result rate, top queries, zero-result queries, klik per posisi, tren harian (dari `search_db`).

---

### 12. Admin — synonyms (US-012)

| Method | Endpoint | Description |
| ------ | -------- | ----------- |
| GET | `/admin/search/synonyms` | Daftar set sinonim (format ES: istilah dipisah koma per baris DB) |
| POST | `/admin/search/synonyms` | Body `{ "terms": ["laptop", "notebook"] }` — minimal 2 istilah |
| DELETE | `/admin/search/synonyms/:id` | Hapus satu set sinonim |

**Authentication:** Required — admin JWT.

---

### 13. Admin — stop words (US-012)

| Method | Endpoint | Description |
| ------ | -------- | ----------- |
| GET | `/admin/search/stop-words` | Daftar stop word |
| POST | `/admin/search/stop-words` | Body `{ "words": ["yang", "dan"] }` |
| DELETE | `/admin/search/stop-words/:id` | Hapus satu kata |

**Authentication:** Required — admin JWT.

Catatan: penyimpanan di PostgreSQL; sinkron ke analyzer Elasticsearch (file/filter) dilakukan oleh pipeline DevOps/index reload terpisah.

---

### 14. Admin — manual ranking boost (US-012)

| Method | Endpoint | Description |
| ------ | -------- | ----------- |
| GET | `/admin/search/boost` | Daftar `field_key` + `weight` (default: name, description, short_description, sku) |
| PUT | `/admin/search/boost` | Body `{ "fields": { "name": 3.5, "description": 1.2 } }` |

**Authentication:** Required — admin JWT.

Catatan: nilai disimpan di DB; penerapan ke query multi_match dilakukan saat builder search membaca konfigurasi ini (evolusi lanjutan).

---

## Error Codes


| Code                | HTTP Status | Description                          |
| ------------------- | ----------- | ------------------------------------ |
| `INVALID_QUERY`     | 400         | Invalid search query                 |
| `QUERY_TOO_SHORT`   | 400         | Query too short (min 2 chars)        |
| `INVALID_FILTER`    | 400         | Invalid filter parameter             |
| `FORBIDDEN`         | 403         | Admin role required                  |
| `UNAUTHORIZED`      | 401         | Missing or invalid token (admin)     |
| `INDEX_UNAVAILABLE` | 503         | Search index temporarily unavailable |


---

## Performance Notes

### Response Time Targets


| Endpoint        | Target  | Max   |
| --------------- | ------- | ----- |
| Search Products | < 100ms | 500ms |
| Autocomplete    | < 50ms  | 200ms |
| Faceted Search  | < 150ms | 500ms |


### Caching


| Data                   | TTL        | Cache Layer |
| ---------------------- | ---------- | ----------- |
| Popular searches       | 1 hour     | Redis       |
| Category facets        | 5 minutes  | Redis       |
| Product search results | 30 seconds | Redis       |
| Autocomplete           | 5 minutes  | Redis       |


---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Previous:** [04-product-service-api.md](./04-product-service-api.md)
**Next:** [06-transaction-service-api.md](./06-transaction-service-api.md)