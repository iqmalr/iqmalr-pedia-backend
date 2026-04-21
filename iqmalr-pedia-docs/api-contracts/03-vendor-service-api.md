# IqmalrPedia - Vendor Service API Contract

## Service Information


| Property     | Value                                                   |
| ------------ | ------------------------------------------------------- |
| Service Name | Vendor Service                                          |
| Port         | 8083                                                    |
| Base URL     | `/api/v1/vendors`                                       |
| Description  | Vendor stores, team management, bank accounts, settings |


---

## Endpoints

## Vendor Store Management

### 1. Create Vendor Store (Onboarding)

Membuat toko vendor baru.

**Endpoint:** `POST /vendors`

**Authentication:** Required (Role: vendor)

**Request Body:**

```json
{
  "name": "Toko Elektronik Jaya",
  "description": "Menyediakan berbagai produk elektronik berkualitas",
  "contact_email": "contact@tokoelektronikjaya.com",
  "contact_phone": "+6281234567890",
  "business_type": "company",
  "tax_id": "12.345.678.9-012.000",
  "address_line1": "Jl. Mangga Dua Raya No. 123",
  "address_line2": "Ruko Blok A",
  "city": "Jakarta Utara",
  "state": "DKI Jakarta",
  "postal_code": "14230",
  "country": "Indonesia",
  "website": "https://tokoelektronikjaya.com",
  "instagram": "@tokoelektronikjaya"
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Vendor store created successfully. Awaiting approval.",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "owner_id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Toko Elektronik Jaya",
    "slug": "toko-elektronik-jaya",
    "status": "pending",
    "created_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 2. List Vendors

Daftar vendor (public).

**Endpoint:** `GET /vendors`

**Authentication:** Optional

**Query Parameters:**


| Param  | Type   | Description                                   |
| ------ | ------ | --------------------------------------------- |
| page   | int    | Page number (default: 1)                      |
| limit  | int    | Items per page (default: 20, max: 100)        |
| search | string | Search by name                                |
| status | string | Filter by status (active, pending, suspended) |
| sort   | string | Sort field (created_at, name, rating_avg)     |
| order  | string | Sort order (asc, desc)                        |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Vendors retrieved successfully",
  "data": {
    "vendors": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "Toko Elektronik Jaya",
        "slug": "toko-elektronik-jaya",
        "logo_url": "https://cdn.iqmalrpedia.com/vendors/logo.jpg",
        "description": "Menyediakan berbagai produk elektronik",
        "rating_avg": 4.5,
        "total_products": 150,
        "total_reviews": 89,
        "city": "Jakarta Utara",
        "is_verified": true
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

### 3. Get Vendor by ID

Detail vendor berdasarkan ID.

**Endpoint:** `GET /vendors/:id`

**Authentication:** Optional

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Vendor retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "owner_id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Toko Elektronik Jaya",
    "slug": "toko-elektronik-jaya",
    "description": "Menyediakan berbagai produk elektronik berkualitas dengan harga terjangkau",
    "logo_url": "https://cdn.iqmalrpedia.com/vendors/logo.jpg",
    "banner_url": "https://cdn.iqmalrpedia.com/vendors/banner.jpg",
    "contact_email": "contact@tokoelektronikjaya.com",
    "contact_phone": "+6281234567890",
    "business_type": "company",
    "status": "active",
    "address": {
      "address_line1": "Jl. Mangga Dua Raya No. 123",
      "city": "Jakarta Utara",
      "state": "DKI Jakarta",
      "postal_code": "14230",
      "country": "Indonesia"
    },
    "total_products": 150,
    "total_sales": 50000000,
    "rating_avg": 4.5,
    "total_reviews": 89,
    "is_verified": true,
    "joined_at": "2025-01-01T00:00:00Z",
    "social_media": {
      "website": "https://tokoelektronikjaya.com",
      "instagram": "@tokoelektronikjaya"
    }
  }
}
```

---

### 4. Get Vendor by Slug

Detail vendor berdasarkan slug.

**Endpoint:** `GET /vendors/slug/:slug`

**Authentication:** Optional

**Response:** Same as Get Vendor by ID

---

### 5. Update Vendor

Update informasi toko.

**Endpoint:** `PUT /vendors/:id`

**Authentication:** Required (Owner or Admin)

**Request Body:**

