# IqmalrPedia - Admin Service API Contract

## Service Information

| Property     | Value                                          |
| ------------ | ---------------------------------------------- |
| Service Name | Admin Service                                  |
| Port         | 8090                                           |
| Base URL     | `/api/v1/admin`                                |
| Description  | Back-office administration: dashboard, user/vendor/product moderation, order management, disputes, reporting, and admin-user RBAC |

---

## Authentication Model

All endpoints except `POST /auth/login`, `GET /health`, and `GET /ready` require:

```
Authorization: Bearer <admin_jwt>
```

The JWT is issued exclusively by `POST /auth/login` and is separate from the customer/vendor JWT issued by auth-service. It carries the admin's `id`, `role`, and `permissions` claims.

Two middleware layers protect every protected route:

- **RequireAdmin** — validates the JWT and injects `admin_id`, `admin_role`, and `admin_permissions` into the Gin context.
- **AuditMiddleware** — writes a row to `admin_audit_logs` for every mutating request (POST / PUT / PATCH / DELETE).

Additionally, each route carries a **RequirePermission** check. The permission string is listed per endpoint. Wildcards (`*`, `orders.*`) grant broad access; explicit strings (`orders.refund`) are also supported.

Some endpoints additionally require **RequireRole("super_admin")** — noted explicitly in the endpoint description.

---

## Response Envelope

### Success

```json
{
  "success": true,
  "message": "human-readable message",
  "data": { ... },
  "meta": {
    "request_id": "uuid-v7",
    "timestamp": "2026-04-08T10:00:00Z"
  }
}
```

`data` is `null` for operations that return no payload (e.g. approve/reject/suspend).

