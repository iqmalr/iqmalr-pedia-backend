# IqmalrPedia - User Service API Contract

## Service Information


| Property     | Value                                            |
| ------------ | ------------------------------------------------ |
| Service Name | User Service                                     |
| Port         | 8083                                             |
| Base URL     | `/api/v1/users`                                  |
| Description  | User profiles, addresses, wishlists, preferences |


---

## Authentication

Semua endpoint memerlukan Bearer token authentication.

```
Authorization: Bearer <access_token>
```

---

## Endpoints

## Profile Management

### 1. Get Current User Profile

Mendapatkan profil user yang sedang login.

**Endpoint:** `GET /users/me`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Profile retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "full_name": "John Doe",
    "phone": "+6281234567890",
    "phone_verified": true,
    "avatar_url": "https://cdn.iqmalrpedia.com/avatars/user.jpg",
    "birth_date": "1990-01-15",
    "gender": "male",
    "bio": "Software developer and tech enthusiast",
    "role": "customer",
    "is_verified": true,
    "address_count": 2,
    "wishlist_count": 5,
    "created_at": "2025-01-18T10:00:00Z",
    "updated_at": "2025-01-18T12:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X GET https://api.iqmalrpedia.com/api/v1/users/me \
  -H "Authorization: Bearer <access_token>"
```

---

### 2. Update Profile

Update profil user.

**Endpoint:** `PUT /users/me`

**Authentication:** Required

**Request Body:**

```json
{
  "full_name": "John Doe Updated",
  "phone": "+6281234567890",
  "birth_date": "1990-01-15",
  "gender": "male",
  "bio": "Updated bio text",
  "avatar_url": "https://cdn.iqmalrpedia.com/avatars/new-avatar.jpg"
}
```

**Request Schema:**


| Field      | Type   | Required | Validation                             |
| ---------- | ------ | -------- | -------------------------------------- |
| full_name  | string | No       | Min 3, max 255 chars                   |
| phone      | string | No       | Valid phone format                     |
| birth_date | string | No       | Valid date, not in future              |
| gender     | string | No       | male, female, other, prefer_not_to_say |
| bio        | string | No       | Max 500 chars                          |
| avatar_url | string | No       | Valid URL                              |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Profile updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "full_name": "John Doe Updated",
    "phone": "+6281234567890",
    "birth_date": "1990-01-15",
    "gender": "male",
    "bio": "Updated bio text",
    "avatar_url": "https://cdn.iqmalrpedia.com/avatars/new-avatar.jpg",
    "updated_at": "2025-01-18T14:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X PUT https://api.iqmalrpedia.com/api/v1/users/me \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "John Doe Updated",
    "bio": "Updated bio"
  }'
```

---

### 3. Change Password

Mengganti password user.

**Endpoint:** `PUT /users/me/password`

**Authentication:** Required

**Request Body:**

```json
{
  "current_password": "OldPassword123!",
  "new_password": "NewPassword456!",
  "confirm_password": "NewPassword456!"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Password changed successfully",
  "data": null,
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Error Response (400 Bad Request):**

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Current password is incorrect",
    "details": [
      {
        "field": "current_password",
        "message": "Password does not match"
      }
    ]
  }
}
```

**Example:**

```bash
curl -X PUT https://api.iqmalrpedia.com/api/v1/users/me/password \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "current_password": "OldPassword123!",
    "new_password": "NewPassword456!",
    "confirm_password": "NewPassword456!"
  }'
```

---

## Address Management

### 4. List Addresses

Mendapatkan daftar alamat user.