```json
{
  "name": "Toko Elektronik Jaya Updated",
  "description": "Updated description",
  "contact_email": "new-email@example.com",
  "contact_phone": "+6281234567891"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Vendor updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Toko Elektronik Jaya Updated",
    "updated_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 6. Update Vendor Status (Admin)

Update status vendor.

**Endpoint:** `PUT /vendors/:id/status`

**Authentication:** Required (Admin only)

**Request Body:**

```json
{
  "status": "active",
  "reason": "Documents verified"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Vendor status updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "active",
    "approved_at": "2025-01-18T14:00:00Z",
    "approved_by": "admin-user-id"
  }
}
```

---

### 7. Upload Logo

Upload logo toko.

**Endpoint:** `POST /vendors/:id/logo`

**Authentication:** Required (Owner or Admin)

**Request:** multipart/form-data


| Field | Type | Required | Validation                      |
| ----- | ---- | -------- | ------------------------------- |
| file  | file | Yes      | Image (jpg, png, webp), max 2MB |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Logo uploaded successfully",
  "data": {
    "logo_url": "https://cdn.iqmalrpedia.com/vendors/logo-uuid.jpg"
  }
}
```

---

### 8. Upload Banner

Upload banner toko.

**Endpoint:** `POST /vendors/:id/banner`

**Authentication:** Required (Owner or Admin)

**Request:** multipart/form-data


| Field | Type | Required | Validation                                              |
| ----- | ---- | -------- | ------------------------------------------------------- |
| file  | file | Yes      | Image (jpg, png, webp), max 5MB, recommended 1920x400px |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Banner uploaded successfully",
  "data": {
    "banner_url": "https://cdn.iqmalrpedia.com/vendors/banner-uuid.jpg"
  }
}
```

---

## Vendor Team Management

### 9. Get Vendor Team

Daftar anggota tim vendor.

**Endpoint:** `GET /vendors/:id/users`

**Authentication:** Required (Team member)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Team members retrieved successfully",
  "data": {
    "members": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440010",
        "user_id": "550e8400-e29b-41d4-a716-446655440001",
        "user": {
          "id": "550e8400-e29b-41d4-a716-446655440001",
          "name": "John Doe",
          "email": "john@example.com",
          "avatar_url": "https://cdn.iqmalrpedia.com/avatars/john.jpg"
        },
        "role": "owner",
        "permissions": {},
        "is_active": true,
        "joined_at": "2025-01-01T00:00:00Z"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440011",
        "user_id": "550e8400-e29b-41d4-a716-446655440002",
        "user": {
          "id": "550e8400-e29b-41d4-a716-446655440002",
          "name": "Jane Smith",
          "email": "jane@example.com"
        },
        "role": "staff",
        "permissions": {
          "products": ["read", "write"],
          "orders": ["read"],
          "finances": []
        },
        "is_active": true,
        "joined_at": "2025-01-05T00:00:00Z"
      }
    ],
    "total": 2
  }
}
```

---

### 10. Invite Team Member

Undang anggota tim baru.

**Endpoint:** `POST /vendors/:id/invitations`

**Authentication:** Required (Owner or Admin)

**Request Body:**

```json
{
  "email": "newstaff@example.com",
  "role": "staff",
  "permissions": {
    "products": ["read", "write"],
    "orders": ["read"],
    "finances": []
  }
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Invitation sent successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440020",
    "email": "newstaff@example.com",
    "role": "staff",
    "status": "pending",
    "expires_at": "2025-01-25T10:00:00Z",
    "created_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 11. Accept Invitation

Terima undangan bergabung tim.

**Endpoint:** `POST /invitations/:token/accept`

**Authentication:** None (Token-based)

**Request Body:** None

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Invitation accepted successfully",
  "data": {
    "vendor_id": "550e8400-e29b-41d4-a716-446655440000",
    "vendor_name": "Toko Elektronik Jaya",
    "role": "staff",
    "joined_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 12. Update Team Member Role

Update role anggota tim.

**Endpoint:** `PUT /vendors/:vendorId/users/:userId`

**Authentication:** Required (Owner or Admin)

**Request Body:**

```json
{
  "role": "admin",
  "permissions": {
    "products": ["read", "write", "delete"],
    "orders": ["read", "write"],
    "finances": ["read"]
  },
  "is_active": true
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Team member updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440011",
    "role": "admin",
    "updated_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 13. Remove Team Member

Hapus anggota tim.

**Endpoint:** `DELETE /vendors/:vendorId/users/:userId`

**Authentication:** Required (Owner or Admin)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Team member removed successfully"
}
```

---

## Bank Account Management

> **Keamanan & kepatuhan:** Nomor rekening lengkap **tidak** boleh dikirim ke Vendor Service. Data sensitif dikumpulkan di **frontend** dan dikirim langsung ke **payment / payout provider** (mis. Stripe Connect, Xendit, Midtrans—sesuai pilihan produk). Provider mengembalikan **token referensi** (`payout_token`); backend hanya menyimpan token itu, metadata tampilan (nama bank, kode bank, nama pemilik), dan **4 digit terakhir** untuk UI (`last_4_digits`). Ini mengurangi risiko kebocoran PII dan beban kepatuhan dibanding menyimpan nomor rekening penuh di database kita.

### 14. List Bank Accounts

Daftar rekening bank vendor (tanpa token gateway; nomor ditampilkan ter-mask).

**Endpoint:** `GET /vendors/:id/bank-accounts`

**Authentication:** Required (Team member)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Bank accounts retrieved successfully",
  "data": {
    "accounts": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440030",
        "bank_name": "Bank Central Asia",
        "bank_code": "014",
        "masked_account": "**** 7890",
        "account_holder_name": "PT Toko Elektronik Jaya",
        "is_primary": true,
        "is_verified": true,
        "created_at": "2025-01-01T00:00:00Z"
      }
    ],
    "total": 1
  }
}
```