### Error

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "human-readable description",
    "details": [
      { "field": "email", "message": "invalid email format" }
    ]
  },
  "meta": {
    "request_id": "uuid-v7",
    "timestamp": "2026-04-08T10:00:00Z"
  }
}
```

`details` is omitted when empty.

---

## Infrastructure Endpoints

### GET /health

Liveness probe. No authentication required.

**Response (200 OK):**

```json
{ "status": "ok" }
```

---

### GET /ready

Readiness probe — checks database connectivity. No authentication required.

**Response (200 OK):**

```json
{ "status": "ready" }
```

**Response (503 Service Unavailable):**

```json
{ "status": "not ready", "reason": "database unreachable" }
```

---

## Auth Endpoints

### 1. Admin Login

**Endpoint:** `POST /api/v1/admin/auth/login`

**Authentication:** None

**Request Body:**

```json
{
  "email": "admin@iqmalrpedia.com",
  "password": "SecurePass1!"
}
```

| Field    | Type   | Required | Validation          |
| -------- | ------ | -------- | ------------------- |
| email    | string | Yes      | valid email format  |
| password | string | Yes      | min length 8        |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGci...",
    "expires_at": "2026-04-08T18:00:00Z",
    "admin": {
      "id": "uuid-v7",
      "email": "admin@iqmalrpedia.com",
      "name": "Super Admin",
      "role": "super_admin",
      "permissions": ["*"]
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Error Responses:**

| Code                 | HTTP | Description                     |
| -------------------- | ---- | ------------------------------- |
| `VALIDATION_ERROR`   | 400  | Missing or malformed fields     |
| `INVALID_CREDENTIALS`| 401  | Wrong email or password         |
| `ADMIN_INACTIVE`     | 403  | Admin account is deactivated    |
| `LOGIN_ERROR`        | 500  | Internal server error           |

---

## Dashboard Endpoints

Permission required for all: `dashboard.view`

### 2. Get Dashboard

**Endpoint:** `GET /api/v1/admin/dashboard`

**Authentication:** Admin JWT

**Notes:** Response is cached in Redis for up to 60 seconds. Returns partial data (upstream-error fields set to zero) if any upstream service is unavailable.

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "dashboard data retrieved",
  "data": {
    "today": {
      "revenue": "4500000.00",
      "orders": 42,
      "new_users": 15,
      "new_vendors": 2
    },
    "trends": {
      "revenue_7d": [
        { "date": "2026-04-01", "revenue": "3200000.00" }
      ],
      "revenue_30d": [
        { "date": "2026-03-10", "revenue": "2900000.00" }
      ],
      "orders_7d": [
        { "date": "2026-04-01", "orders": 38 }
      ],
      "users_30d": [
        { "date": "2026-03-10", "users": 12 }
      ]
    },
    "alerts_count": {
      "pending_vendor_verifications": 5,
      "unresolved_disputes": 0,
      "low_stock_products": 3
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 3. Get Live Metrics

**Endpoint:** `GET /api/v1/admin/metrics`

**Authentication:** Admin JWT

**Notes:** Never cached; queries upstream services on every call.

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "metrics retrieved",
  "data": {
    "revenue": "4500000.00",
    "orders": 42,
    "new_users": 15,
    "new_vendors": 2
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 4. Get Alerts

**Endpoint:** `GET /api/v1/admin/alerts`

**Authentication:** Admin JWT

**Notes:** Never cached; queries upstream services on every call.

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "alerts retrieved",
  "data": {
    "pending_vendor_verifications": 5,
    "unresolved_disputes": 0,
    "low_stock_products": 3
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

## User Management Endpoints

### 5. List Users

**Endpoint:** `GET /api/v1/admin/users`

**Authentication:** Admin JWT

**Permission:** `users.view`

**Query Parameters:**

| Param  | Type   | Description                              |
| ------ | ------ | ---------------------------------------- |
| page   | int    | Page number (default 1)                  |
| limit  | int    | Items per page (default 20, max 100)     |
| search | string | Search by name or email                  |
| role   | string | Filter by role                           |
| status | string | Filter by status (active / banned)       |
| sort   | string | Sort field                               |
| order  | string | asc or desc                              |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "users retrieved",
  "data": {
    "data": [
      {
        "id": "user-uuid",
        "name": "John Doe",
        "email": "john@example.com",
        "role": "buyer",
        "status": "active",
        "registered_at": "2026-01-15T08:00:00Z",
        "last_active_at": "2026-04-07T14:22:00Z",
        "order_count": 12
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 150,
      "total_pages": 8
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 6. Get User

**Endpoint:** `GET /api/v1/admin/users/:id`

**Authentication:** Admin JWT

**Permission:** `users.view`

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "user retrieved",
  "data": {
    "id": "user-uuid",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+6281234567890",
    "role": "buyer",
    "status": "active",
    "banned_at": null,
    "banned_reason": null,
    "registered_at": "2026-01-15T08:00:00Z",
    "last_active_at": "2026-04-07T14:22:00Z",
    "addresses": [],
    "activity_log": []
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Error Responses:**

| Code         | HTTP | Description      |
| ------------ | ---- | ---------------- |
| `NOT_FOUND`  | 404  | User not found   |

---

### 7. Update User

**Endpoint:** `PUT /api/v1/admin/users/:id`

**Authentication:** Admin JWT

**Permission:** `users.update`

**Request Body:** At least one field required.

```json
{
  "name": "Jane Doe",
  "phone": "+6289876543210",
  "role": "seller"
}
```

| Field | Type   | Required | Description                             |
| ----- | ------ | -------- | --------------------------------------- |
| name  | string | No       | New display name                        |
| phone | string | No       | New phone number                        |
| role  | string | No       | New role: buyer, seller, or admin       |

**Success Response (200 OK):** `data: null`

---

### 8. Ban User

**Endpoint:** `POST /api/v1/admin/users/:id/ban`

**Authentication:** Admin JWT

**Permission:** `users.ban`

**Request Body:**

```json
{
  "reason": "Repeated policy violations"
}
```

| Field  | Type   | Required | Validation  |
| ------ | ------ | -------- | ----------- |
| reason | string | Yes      | min length 3 |

**Success Response (200 OK):** `data: null`

---

### 9. Unban User

**Endpoint:** `POST /api/v1/admin/users/:id/unban`

**Authentication:** Admin JWT

**Permission:** `users.ban`

**Request Body:** None

**Success Response (200 OK):** `data: null`

---

## Vendor Management Endpoints

### 10. List Vendors

**Endpoint:** `GET /api/v1/admin/vendors`

**Authentication:** Admin JWT

**Permission:** `vendors.view`

**Query Parameters:**

| Param               | Type   | Description                                        |
| ------------------- | ------ | -------------------------------------------------- |
| page                | int    | Page number (default 1)                            |
| limit               | int    | Items per page (default 20, max 100)               |
| search              | string | Search by name or owner email                      |
| verification_status | string | pending / approved / rejected                      |
| status              | string | active / suspended                                 |
| sort                | string | Sort field                                         |
| order               | string | asc or desc                                        |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "vendors retrieved",
  "data": {
    "data": [
      {
        "id": "vendor-uuid",
        "name": "Toko Elektronik Jaya",
        "slug": "toko-elektronik-jaya",
        "owner_email": "owner@tej.com",
        "verification_status": "approved",
        "status": "active",
        "rating": 4.8,
        "review_count": 120,
        "product_count": 45,
        "total_sales": "150000000.00",
        "commission_rate": 5.0,
        "created_at": "2025-06-01T00:00:00Z",
        "verified_at": "2025-06-05T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 80,
      "total_pages": 4
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 11. List Pending Vendors

**Endpoint:** `GET /api/v1/admin/vendors/pending`

**Authentication:** Admin JWT

**Permission:** `vendors.verify`

**Query Parameters:** Same as List Vendors. `verification_status` is forced to `pending` internally.

**Success Response (200 OK):** Same envelope as List Vendors.

---

### 12. Get Vendor

**Endpoint:** `GET /api/v1/admin/vendors/:id`

**Authentication:** Admin JWT

**Permission:** `vendors.view`

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "vendor retrieved",
  "data": {
    "id": "vendor-uuid",
    "name": "Toko Elektronik Jaya",
    "slug": "toko-elektronik-jaya",
    "owner_email": "owner@tej.com",
    "description": "Electronics retailer",
    "verification_status": "approved",
    "status": "active",
    "rating": 4.8,
    "review_count": 120,
    "product_count": 45,
    "total_sales": "150000000.00",
    "commission_rate": 5.0,
    "verification_notes": null,
    "verified_at": "2025-06-05T10:00:00Z",
    "verified_by_admin_id": "admin-uuid",
    "documents": [],
    "created_at": "2025-06-01T00:00:00Z",
    "updated_at": "2026-01-10T08:00:00Z"
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Error Responses:**

| Code         | HTTP | Description        |
| ------------ | ---- | ------------------ |
| `NOT_FOUND`  | 404  | Vendor not found   |

---

### 13. Approve Vendor

**Endpoint:** `POST /api/v1/admin/vendors/:id/approve`

**Authentication:** Admin JWT

**Permission:** `vendors.verify`

**Request Body:** Optional.

```json
{
  "notes": "All documents verified."
}
```

**Success Response (200 OK):** `data: null`

**Error Responses:**

| Code                   | HTTP | Description                              |
| ---------------------- | ---- | ---------------------------------------- |
| `VENDOR_STATE_CONFLICT`| 409  | Vendor is not in pending state           |
| `NOT_FOUND`            | 404  | Vendor not found                         |

---

### 14. Reject Vendor

**Endpoint:** `POST /api/v1/admin/vendors/:id/reject`

**Authentication:** Admin JWT

**Permission:** `vendors.verify`

**Request Body:**

```json
{
  "reason": "Missing business license"
}
```

| Field  | Type   | Required | Validation   |
| ------ | ------ | -------- | ------------ |
| reason | string | Yes      | min length 3 |

**Success Response (200 OK):** `data: null`

**Error Responses:**

| Code                   | HTTP | Description                  |
| ---------------------- | ---- | ---------------------------- |
| `VENDOR_STATE_CONFLICT`| 409  | Vendor is not in pending state |
| `NOT_FOUND`            | 404  | Vendor not found              |

---

### 15. Suspend Vendor

**Endpoint:** `POST /api/v1/admin/vendors/:id/suspend`

**Authentication:** Admin JWT

**Permission:** `vendors.suspend`

**Request Body:**

```json
{
  "reason": "Multiple customer complaints"
}
```

| Field  | Type   | Required | Validation   |
| ------ | ------ | -------- | ------------ |
| reason | string | Yes      | min length 3 |

**Success Response (200 OK):** `data: null`

**Error Responses:**

| Code                   | HTTP | Description                       |
| ---------------------- | ---- | --------------------------------- |
| `VENDOR_STATE_CONFLICT`| 409  | Vendor is not in approved state   |
| `NOT_FOUND`            | 404  | Vendor not found                  |

---

### 16. Activate Vendor

**Endpoint:** `POST /api/v1/admin/vendors/:id/activate`

**Authentication:** Admin JWT

**Permission:** `vendors.suspend`

**Request Body:** None

**Success Response (200 OK):** `data: null`

**Error Responses:**

| Code                   | HTTP | Description                        |
| ---------------------- | ---- | ---------------------------------- |
| `VENDOR_STATE_CONFLICT`| 409  | Vendor is not in suspended state   |
| `NOT_FOUND`            | 404  | Vendor not found                   |

---

### 17. Update Commission Rate

**Endpoint:** `PUT /api/v1/admin/vendors/:id/commission`

**Authentication:** Admin JWT

**Permission:** `vendors.update`

**Request Body:**

```json
{
  "rate": 7.5
}
```

| Field | Type    | Required | Validation         |
| ----- | ------- | -------- | ------------------ |
| rate  | float64 | Yes      | gte=0, lte=100     |

**Success Response (200 OK):** `data: null`

**Error Responses:**

| Code         | HTTP | Description      |
| ------------ | ---- | ---------------- |
| `NOT_FOUND`  | 404  | Vendor not found |

---

## Product Moderation Endpoints

### 18. List Products

**Endpoint:** `GET /api/v1/admin/products`

**Authentication:** Admin JWT

**Permission:** `products.view`

**Query Parameters:**

| Param       | Type   | Description                          |
| ----------- | ------ | ------------------------------------ |
| page        | int    | Page number (default 1)              |
| limit       | int    | Items per page (default 20, max 100) |
| search      | string | Search by name                       |
| status      | string | Filter by product status             |
| vendor_id   | string | Filter by vendor UUID                |
| category_id | string | Filter by category UUID              |
| sort        | string | Sort field                           |
| order       | string | asc or desc                          |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "products retrieved",
  "data": {
    "data": [
      {
        "id": "product-uuid",
        "name": "Laptop ASUS ROG",
        "slug": "laptop-asus-rog",
        "vendor_id": "vendor-uuid",
        "category_id": "category-uuid",
        "price": 15000000,
        "status": "active",
        "moderation_status": "approved",
        "is_featured": false,
        "is_active": true,
        "created_at": "2026-01-10T08:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 300,
      "total_pages": 15
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 19. List Moderation Queue

**Endpoint:** `GET /api/v1/admin/products/moderation-queue`

**Authentication:** Admin JWT

**Permission:** `products.moderate`

**Notes:** Route is registered before `/:id` to prevent Gin from interpreting "moderation-queue" as a UUID path parameter.

**Query Parameters:**

| Param       | Type   | Description                               |
| ----------- | ------ | ----------------------------------------- |
| page        | int    | Page number (default 1)                   |
| limit       | int    | Items per page (default 20, max 100)      |
| status      | string | Moderation status filter (e.g. pending)   |
| vendor_id   | string | Filter by vendor UUID                     |
| category_id | string | Filter by category UUID                   |
| from        | string | Start date filter (RFC3339)               |
| to          | string | End date filter (RFC3339)                 |

**Success Response (200 OK):** Same envelope as List Products.

---

### 20. Get Product

**Endpoint:** `GET /api/v1/admin/products/:id`

**Authentication:** Admin JWT

**Permission:** `products.view`

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "product retrieved",
  "data": {
    "id": "product-uuid",
    "name": "Laptop ASUS ROG",
    "slug": "laptop-asus-rog",
    "vendor_id": "vendor-uuid",
    "category_id": "category-uuid",
    "sku": "ROG-G15-001",
    "description": "High-performance gaming laptop",
    "short_desc": "RTX 4070, 32GB RAM",
    "price": 15000000,
    "compare_price": 17000000,
    "currency": "IDR",
    "stock_quantity": 25,
    "stock_status": "in_stock",
    "status": "active",
    "moderation_status": "approved",
    "moderation_notes": null,
    "moderated_by_admin_id": "admin-uuid",
    "moderated_at": "2026-01-11T09:00:00Z",
    "is_featured": false,
    "is_active": true,
    "brand": "ASUS",
    "rating_avg": 4.7,
    "total_reviews": 85,
    "total_sold": 210,
    "created_at": "2026-01-10T08:00:00Z",
    "updated_at": "2026-01-11T09:00:00Z"
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 21. Approve Product

**Endpoint:** `POST /api/v1/admin/products/:id/approve`

**Authentication:** Admin JWT

**Permission:** `products.moderate`

**Request Body:** Optional.

```json
{
  "notes": "Product meets all listing guidelines."
}
```

**Success Response (200 OK):** `data: null`

---

### 22. Reject Product

**Endpoint:** `POST /api/v1/admin/products/:id/reject`

**Authentication:** Admin JWT

**Permission:** `products.moderate`

**Request Body:**

```json
{
  "notes": "Images do not meet minimum resolution."
}
```

**Success Response (200 OK):** `data: null`

---

### 23. Request Changes on Product

**Endpoint:** `POST /api/v1/admin/products/:id/request-changes`

**Authentication:** Admin JWT

**Permission:** `products.moderate`

**Request Body:**

```json
{
  "notes": "Please add more detailed specifications."
}
```

**Success Response (200 OK):** `data: null`

---

### 24. Takedown Product

**Endpoint:** `POST /api/v1/admin/products/:id/takedown`

**Authentication:** Admin JWT

**Permission:** `products.moderate`

**Request Body:**

```json
{
  "notes": "Counterfeit item, removed per IP policy."
}
```

**Success Response (200 OK):** `data: null`

---

### 25. Feature / Unfeature Product

**Endpoint:** `POST /api/v1/admin/products/:id/feature`

**Authentication:** Admin JWT

**Permission:** `products.update`

**Request Body:**

```json
{
  "featured": true
}
```

| Field    | Type | Required | Description                  |
| -------- | ---- | -------- | ---------------------------- |
| featured | bool | Yes      | true to feature, false to un-feature |

**Success Response (200 OK):** `data: null`

---

## Order Management Endpoints

### 26. List Orders

**Endpoint:** `GET /api/v1/admin/orders`

**Authentication:** Admin JWT

**Permission:** `orders.view`

**Query Parameters:**

| Param          | Type   | Description                              |
| -------------- | ------ | ---------------------------------------- |
| page           | int    | Page number (default 1)                  |
| limit          | int    | Items per page (default 20, max 100)     |
| status         | string | Filter by order status                   |
| payment_status | string | Filter by payment status                 |
| vendor_id      | string | Filter by vendor UUID                    |
| user_id        | string | Filter by customer UUID                  |
| start_date     | string | Start date filter (RFC3339)              |
| end_date       | string | End date filter (RFC3339)                |
| search         | string | Search by order number                   |
| min_amount     | string | Minimum total amount filter              |
| max_amount     | string | Maximum total amount filter              |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "orders retrieved",
  "data": {
    "data": [
      {
        "id": "order-uuid",
        "order_number": "ORD-20260408-0001",
        "user_id": "user-uuid",
        "status": "processing",
        "payment_status": "paid",
        "total_amount": "27500000.00",
        "currency": "IDR",
        "created_at": "2026-04-08T10:00:00Z",
        "updated_at": "2026-04-08T11:00:00Z"
      }
    ],
    "pagination": {
      "total": 500,
      "page": 1,
      "limit": 20,
      "total_pages": 25
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 27. Get Order

**Endpoint:** `GET /api/v1/admin/orders/:id`

**Authentication:** Admin JWT

**Permission:** `orders.view`

**Notes:** Returns the full order detail object as returned by transaction-service's admin order endpoint (pass-through).

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "order retrieved",
  "data": { "...full order detail from transaction-service..." },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Error Responses:**

| Code         | HTTP | Description       |
| ------------ | ---- | ----------------- |
| `NOT_FOUND`  | 404  | Order not found   |

---

### 28. Update Order Status

**Endpoint:** `PUT /api/v1/admin/orders/:id/status`

**Authentication:** Admin JWT

**Permission:** `orders.update`

**Request Body:**

```json
{
  "status": "shipped",
  "reason": "Manually marked as shipped after carrier confirmation",
  "tracking_number": "JNE987654321"
}
```

| Field           | Type   | Required | Description                    |
| --------------- | ------ | -------- | ------------------------------ |
| status          | string | Yes      | Target order status            |
| reason          | string | Yes      | Justification for override     |
| tracking_number | string | No       | Shipping tracking number       |

**Success Response (200 OK):** `data: null`

**Error Responses:**

| Code                  | HTTP | Description                        |
| --------------------- | ---- | ---------------------------------- |
| `ORDER_STATE_CONFLICT`| 409  | Invalid state transition           |

---

### 29. Refund Order

**Endpoint:** `POST /api/v1/admin/orders/:id/refund`

**Authentication:** Admin JWT

**Permission:** `orders.refund`

**Request Body:**

```json
{
  "amount": "27500000.00",
  "reason": "Customer return approved"
}
```

| Field  | Type   | Required | Description             |
| ------ | ------ | -------- | ----------------------- |
| amount | string | Yes      | Refund amount as string |
| reason | string | Yes      | Refund justification    |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "refund issued",
  "data": {
    "message": "Refund processed via Stripe",
    "refund_id": "re_stripe_id",
    "status": "succeeded"
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

## Dispute Management Endpoints

### 30. List Disputes

**Endpoint:** `GET /api/v1/admin/disputes`

**Authentication:** Admin JWT

**Permission:** `disputes.view`

**Query Parameters:**

| Param    | Type   | Description                     |
| -------- | ------ | ------------------------------- |
| page     | int    | Page number (default 1)         |
| limit    | int    | Items per page                  |
| order_id | string | Filter by order UUID            |
| user_id  | string | Filter by customer UUID         |
| status   | string | open / resolved / closed        |
| from     | string | Start date filter (RFC3339)     |
| to       | string | End date filter (RFC3339)       |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "disputes retrieved",
  "data": {
    "data": [
      {
        "id": "dispute-uuid",
        "order_id": "order-uuid",
        "opened_by_user_id": "user-uuid",
        "reason": "Item not as described",
        "status": "open",
        "resolution_notes": null,
        "resolved_by_admin_id": null,
        "resolved_at": null,
        "created_at": "2026-04-01T08:00:00Z",
        "updated_at": "2026-04-01T08:00:00Z"
      }
    ],
    "pagination": {
      "total": 20,
      "page": 1,
      "limit": 20,
      "total_pages": 1
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 31. Get Dispute

**Endpoint:** `GET /api/v1/admin/disputes/:id`

**Authentication:** Admin JWT

**Permission:** `disputes.view`

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "dispute retrieved",
  "data": {
    "id": "dispute-uuid",
    "order_id": "order-uuid",
    "opened_by_user_id": "user-uuid",
    "reason": "Item not as described",
    "status": "open",
    "resolution_notes": null,
    "resolved_by_admin_id": null,
    "resolved_at": null,
    "created_at": "2026-04-01T08:00:00Z",
    "updated_at": "2026-04-01T08:00:00Z"
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 32. Resolve Dispute

**Endpoint:** `POST /api/v1/admin/disputes/:id/resolve`

**Authentication:** Admin JWT

**Permission:** `disputes.resolve`

**Request Body:**

```json
{
  "resolution_notes": "Refund approved after review",
  "refund": {
    "amount": "15000000.00",
    "reason": "Partial refund for defective item"
  }
}
```

| Field            | Type   | Required | Description                           |
| ---------------- | ------ | -------- | ------------------------------------- |
| resolution_notes | string | Yes      | Admin's resolution rationale          |
| refund           | object | No       | Optional refund to issue on resolution |
| refund.amount    | string | Yes*     | Amount to refund (required if refund is present) |
| refund.reason    | string | No       | Refund reason                         |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "dispute resolved",
  "data": {
    "message": "Dispute resolved",
    "data": { "...updated dispute object..." },
    "refund": { "...refund result if issued..." }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

## Report Endpoints

All report endpoints require at minimum `reports.view` permission; the financial report also requires `reports.financial`.

### 33. Sales Report

**Endpoint:** `GET /api/v1/admin/reports/sales`

**Authentication:** Admin JWT

**Permission:** `reports.view`

**Query Parameters:**

| Param            | Type   | Required | Description                                                          |
| ---------------- | ------ | -------- | -------------------------------------------------------------------- |
| from             | string | Yes      | Start date (RFC3339 or YYYY-MM-DD)                                   |
| to               | string | Yes      | End date (RFC3339 or YYYY-MM-DD)                                     |
| granularity      | string | No       | day / week / month (default: day)                                    |
| vendor_id        | string | No       | Filter to a single vendor                                            |
| product_ids      | string | No       | Comma-separated product UUIDs                                        |
| compare_previous | bool   | No       | Attach delta vs. prior equivalent window                             |
| nocache          | bool   | No       | Bypass Redis cache (requires reports.financial; ignored otherwise)   |

**Notes:** `category_id` is not accepted here. The caller must resolve it to `product_ids` via product-service first.

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "sales report retrieved",
  "data": {
    "summary": {
      "total_revenue": 450000000,
      "total_orders": 320,
      "average_order_value": 1406250,
      "unique_customers": 215
    },
    "comparison": {
      "previous_revenue": 390000000,
      "revenue_delta_pct": 15.38,
      "previous_orders": 280,
      "orders_delta_pct": 14.29
    },
    "by_category": [
      { "category_id": "cat-uuid", "name": "Electronics", "revenue": 200000000, "orders": 140 }
    ],
    "by_vendor_tier": [
      { "tier": "gold", "revenue": 300000000, "orders": 200 }
    ],
    "top_products": [
      { "product_id": "prod-uuid", "name": "Laptop ASUS ROG", "units_sold": 50, "revenue": 750000000 }
    ],
    "top_vendors": [
      { "vendor_id": "vendor-uuid", "name": "Toko Elektronik Jaya", "revenue": 300000000, "orders": 200 }
    ],
    "time_series": [
      { "date": "2026-04-01", "revenue": 45000000, "orders": 32 }
    ]
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

`comparison` is omitted when `compare_previous=false` (default).

---

### 34. Orders Report

**Endpoint:** `GET /api/v1/admin/reports/orders`

**Authentication:** Admin JWT

**Permission:** `reports.view`

**Query Parameters:** Same as Sales Report (minus `product_ids`).

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "orders report retrieved",
  "data": {
    "by_status": [
      { "status": "delivered", "count": 250, "percentage": 78.1 },
      { "status": "cancelled", "count": 30, "percentage": 9.4 }
    ],
    "fulfillment_avg_hours": 36.5,
    "cancellation_rate": 0.094,
    "return_rate": 0.025,
    "time_series": [
      { "date": "2026-04-01", "created": 32, "completed": 28, "cancelled": 3 }
    ]
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 35. Financial Report

**Endpoint:** `GET /api/v1/admin/reports/financial`

**Authentication:** Admin JWT

**Permission:** `reports.financial`

**Query Parameters:** `from` (required), `to` (required), `vendor_id`, `compare_previous`, `nocache`.

**Notes:** Callers with `reports.financial` may pass `nocache=1` to bypass the Redis cache.

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "financial report retrieved",
  "data": {
    "gmv": 450000000,
    "platform_revenue": {
      "commission_fees": 22500000,
      "payment_fees": 900000,
      "promotion_costs": 4500000
    },
    "payouts": {
      "pending": { "count": 12, "amount": 8000000 },
      "completed": { "count": 85, "amount": 95000000 }
    },
    "refunds": { "total_amount": 5000000, "count": 8 },
    "net_revenue": 13000000
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 36. Vendor Report

**Endpoint:** `GET /api/v1/admin/reports/vendors`

**Authentication:** Admin JWT

**Permission:** `reports.view`

**Query Parameters:**

| Param | Type   | Required | Description                  |
| ----- | ------ | -------- | ---------------------------- |
| from  | string | Yes      | Start date (RFC3339)         |
| to    | string | Yes      | End date (RFC3339)           |
| page  | int    | No       | Page number (default 1)      |
| limit | int    | No       | Items per page (default 20)  |
| sort  | string | No       | Sort field                   |
| order | string | No       | asc or desc                  |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "vendor report retrieved",
  "data": {
    "data": [
      {
        "vendor_id": "vendor-uuid",
        "name": "Toko Elektronik Jaya",
        "total_sales": 300000000,
        "order_count": 200,
        "cancellation_rate": 0.05,
        "return_rate": 0.02,
        "avg_rating": 4.8,
        "avg_response_time_hours": 0.0,
        "avg_fulfillment_time_hours": 24.5,
        "commission_earned": 15000000,
        "total_payouts": 12000000,
        "current_balance": 3000000
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 80,
      "total_pages": 4
    }
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 37. Customer Report

**Endpoint:** `GET /api/v1/admin/reports/customers`

**Authentication:** Admin JWT

**Permission:** `reports.view`

**Query Parameters:**

| Param | Type   | Required | Description          |
| ----- | ------ | -------- | -------------------- |
| from  | string | Yes      | Start date (RFC3339) |
| to    | string | Yes      | End date (RFC3339)   |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "customer report retrieved",
  "data": {
    "new_registrations_series": [
      { "date": "2026-04-01", "count": 15 }
    ],
    "active_users": {
      "dau": 420,
      "wau": 420,
      "mau": 1850
    },
    "segments": [
      { "name": "new",       "count": 200, "revenue_share": 0.12 },
      { "name": "returning", "count": 900, "revenue_share": 0.65 },
      { "name": "vip",       "count": 50,  "revenue_share": 0.23 }
    ],
    "repeat_purchase_rate": 0.62,
    "clv_avg": 750000,
    "cohort_retention": {
      "2026-01": [1.0, 0.65, 0.48, 0.35]
    },
    "acquisition_channels": [
      { "channel": "organic", "count": 600 },
      { "channel": "referral", "count": 200 }
    ]
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Notes:** `dau` and `wau` both use a 7-day last-login window as a proxy; true single-day granularity is not tracked.

---

### 38. Promotion Report

**Endpoint:** `GET /api/v1/admin/reports/promotions`

**Authentication:** Admin JWT

**Permission:** `reports.view`

**Query Parameters:**

| Param | Type   | Required | Description          |
| ----- | ------ | -------- | -------------------- |
| from  | string | Yes      | Start date (RFC3339) |
| to    | string | Yes      | End date (RFC3339)   |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "promotion report retrieved",
  "data": {
    "coupons": [
      {
        "coupon_id": "coupon-uuid",
        "code": "SUMMER10",
        "name": "Summer 10% Off",
        "redemptions": 85,
        "discount_total": 4250000,
        "attributed_revenue": 42500000,
        "roi_pct": 900.0
      }
    ]
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Notes:** `roi_pct` = `(attributed_revenue - discount_total) / discount_total * 100`. Returns `0.0` when `discount_total` is zero.

---

### 39. Export Report

**Endpoint:** `GET /api/v1/admin/reports/export`

**Authentication:** Admin JWT

**Permission:** `reports.view` (plus `reports.financial` for `type=financial`)

**Query Parameters:**

| Param       | Type   | Required | Description                                                         |
| ----------- | ------ | -------- | ------------------------------------------------------------------- |
| type        | string | Yes      | sales / orders / financial / vendors / customers / promotions       |
| format      | string | Yes      | csv or xlsx                                                         |
| from        | string | Yes      | Start date (RFC3339)                                                |
| to          | string | Yes      | End date (RFC3339)                                                  |
| granularity | string | No       | day / week / month                                                  |
| vendor_id   | string | No       | Filter by vendor                                                    |
| product_ids | string | No       | Comma-separated product UUIDs                                       |
| page        | int    | No       | Passed through to underlying report                                 |
| limit       | int    | No       | Passed through to underlying report                                 |
| sort        | string | No       | Passed through to underlying report                                 |
| order       | string | No       | asc or desc                                                         |

**Success Response:** Binary file stream.

- Content-Type: `text/csv` or `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`
- Content-Disposition: `attachment; filename="report-<type>-<from>-<to>.<format>"`

**Error Responses:**

| Code               | HTTP | Description                                    |
| ------------------ | ---- | ---------------------------------------------- |
| `VALIDATION_ERROR` | 400  | Invalid type, format, or missing from/to       |
| `FORBIDDEN`        | 403  | financial export requires reports.financial     |
| `UPSTREAM_ERROR`   | 502  | Failed to generate export data                 |

---

## Admin User Management Endpoints

All endpoints in this group require **both**:
- Admin JWT
- `RequireRole("super_admin")` middleware

### 40. List Admin Users

**Endpoint:** `GET /api/v1/admin/admin-users`

**Permission:** `admin_users.view`

**Query Parameters:**

| Param     | Type   | Description                     |
| --------- | ------ | ------------------------------- |
| role_id   | UUID   | Filter by role UUID             |
| is_active | bool   | Filter by active status         |
| search    | string | Search by name or email         |
| page      | int    | Page number (default 1)         |
| limit     | int    | Items per page (default 20, max 100) |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "admin users retrieved",
  "data": {
    "data": [
      {
        "id": "admin-uuid",
        "email": "moderator@iqmalrpedia.com",
        "name": "Content Moderator",
        "is_active": true,
        "role_id": "00000000-0000-0000-0000-000000000003",
        "role_name": "moderator",
        "last_login_at": "2026-04-07T09:30:00Z",
        "created_at": "2025-08-01T00:00:00Z"
      }
    ],
    "total": 8,
    "page": 1,
    "limit": 20
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

### 41. Create Admin User

**Endpoint:** `POST /api/v1/admin/admin-users`

**Permission:** `admin_users.create`

**Request Body:**

```json
{
  "email": "newmod@iqmalrpedia.com",
  "password": "SecurePass1!",
  "name": "New Moderator",
  "role_id": "00000000-0000-0000-0000-000000000003"
}
```

| Field    | Type   | Required | Validation                                |
| -------- | ------ | -------- | ----------------------------------------- |
| email    | string | Yes      | valid email                               |
| password | string | Yes      | must pass strength policy (letter, digit, symbol) |
| name     | string | Yes      | non-empty                                 |
| role_id  | UUID   | Yes      | must exist in admin_roles                 |

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "admin user created",
  "data": {
    "id": "new-admin-uuid",
    "email": "newmod@iqmalrpedia.com",
    "name": "New Moderator",
    "is_active": true,
    "role_id": "00000000-0000-0000-0000-000000000003",
    "role_name": "moderator",
    "last_login_at": null,
    "created_at": "2026-04-08T10:00:00Z"
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Error Responses:**

| Code               | HTTP | Description                      |
| ------------------ | ---- | -------------------------------- |
| `VALIDATION_ERROR` | 400  | Weak password or role not found  |

---

### 42. Get Admin User

**Endpoint:** `GET /api/v1/admin/admin-users/:id`

**Permission:** `admin_users.view`

**Success Response (200 OK):** Single `AdminUserResponse` object (same shape as list item).

**Error Responses:**

| Code        | HTTP | Description            |
| ----------- | ---- | ---------------------- |
| `NOT_FOUND` | 404  | Admin user not found   |

---

### 43. Update Admin User

**Endpoint:** `PUT /api/v1/admin/admin-users/:id`

**Permission:** `admin_users.update`

**Request Body:** At least one field required.

```json
{
  "name": "Senior Moderator",
  "role_id": "00000000-0000-0000-0000-000000000002"
}
```

| Field   | Type   | Required | Description             |
| ------- | ------ | -------- | ----------------------- |
| name    | string | No       | New display name        |
| role_id | UUID   | No       | New role assignment     |

**Success Response (200 OK):** Updated `AdminUserResponse` object.

**Error Responses:**

| Code               | HTTP | Description          |
| ------------------ | ---- | -------------------- |
| `VALIDATION_ERROR` | 400  | Role not found       |
| `NOT_FOUND`        | 404  | Admin user not found |

---

### 44. Reset Admin User Password

**Endpoint:** `POST /api/v1/admin/admin-users/:id/reset-password`

**Permission:** `admin_users.update`

**Request Body:** None

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "password reset initiated; temporary password will be delivered via notification-service",
  "data": {
    "message": "password reset initiated; temporary password will be delivered via notification-service"
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

**Notes:** The temporary password is NOT returned in the response. It will be delivered out-of-band once notification-service integration is complete.

**Error Responses:**

| Code        | HTTP | Description            |
| ----------- | ---- | ---------------------- |
| `NOT_FOUND` | 404  | Admin user not found   |

---

### 45. Deactivate Admin User

**Endpoint:** `POST /api/v1/admin/admin-users/:id/deactivate`

**Permission:** `admin_users.update`

**Request Body:** None

**Success Response (200 OK):** `data: null`

**Error Responses:**

| Code        | HTTP | Description            |
| ----------- | ---- | ---------------------- |
| `NOT_FOUND` | 404  | Admin user not found   |

---

### 46. Get Admin User Audit Log

**Endpoint:** `GET /api/v1/admin/admin-users/:id/audit-log`

**Permission:** `admin_users.view`

**Query Parameters:**

| Param  | Type     | Description                                  |
| ------ | -------- | -------------------------------------------- |
| from   | datetime | Start datetime filter (RFC3339)              |
| to     | datetime | End datetime filter (RFC3339)                |
| action | string   | Filter by action string                      |
| page   | int      | Page number (default 1)                      |
| limit  | int      | Items per page (default 20, max 100)         |

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "audit log retrieved",
  "data": {
    "data": [
      {
        "id": "log-uuid",
        "admin_id": "admin-uuid",
        "action": "vendor.approve",
        "resource_type": "vendor",
        "resource_id": "vendor-uuid",
        "payload": { "notes": "Documents verified" },
        "ip": "203.0.113.45",
        "created_at": "2026-04-07T09:31:00Z"
      }
    ],
    "total": 42,
    "page": 1,
    "limit": 20
  },
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

## Role Management Endpoints

### 47. List Roles

**Endpoint:** `GET /api/v1/admin/roles`

**Authentication:** Admin JWT

**Permission:** `admin_users.view`

**Additional Middleware:** `RequireRole("super_admin")`

**Request Body:** None

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "roles retrieved",
  "data": [
    {
      "id": "00000000-0000-0000-0000-000000000001",
      "name": "super_admin",
      "permissions": ["*"],
      "description": "Full system access",
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T00:00:00Z",
      "deleted_at": null
    },
    {
      "id": "00000000-0000-0000-0000-000000000002",
      "name": "admin",
      "permissions": ["users.*","vendors.*","products.*","orders.*","promotions.*","reports.view","settings.view","dashboard.view","orders.refund","disputes.view","disputes.resolve","reports.financial"],
      "description": "General administrator",
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T00:00:00Z",
      "deleted_at": null
    }
  ],
  "meta": { "request_id": "uuid-v7", "timestamp": "2026-04-08T10:00:00Z" }
}
```