**Endpoint:** `GET /users/me/addresses`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Addresses retrieved successfully",
  "data": {
    "addresses": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440001",
        "label": "Rumah",
        "recipient_name": "John Doe",
        "phone": "+6281234567890",
        "address_line1": "Jl. Sudirman No. 123",
        "address_line2": "Apt 4B",
        "city": "Jakarta Selatan",
        "state": "DKI Jakarta",
        "postal_code": "12345",
        "country": "Indonesia",
        "latitude": -6.2088,
        "longitude": 106.8456,
        "is_default": true,
        "address_type": "shipping",
        "full_address": "Jl. Sudirman No. 123, Apt 4B, Jakarta Selatan, DKI Jakarta, 12345, Indonesia",
        "created_at": "2025-01-18T10:00:00Z"
      }
    ],
    "total": 1
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X GET https://api.iqmalrpedia.com/api/v1/users/me/addresses \
  -H "Authorization: Bearer <access_token>"
```

---

### 5. Create Address

Menambahkan alamat baru.

**Endpoint:** `POST /users/me/addresses`

**Authentication:** Required

**Request Body:**

```json
{
  "label": "Kantor",
  "recipient_name": "John Doe",
  "phone": "+6281234567890",
  "address_line1": "Jl. Gatot Subroto No. 456",
  "address_line2": "Lantai 10",
  "city": "Jakarta Pusat",
  "state": "DKI Jakarta",
  "postal_code": "10220",
  "country": "Indonesia",
  "latitude": -6.2297,
  "longitude": 106.8295,
  "is_default": false,
  "address_type": "both"
}
```

**Request Schema:**


| Field          | Type    | Required | Validation              |
| -------------- | ------- | -------- | ----------------------- |
| label          | string  | No       | Max 100 chars           |
| recipient_name | string  | Yes      | Min 3, max 255 chars    |
| phone          | string  | Yes      | Valid phone format      |
| address_line1  | string  | Yes      | Min 5, max 500 chars    |
| address_line2  | string  | No       | Max 500 chars           |
| city           | string  | Yes      | Min 2, max 100 chars    |
| state          | string  | Yes      | Min 2, max 100 chars    |
| postal_code    | string  | Yes      | Min 3, max 10 chars     |
| country        | string  | No       | Default: Indonesia      |
| latitude       | number  | No       | -90 to 90               |
| longitude      | number  | No       | -180 to 180             |
| is_default     | boolean | No       | Default: false          |
| address_type   | string  | No       | shipping, billing, both |


**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Address created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440002",
    "label": "Kantor",
    "recipient_name": "John Doe",
    "phone": "+6281234567890",
    "address_line1": "Jl. Gatot Subroto No. 456",
    "address_line2": "Lantai 10",
    "city": "Jakarta Pusat",
    "state": "DKI Jakarta",
    "postal_code": "10220",
    "country": "Indonesia",
    "latitude": -6.2297,
    "longitude": 106.8295,
    "is_default": false,
    "address_type": "both",
    "created_at": "2025-01-18T14:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/users/me/addresses \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "label": "Kantor",
    "recipient_name": "John Doe",
    "phone": "+6281234567890",
    "address_line1": "Jl. Gatot Subroto No. 456",
    "city": "Jakarta Pusat",
    "state": "DKI Jakarta",
    "postal_code": "10220"
  }'
```

---

### 6. Get Address by ID

Mendapatkan detail alamat.

**Endpoint:** `GET /users/me/addresses/:id`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Address retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "label": "Rumah",
    "recipient_name": "John Doe",
    "phone": "+6281234567890",
    "address_line1": "Jl. Sudirman No. 123",
    "address_line2": null,
    "city": "Jakarta Selatan",
    "state": "DKI Jakarta",
    "postal_code": "12345",
    "country": "Indonesia",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "is_default": true,
    "address_type": "shipping",
    "full_address": "Jl. Sudirman No. 123, Jakarta Selatan, DKI Jakarta, 12345, Indonesia",
    "created_at": "2025-01-18T10:00:00Z",
    "updated_at": "2025-01-18T10:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X GET https://api.iqmalrpedia.com/api/v1/users/me/addresses/550e8400-e29b-41d4-a716-446655440001 \
  -H "Authorization: Bearer <access_token>"