---

### 15. Add Bank Account

Menyimpan rekening payout setelah frontend mendapatkan token dari provider.

**Endpoint:** `POST /vendors/:id/bank-accounts`

**Authentication:** Required (Owner or Admin)

**Alur disarankan:**

1. User mengisi data rekening di UI.
2. Frontend memanggil API/SDK **provider** (bukan Vendor Service) untuk tokenisasi / verifikasi rekening.
3. Provider mengembalikan `payout_token` (dan biasanya informasi untuk `last_4_digits`).
4. Frontend memanggil endpoint ini dengan `payout_token` + metadata tampilan.

**Request Body:**

| Field | Type | Required | Description |
| ----- | ---- | -------- | ----------- |
| `bank_name` | string | Yes | Nama bank untuk tampilan (mis. "Bank Mandiri") |
| `bank_code` | string | No | Kode bank (mis. "008") |
| `payout_token` | string | Yes | Token / ID referensi dari payment gateway (bukan nomor rekening) |
| `last_4_digits` | string | Yes | Empat digit akhir rekening, hanya angka, untuk tampilan (mis. `"4321"`) |
| `account_holder_name` | string | Yes | Nama pemilik rekening |
| `stripe_connected_account_id` | string | Conditional | ID akun Stripe Connect (`acct_...`). **Wajib** jika `payout_token` berupa external account `ba_*`. Untuk `tok_*`, isi jika token dibuat dalam konteks Connect (header `Stripe-Account`). |
| `is_primary` | boolean | No | Default `false` |

**Backend:** jika `STRIPE_SECRET_KEY` diset, Vendor Service memanggil API Stripe untuk memverifikasi `tok_*` (token bank) atau `ba_*` (rekening eksternal pada akun Connect). Tanpa secret key, validasi gateway dinonaktifkan (hanya untuk pengembangan lokal).

```json
{
  "bank_name": "Bank Mandiri",
  "bank_code": "008",
  "payout_token": "tok_1ExampleFromStripeJs",
  "last_4_digits": "4321",
  "account_holder_name": "PT Toko Elektronik Jaya",
  "stripe_connected_account_id": "acct_1ExampleConnectAccount",
  "is_primary": false
}
```

**Validasi (backend):** `payout_token` tidak boleh berupa deretan 5–20 digit saja (ditolak agar bukan pengganti nomor rekening mentah). `last_4_digits` harus cocok dengan data yang dikembalikan Stripe bila tersedia. Token duplikat per vendor mengembalikan `409 DUPLICATE_PAYOUT_TOKEN`. Error Stripe lain → `502` dengan kode `STRIPE_ERROR`.

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Bank account added successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440031",
    "bank_name": "Bank Mandiri",
    "masked_account": "**** 4321",
    "is_verified": false,
    "created_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 16. Update Bank Account

Update metadata rekening (bukan token gateway).

**Endpoint:** `PUT /vendors/:vendorId/bank-accounts/:accountId`

**Authentication:** Required (Owner or Admin)

**Request Body:**

```json
{
  "account_holder_name": "PT Toko Elektronik Jaya Updated"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Bank account updated successfully"
}
```

---