---

## Permission Reference

| Permission          | Granted to (built-in roles)               |
| ------------------- | ----------------------------------------- |
| `*`                 | super_admin                               |
| `dashboard.view`    | admin, moderator, finance, support        |
| `users.view`        | admin, support                            |
| `users.update`      | admin                                     |
| `users.ban`         | admin                                     |
| `vendors.view`      | admin, moderator                          |
| `vendors.verify`    | admin, moderator                          |
| `vendors.suspend`   | admin                                     |
| `vendors.update`    | admin                                     |
| `products.view`     | admin, moderator                          |
| `products.moderate` | admin, moderator                          |
| `products.update`   | admin                                     |
| `orders.view`       | admin, finance, support                   |
| `orders.update`     | admin, support                            |
| `orders.refund`     | admin, finance                            |
| `disputes.view`     | admin, support                            |
| `disputes.resolve`  | admin, support                            |
| `reports.view`      | admin, finance                            |
| `reports.financial` | admin, finance                            |
| `admin_users.view`  | super_admin                               |
| `admin_users.create`| super_admin                               |
| `admin_users.update`| super_admin                               |

Permissions are evaluated with wildcard support: `*` grants everything; `orders.*` grants any `orders.` prefixed permission.

---

## Error Code Reference

| Code                   | HTTP | Description                                    |
| ---------------------- | ---- | ---------------------------------------------- |
| `VALIDATION_ERROR`     | 400  | Request body or query param failed validation  |
| `UNSUPPORTED_FILTER`   | 400  | Unsupported filter combination (e.g. category_id on sales report) |
| `INVALID_CREDENTIALS`  | 401  | Wrong email or password                        |
| `UNAUTHORIZED`         | 401  | Missing or invalid admin JWT                   |
| `ADMIN_INACTIVE`       | 403  | Admin account is deactivated                   |
| `FORBIDDEN`            | 403  | Insufficient permissions or role               |
| `NOT_FOUND`            | 404  | Resource not found                             |
| `VENDOR_STATE_CONFLICT`| 409  | Vendor not in expected state for operation     |
| `ORDER_STATE_CONFLICT` | 409  | Order not in valid state for transition        |
| `INTERNAL_ERROR`       | 500  | Unhandled internal error                       |
| `UPSTREAM_ERROR`       | 502  | Upstream service call failed                   |

---

**Document Version:** 1.0.0
**Last Updated:** 2026-04-08
**Service Port:** 8090
**Database:** admin_db
**Previous:** [12-migrations-guide.md](./12-migrations-guide.md)