```

---

### 7. Update Address

Update alamat.

**Endpoint:** `PUT /users/me/addresses/:id`

**Authentication:** Required

**Request Body:**

```json
{
  "label": "Rumah Utama",
  "recipient_name": "John Doe",
  "phone": "+6281234567890",
  "address_line1": "Jl. Sudirman No. 123 Updated",
  "city": "Jakarta Selatan",
  "state": "DKI Jakarta",
  "postal_code": "12345"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Address updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "label": "Rumah Utama",
    "recipient_name": "John Doe",
    "updated_at": "2025-01-18T14:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X PUT https://api.iqmalrpedia.com/api/v1/users/me/addresses/550e8400-e29b-41d4-a716-446655440001 \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "label": "Rumah Utama",
    "address_line1": "Jl. Sudirman No. 123 Updated"
  }'
```

---

### 8. Delete Address

Hapus alamat.

**Endpoint:** `DELETE /users/me/addresses/:id`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Address deleted successfully",
  "data": null,
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X DELETE https://api.iqmalrpedia.com/api/v1/users/me/addresses/550e8400-e29b-41d4-a716-446655440001 \
  -H "Authorization: Bearer <access_token>"
```

---

### 9. Set Default Address

Set alamat sebagai default.

**Endpoint:** `PUT /users/me/addresses/:id/default`

**Authentication:** Required

**Request Body:** None

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Default address updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "is_default": true
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X PUT https://api.iqmalrpedia.com/api/v1/users/me/addresses/550e8400-e29b-41d4-a716-446655440001/default \
  -H "Authorization: Bearer <access_token>"
```

---

## Wishlist Management

### 10. Get Wishlist

Mendapatkan daftar wishlist user.

**Endpoint:** `GET /users/me/wishlists`

**Authentication:** Required

**Query Parameters:**


| Param | Type | Required | Description                         |
| ----- | ---- | -------- | ----------------------------------- |
| page  | int  | No       | Page number, default 1              |
| limit | int  | No       | Items per page, default 20, max 100 |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Wishlist retrieved successfully",
  "data": {
    "items": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440010",
        "product_id": "550e8400-e29b-41d4-a716-446655440020",
        "variant_id": null,
        "product": {
          "id": "550e8400-e29b-41d4-a716-446655440020",
          "name": "Laptop ASUS ROG Strix",
          "slug": "laptop-asus-rog-strix-g15",
          "price": 15000000,
          "compare_price": 17000000,
          "stock": 10,
          "is_available": true,
          "primary_image": {
            "url": "https://cdn.iqmalrpedia.com/products/laptop-1.jpg",
            "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg"
          },
          "vendor": {
            "name": "Toko Elektronik Jaya",
            "slug": "toko-elektronik-jaya"
          }
        },
        "notes": "Birthday gift wishlist",
        "notify_price_drop": true,
        "target_price": 14000000,
        "created_at": "2025-01-18T10:00:00Z"
      }
    ],
    "pagination": {
      "total": 5,
      "page": 1,
      "limit": 20,
      "total_pages": 1
    }
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X GET "https://api.iqmalrpedia.com/api/v1/users/me/wishlists?page=1&limit=20" \
  -H "Authorization: Bearer <access_token>"
```

---

### 11. Add to Wishlist

Menambahkan produk ke wishlist.

**Endpoint:** `POST /users/me/wishlists`

**Authentication:** Required

**Request Body:**

```json
{
  "product_id": "550e8400-e29b-41d4-a716-446655440020",
  "variant_id": "550e8400-e29b-41d4-a716-446655440021",
  "notes": "Birthday gift wishlist",
  "notify_price_drop": true,
  "target_price": 14000000
}
```

**Request Schema:**


| Field             | Type    | Required | Validation         |
| ----------------- | ------- | -------- | ------------------ |
| product_id        | string  | Yes      | Valid product UUID |
| variant_id        | string  | No       | Valid variant UUID |
| notes             | string  | No       | Max 500 chars      |
| notify_price_drop | boolean | No       | Default: true      |
| target_price      | number  | No       | Positive number    |