### 17. Delete Bank Account

Hapus rekening bank.

**Endpoint:** `DELETE /vendors/:vendorId/bank-accounts/:accountId`

**Authentication:** Required (Owner or Admin)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Bank account deleted successfully"
}
```

---

### 18. Set Primary Bank Account

Set rekening utama.

**Endpoint:** `PUT /vendors/:vendorId/bank-accounts/:accountId/primary`

**Authentication:** Required (Owner or Admin)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Primary bank account updated successfully"
}
```

---

## Vendor Settings

### 19. Get Vendor Settings

Daftar pengaturan vendor.

**Endpoint:** `GET /vendors/:id/settings`

**Authentication:** Required (Team member)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Settings retrieved successfully",
  "data": {
    "settings": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440040",
        "setting_key": "notification.order_new",
        "setting_value": ["email", "push"],
        "description": "Notification for new orders"
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440041",
        "setting_key": "order.processing_days",
        "setting_value": 3,
        "description": "Default processing days"
      }
    ]
  }
}
```

---

### 20. Update Vendor Setting

Update pengaturan.

**Endpoint:** `PUT /vendors/:id/settings/:key`

**Authentication:** Required (Owner or Admin)

**Request Body:**

```json
{
  "setting_value": ["email", "push", "sms"]
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Setting updated successfully",
  "data": {
    "setting_key": "notification.order_new",
    "setting_value": ["email", "push", "sms"],
    "updated_at": "2025-01-18T14:00:00Z"
  }
}
```

---

## Vendor Dashboard

### 21. Get Vendor Dashboard Stats

Statistik dashboard vendor.

**Endpoint:** `GET /vendors/:id/dashboard`

**Authentication:** Required (Team member)

**Query Parameters:**


| Param      | Type | Description       |
| ---------- | ---- | ----------------- |
| start_date | date | Start date filter |
| end_date   | date | End date filter   |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Dashboard stats retrieved successfully",
  "data": {
    "period": {
      "start_date": "2025-01-01",
      "end_date": "2025-01-18"
    },
    "products": {
      "total": 150,
      "active": 120,
      "out_of_stock": 15,
      "draft": 15
    },
    "orders": {
      "total": 250,
      "pending": 10,
      "processing": 20,
      "shipped": 30,
      "delivered": 180,
      "cancelled": 10,
      "total_revenue": 75000000
    },
    "transactions": {
      "total_sales": 75000000,
      "total_commissions": 3750000,
      "net_earnings": 71250000,
      "pending_withdrawal": 5000000,
      "available_balance": 66250000
    },
    "reviews": {
      "total": 89,
      "pending_response": 5,
      "average_rating": 4.5,
      "rating_distribution": {
        "5": 50,
        "4": 25,
        "3": 10,
        "2": 3,
        "1": 1
      }
    },
    "top_products": [
      {
        "id": "product-id-1",
        "name": "Laptop ASUS ROG",
        "sold_count": 25,
        "revenue": 37500000
      }
    ]
  }
}
```

---

## Error Codes


| Code                          | HTTP Status | Description                   |
| ----------------------------- | ----------- | ----------------------------- |
| `VENDOR_NOT_FOUND`            | 404         | Vendor not found              |
| `STORE_NAME_EXISTS`           | 409         | Store name already taken      |
| `ALREADY_VENDOR`              | 409         | User already has a store      |
| `NOT_VENDOR_OWNER`            | 403         | Not the vendor owner          |
| `TEAM_MEMBER_NOT_FOUND`       | 404         | Team member not found         |
| `CANNOT_REMOVE_OWNER`         | 400         | Cannot remove owner from team |
| `BANK_ACCOUNT_NOT_FOUND`      | 404         | Bank account not found        |
| `DUPLICATE_PAYOUT_TOKEN`      | 409         | Token payout sudah terdaftar untuk vendor ini |
| `STRIPE_ERROR`                | 502         | Gagal memanggil Stripe saat validasi token    |
| `VALIDATION_ERROR`            | 400         | Termasuk `payout_token` / `last_4_digits` tidak valid (lihat pesan) |
| `INVITATION_EXPIRED`          | 400         | Invitation has expired        |
| `INVITATION_ALREADY_ACCEPTED` | 400         | Invitation already accepted   |


---

**Document Version:** 1.1.0
**Last Updated:** 2025-03-23
**Previous:** [02-user-service-api.md](./02-user-service-api.md)
**Next:** [04-product-service-api.md](./04-product-service-api.md)