**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Product added to wishlist",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440010",
    "product_id": "550e8400-e29b-41d4-a716-446655440020",
    "created_at": "2025-01-18T14:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/users/me/wishlists \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "550e8400-e29b-41d4-a716-446655440020",
    "notes": "Birthday gift"
  }'
```

---

### 12. Remove from Wishlist

Menghapus dari wishlist.

**Endpoint:** `DELETE /users/me/wishlists/:id`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Product removed from wishlist",
  "data": null,
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X DELETE https://api.iqmalrpedia.com/api/v1/users/me/wishlists/550e8400-e29b-41d4-a716-446655440010 \
  -H "Authorization: Bearer <access_token>"
```

---

## Preferences

### 13. Get Preferences

Mendapatkan preferensi notifikasi user.

**Endpoint:** `GET /users/me/preferences`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Preferences retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440030",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "order_updates": {
      "in_app": true,
      "email": true,
      "push": true,
      "sms": false
    },
    "payment_updates": {
      "in_app": true,
      "email": true,
      "push": true,
      "sms": true
    },
    "shipping_updates": {
      "in_app": true,
      "email": true,
      "push": true,
      "sms": true
    },
    "promotions": {
      "in_app": true,
      "email": true,
      "push": false,
      "sms": false
    },
    "reviews": {
      "in_app": true,
      "email": true,
      "push": true,
      "sms": false
    },
    "quiet_hours_enabled": true,
    "quiet_hours_start": "22:00:00",
    "quiet_hours_end": "07:00:00",
    "quiet_hours_timezone": "Asia/Jakarta",
    "language": "id",
    "currency": "IDR",
    "theme": "system",
    "created_at": "2025-01-18T10:00:00Z",
    "updated_at": "2025-01-18T10:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X GET https://api.iqmalrpedia.com/api/v1/users/me/preferences \
  -H "Authorization: Bearer <access_token>"
```

---

### 14. Update Preferences

Update preferensi user.

**Endpoint:** `PUT /users/me/preferences`

**Authentication:** Required

**Request Body:**

```json
{
  "order_updates": {
    "in_app": true,
    "email": true,
    "push": true,
    "sms": true
  },
  "promotions": {
    "in_app": false,
    "email": false,
    "push": false,
    "sms": false
  },
  "quiet_hours_enabled": true,
  "quiet_hours_start": "23:00:00",
  "quiet_hours_end": "06:00:00",
  "language": "id",
  "currency": "IDR",
  "theme": "dark"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Preferences updated successfully",
  "data": {
    "language": "id",
    "currency": "IDR",
    "theme": "dark",
    "updated_at": "2025-01-18T14:00:00Z"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T14:00:00Z"
  }
}
```

**Example:**

```bash
curl -X PUT https://api.iqmalrpedia.com/api/v1/users/me/preferences \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "promotions": {
      "in_app": false,
      "email": false,
      "push": false,
      "sms": false
    },
    "theme": "dark"
  }'
```

---

## Error Codes


| Code                   | HTTP Status | Description                   |
| ---------------------- | ----------- | ----------------------------- |
| `VALIDATION_ERROR`     | 400         | Request validation failed     |
| `UNAUTHORIZED`         | 401         | Authentication required       |
| `FORBIDDEN`            | 403         | Access denied                 |
| `NOT_FOUND`            | 404         | Resource not found            |
| `ADDRESS_NOT_FOUND`    | 404         | Address not found             |
| `WISHLIST_ITEM_EXISTS` | 409         | Product already in wishlist   |
| `MAX_ADDRESS_LIMIT`    | 400         | Maximum address limit reached |


---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Previous:** [01-auth-service-api.md](./01-auth-service-api.md)
**Next:** [03-vendor-service-api.md](./03-vendor-service-api.md)