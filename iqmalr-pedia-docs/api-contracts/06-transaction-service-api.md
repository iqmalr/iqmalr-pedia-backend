# IqmalrPedia - Transaction Service API Contract

## Service Information


| Property     | Value                                                      |
| ------------ | ---------------------------------------------------------- |
| Service Name | Transaction Service                                        |
| Port         | 8087                                                       |
| Base URL     | `/api/v1/cart`, `/api/v1/orders`, `/api/v1/payments`       |
| Description  | Shopping cart, orders, payments, transactions, withdrawals |


---

## 🛒 Cart Endpoints

### 1. Get Cart

Mendapatkan keranjang user.

**Endpoint:** `GET /cart`

**Authentication:** Required (atau Session ID untuk guest)

**Headers:**

```
Authorization: Bearer <token>
X-Session-ID: <session-id>  (untuk guest user)
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Cart retrieved successfully",
  "data": {
    "id": "cart-001",
    "user_id": "user-id",
    "session_id": null,
    "items": [
      {
        "id": "cart-item-001",
        "product_id": "product-id",
        "variant_id": "variant-id",
        "quantity": 2,
        "price": 15000000,
        "subtotal": 30000000,
        "product": {
          "id": "product-id",
          "name": "Laptop ASUS ROG Strix G15",
          "slug": "laptop-asus-rog-strix-g15",
          "price": 15000000,
          "stock": 25,
          "is_available": true,
          "primary_image": {
            "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg"
          },
          "vendor": {
            "id": "vendor-id",
            "name": "Toko Elektronik Jaya",
            "slug": "toko-elektronik-jaya"
          }
        },
        "variant": {
          "id": "variant-id",
          "name": "RAM 32GB",
          "price": 17500000
        },
        "stock_status": "in_stock",
        "added_at": "2025-01-18T10:00:00Z",
        "updated_at": "2025-01-18T12:00:00Z"
      }
    ],
    "item_count": 2,
    "total_quantity": 3,
    "subtotal": 45000000,
    "discount_amount": 0,
    "shipping_cost": 0,
    "tax_amount": 0,
    "grand_total": 45000000,
    "applied_coupon": null,
    "expires_at": "2025-01-25T10:00:00Z",
    "created_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 2. Add Item to Cart

Tambah item ke keranjang.

**Endpoint:** `POST /cart/items`

**Authentication:** Required (atau Session ID)

**Request Body:**

```json
{
  "product_id": "product-id",
  "variant_id": "variant-id",
  "quantity": 1
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Item added to cart",
  "data": {
    "id": "cart-item-002",
    "product_id": "product-id",
    "quantity": 1,
    "price": 15000000,
    "subtotal": 15000000,
    "product": {
      "name": "Laptop ASUS ROG Strix G15",
      "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg"
    },
    "cart_summary": {
      "item_count": 3,
      "subtotal": 60000000
    }
  }
}
```

**Error Response (400 Bad Request - Stock Issue):**

```json
{
  "success": false,
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "message": "Not enough stock available",
    "details": {
      "requested_quantity": 5,
      "available_stock": 3,
      "product_name": "Laptop ASUS ROG Strix G15"
    }
  }
}
```

---

### 3. Update Cart Item

Update quantity item di keranjang.

**Endpoint:** `PUT /cart/items/:id`

**Authentication:** Required

**Request Body:**

```json
{
  "quantity": 3
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Cart item updated",
  "data": {
    "id": "cart-item-001",
    "quantity": 3,
    "subtotal": 45000000,
    "cart_summary": {
      "item_count": 3,
      "subtotal": 75000000
    }
  }
}
```

---

### 4. Remove Cart Item

Hapus item dari keranjang.

**Endpoint:** `DELETE /cart/items/:id`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Item removed from cart",
  "data": {
    "cart_summary": {
      "item_count": 2,
      "subtotal": 45000000
    }
  }
}
```

---

### 5. Clear Cart

Kosongkan keranjang.

**Endpoint:** `DELETE /cart`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Cart cleared successfully"
}
```

---

### 6. Apply Coupon

Terapkan kupon ke keranjang.

**Endpoint:** `POST /cart/coupon`

**Authentication:** Required

**Request Body:**

```json
{
  "code": "DISKON10"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Coupon applied successfully",
  "data": {
    "coupon": {
      "code": "DISKON10",
      "name": "Diskon 10%",
      "discount_type": "percentage",
      "discount_value": 10,
      "min_purchase": 100000,
      "max_discount": 50000
    },
    "discount_amount": 4500000,
    "cart_summary": {
      "subtotal": 45000000,
      "discount_amount": 4500000,
      "grand_total": 40500000
    }
  }
}
```

---

### 7. Remove Coupon

Hapus kupon dari keranjang.

**Endpoint:** `DELETE /cart/coupon`

**Authentication:** Required

---

### 8. Merge Guest Cart

Gabungkan keranjang guest ke user setelah login.

**Endpoint:** `POST /cart/merge`

**Authentication:** Required

**Request Body:**

```json
{
  "session_id": "guest-session-id"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Cart merged successfully",
  "data": {
    "merged_items": 3,
    "skipped_items": 1,
    "cart_summary": {
      "item_count": 5,
      "subtotal": 75000000
    }
  }
}
```

---

### 9. Validate Cart

Validasi keranjang sebelum checkout.

**Endpoint:** `POST /cart/validate`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Cart validated successfully",
  "data": {
    "valid": true,
    "items": [
      {
        "cart_item_id": "cart-item-001",
        "product_id": "product-id",
        "product_name": "Laptop ASUS ROG Strix G15",
        "requested_quantity": 2,
        "available_stock": 25,
        "status": "available",
        "price_changed": false,
        "current_price": 15000000,
        "cart_price": 15000000
      }
    ],
    "removed_items": [],
    "warnings": []
  }
}
```

**Error Response (200 OK - With Issues):**

```json
{
  "success": true,
  "message": "Cart has issues",
  "data": {
    "valid": false,
    "items": [
      {
        "cart_item_id": "cart-item-002",
        "product_id": "product-id-2",
        "product_name": "Mouse Gaming",
        "requested_quantity": 3,
        "available_stock": 1,
        "status": "insufficient_stock"
      }
    ],
    "removed_items": [
      {
        "cart_item_id": "cart-item-003",
        "product_name": "Keyboard Mechanical",
        "reason": "Product unavailable"
      }
    ],
    "warnings": [
      {
        "type": "price_change",
        "message": "Harga Laptop ASUS berubah dari Rp14.000.000 menjadi Rp15.000.000"
      }
    ]
  }
}
```

---

## Order Endpoints

### 10. Create Order

Buat pesanan baru.

**Endpoint:** `POST /orders`

**Authentication:** Required

**Request Body:**

```json
{
  "shipping_address_id": "address-id",
  "shipping_address": {
    "recipient_name": "John Doe",
    "phone": "+6281234567890",
    "address_line1": "Jl. Sudirman No. 123",
    "address_line2": "Apt 4B",
    "city": "Jakarta Selatan",
    "state": "DKI Jakarta",
    "postal_code": "12345",
    "country": "Indonesia",
    "latitude": -6.2088,
    "longitude": 106.8456
  },
  "billing_address_id": "billing-address-id",
  "shipping_method_id": "shipping-method-id",
  "payment_method": "bank_transfer",
  "payment_gateway": "midtrans",
  "coupon_code": "DISKON10",
  "notes": "Tolong packing yang rapi ya",
  "items": [
    {
      "product_id": "product-id",
      "variant_id": "variant-id",
      "quantity": 2
    }
  ]
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Order created successfully",
  "data": {
    "id": "order-001",
    "order_number": "ORD-20250118-0001",
    "user_id": "user-id",
    "status": "pending_payment",
    "payment_status": "pending",
    "shipping_name": "John Doe",
    "shipping_phone": "+6281234567890",
    "shipping_address": {
      "address_line1": "Jl. Sudirman No. 123",
      "city": "Jakarta Selatan",
      "state": "DKI Jakarta",
      "postal_code": "12345"
    },
    "items": [
      {
        "id": "order-item-001",
        "product_id": "product-id",
        "product_name": "Laptop ASUS ROG Strix G15",
        "variant_id": "variant-id",
        "variant_name": "RAM 32GB",
        "sku": "ROG-G15-2024-32GB",
        "quantity": 2,
        "unit_price": 15000000,
        "subtotal": 30000000,
        "fulfillment_status": "pending"
      }
    ],
    "subtotal": 30000000,
    "shipping_cost": 50000,
    "tax_amount": 0,
    "discount_amount": 3000000,
    "total_amount": 27500000,
    "payment": {
      "id": "payment-001",
      "payment_method": "bank_transfer",
      "payment_gateway": "midtrans",
      "amount": 27500000,
      "status": "pending",
      "va_number": "8810012345678901",
      "va_bank": "BCA",
      "expired_at": "2025-01-19T10:00:00Z",
      "payment_instructions": [
        "Transfer ke nomor Virtual Account di atas",
        "Pastikan nominal transfer sesuai"
      ]
    },
    "created_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 11. Get Order by ID

Detail pesanan.

**Endpoint:** `GET /orders/:id`

**Authentication:** Required (Order owner or Admin)

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Order retrieved successfully",
  "data": {
    "id": "order-001",
    "order_number": "ORD-20250118-0001",
    "user_id": "user-id",
    "status": "processing",
    "payment_status": "paid",
    "shipping": {
      "recipient_name": "John Doe",
      "phone": "+6281234567890",
      "address_line1": "Jl. Sudirman No. 123",
      "address_line2": "Apt 4B",
      "city": "Jakarta Selatan",
      "state": "DKI Jakarta",
      "postal_code": "12345",
      "country": "Indonesia"
    },
    "billing": {
      "recipient_name": "John Doe",
      "address_line1": "Jl. Billing No. 456",
      "city": "Jakarta Pusat"
    },
    "items": [
      {
        "id": "order-item-001",
        "vendor_id": "vendor-id",
        "vendor": {
          "id": "vendor-id",
          "name": "Toko Elektronik Jaya",
          "slug": "toko-elektronik-jaya"
        },
        "product_id": "product-id",
        "product_name": "Laptop ASUS ROG Strix G15",
        "product_slug": "laptop-asus-rog-strix-g15",
        "variant_id": "variant-id",
        "variant_name": "RAM 32GB",
        "sku": "ROG-G15-2024-32GB",
        "quantity": 2,
        "unit_price": 15000000,
        "subtotal": 30000000,
        "fulfillment_status": "processing",
        "tracking_number": null,
        "shipped_at": null,
        "delivered_at": null,
        "product_image": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg"
      }
    ],
    "shipping_method": {
      "id": "sm-001",
      "name": "JNE Reguler",
      "carrier": "JNE",
      "estimated_days": "3-5 hari"
    },
    "subtotal": 30000000,
    "shipping_cost": 50000,
    "tax_amount": 0,
    "discount_amount": 3000000,
    "total_amount": 27500000,
    "coupon_code": "DISKON10",
    "notes": "Tolong packing yang rapi ya",
    "payments": [
      {
        "id": "payment-001",
        "payment_method": "bank_transfer",
        "payment_gateway": "midtrans",
        "amount": 27500000,
        "status": "paid",
        "paid_at": "2025-01-18T11:00:00Z",
        "va_number": "8810012345678901",
        "va_bank": "BCA"
      }
    ],
    "status_history": [
      {
        "status": "pending_payment",
        "notes": null,
        "created_at": "2025-01-18T10:00:00Z"
      },
      {
        "status": "processing",
        "notes": "Payment confirmed",
        "created_at": "2025-01-18T11:00:00Z"
      }
    ],
    "created_at": "2025-01-18T10:00:00Z",
    "updated_at": "2025-01-18T11:00:00Z"
  }
}
```

---

### 12. Get Order by Order Number

Detail pesanan berdasarkan nomor order.

**Endpoint:** `GET /orders/number/:orderNumber`

**Authentication:** Required

---

### 13. List Orders

Daftar pesanan user.

**Endpoint:** `GET /orders`

**Authentication:** Required

**Query Parameters:**


| Param          | Type   | Description              |
| -------------- | ------ | ------------------------ |
| page           | int    | Page number              |
| limit          | int    | Items per page           |
| status         | string | Filter by status         |
| payment_status | string | Filter by payment status |
| start_date     | date   | Filter start date        |
| end_date       | date   | Filter end date          |
| sort           | string | Sort field               |
| order          | string | Sort order               |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Orders retrieved successfully",
  "data": {
    "orders": [
      {
        "id": "order-001",
        "order_number": "ORD-20250118-0001",
        "status": "processing",
        "payment_status": "paid",
        "total_amount": 27500000,
        "item_count": 2,
        "items_preview": [
          {
            "product_name": "Laptop ASUS ROG Strix G15",
            "quantity": 2,
            "thumbnail": "https://cdn.iqmalrpedia.com/products/thumb/laptop-1.jpg"
          }
        ],
        "created_at": "2025-01-18T10:00:00Z"
      }
    ],
    "pagination": {
      "total": 10,
      "page": 1,
      "limit": 10,
      "total_pages": 1
    }
  }
}
```

---

### 14. Cancel Order

Batalkan pesanan.

**Endpoint:** `PUT /orders/:id/cancel`

**Authentication:** Required (Order owner)

**Request Body:**

```json
{
  "reason": "Changed my mind"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Order cancelled successfully",
  "data": {
    "id": "order-001",
    "status": "cancelled",
    "refund_status": "processing",
    "refund_amount": 27500000,
    "cancelled_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 15. Update Order Status (Admin/Vendor)

Update status pesanan.

**Endpoint:** `PUT /orders/:id/status`

**Authentication:** Required (Admin or Vendor)

**Request Body:**

```json
{
  "status": "shipped",
  "tracking_number": "JNE123456789",
  "notes": "Shipped via JNE Reguler"
}
```

---

### 16. Get Vendor Order Items

Daftar order items untuk vendor.

**Endpoint:** `GET /vendors/:id/order-items`

**Authentication:** Required (Vendor)

**Query Parameters:**


| Param              | Type   | Description                             |
| ------------------ | ------ | --------------------------------------- |
| page               | int    | Page number                             |
| limit              | int    | Items per page                          |
| fulfillment_status | string | pending, processing, shipped, delivered |
| start_date         | date   | Filter start date                       |
| end_date           | date   | Filter end date                         |


---

### 17. Update Order Item Fulfillment

Update status fulfillment item.

**Endpoint:** `PUT /orders/:orderId/items/:itemId/fulfillment`

**Authentication:** Required (Vendor)

**Request Body:**

```json
{
  "fulfillment_status": "shipped",
  "tracking_number": "JNE123456789",
  "shipping_carrier": "JNE",
  "shipped_at": "2025-01-18T14:00:00Z"
}
```

---

## Payment Endpoints

### 18. Get Payment Methods

Daftar metode pembayaran.

**Endpoint:** `GET /payments/methods`

**Authentication:** Optional

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Payment methods retrieved successfully",
  "data": {
    "methods": [
      {
        "code": "bank_transfer",
        "name": "Transfer Bank",
        "icon": "bank-transfer",
        "description": "Bayar via transfer bank",
        "is_active": true,
        "gateways": [
          {
            "code": "bca",
            "name": "BCA Virtual Account",
            "logo": "bca-logo.png",
            "fee": 0
          },
          {
            "code": "mandiri",
            "name": "Mandiri Virtual Account",
            "logo": "mandiri-logo.png",
            "fee": 0
          }
        ]
      },
      {
        "code": "e_wallet",
        "name": "E-Wallet",
        "icon": "ewallet",
        "description": "Bayar via e-wallet",
        "is_active": true,
        "gateways": [
          {
            "code": "gopay",
            "name": "GoPay",
            "logo": "gopay-logo.png",
            "fee": 0
          },
          {
            "code": "ovo",
            "name": "OVO",
            "logo": "ovo-logo.png",
            "fee": 0
          }
        ]
      },
      {
        "code": "credit_card",
        "name": "Kartu Kredit/Debit",
        "icon": "credit-card",
        "description": "Bayar via kartu kredit/debit",
        "is_active": true,
        "gateways": [
          {
            "code": "visa",
            "name": "Visa/Mastercard",
            "logo": "visa-mastercard.png",
            "fee": 2.9
          }
        ]
      }
    ]
  }
}
```

---

### 19. Process Payment

Proses pembayaran.

**Endpoint:** `POST /payments/process`

**Authentication:** Required

**Request Body:**

```json
{
  "order_id": "order-id",
  "payment_method": "bank_transfer",
  "payment_gateway": "bca"
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Payment initiated successfully",
  "data": {
    "id": "payment-001",
    "order_id": "order-id",
    "order_number": "ORD-20250118-0001",
    "payment_method": "bank_transfer",
    "payment_gateway": "midtrans",
    "amount": 27500000,
    "status": "pending",
    "va_number": "8810012345678901",
    "va_bank": "BCA",
    "expired_at": "2025-01-19T10:00:00Z",
    "payment_instructions": [
      "Transfer ke nomor Virtual Account: 8810012345678901",
      "Bank: BCA",
      "Nominal: Rp27.500.000",
      "Bayar sebelum: 19 Januari 2025, 10:00 WIB"
    ],
    "qr_string": null,
    "web_url": null,
    "created_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 20. Get Payment Status

Status pembayaran.

**Endpoint:** `GET /payments/:id`

**Authentication:** Required

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Payment status retrieved successfully",
  "data": {
    "id": "payment-001",
    "order_id": "order-id",
    "order_number": "ORD-20250118-0001",
    "amount": 27500000,
    "status": "paid",
    "payment_method": "bank_transfer",
    "va_number": "8810012345678901",
    "va_bank": "BCA",
    "paid_at": "2025-01-18T11:00:00Z",
    "transaction_id": "TXN-123456789",
    "created_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 21. Upload Payment Proof

Upload bukti pembayaran (untuk pembayaran manual).

**Endpoint:** `POST /payments/:id/proof`

**Authentication:** Required

**Request:** multipart/form-data


| Field | Type   | Required |
| ----- | ------ | -------- |
| file  | file   | Yes      |
| notes | string | No       |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Payment proof uploaded successfully",
  "data": {
    "payment_proof_url": "https://cdn.iqmalrpedia.com/payments/proof-001.jpg",
    "uploaded_at": "2025-01-18T11:00:00Z"
  }
}
```

---

## Transaction & Withdrawal Endpoints

### 22. Get Vendor Transactions

Daftar transaksi vendor.

**Endpoint:** `GET /vendors/:id/transactions`

**Authentication:** Required (Vendor)

**Query Parameters:**


| Param      | Type   | Description                          |
| ---------- | ------ | ------------------------------------ |
| page       | int    | Page number                          |
| limit      | int    | Items per page                       |
| type       | string | sale, refund, commission, withdrawal |
| status     | string | pending, completed, failed           |
| start_date | date   | Filter start date                    |
| end_date   | date   | Filter end date                      |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Transactions retrieved successfully",
  "data": {
    "transactions": [
      {
        "id": "trx-001",
        "vendor_id": "vendor-id",
        "order_item_id": "order-item-id",
        "order_item": {
          "order_id": "order-id",
          "order_number": "ORD-20250118-0001",
          "product_name": "Laptop ASUS ROG Strix G15"
        },
        "type": "sale",
        "amount": 30000000,
        "commission_rate": 5,
        "commission_amount": 1500000,
        "net_amount": 28500000,
        "status": "completed",
        "description": "Penjualan #ORD-20250118-0001",
        "created_at": "2025-01-18T11:00:00Z"
      }
    ],
    "pagination": {...}
  }
}
```

---

### 23. Get Transaction Summary

Ringkasan transaksi vendor.

**Endpoint:** `GET /vendors/:id/transactions/summary`

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Transaction summary retrieved successfully",
  "data": {
    "total_sales": 100000000,
    "total_refunds": 5000000,
    "total_commissions": 5000000,
    "total_withdrawals": 70000000,
    "net_earnings": 20000000,
    "pending_amount": 5000000,
    "available_balance": 15000000
  }
}
```

---

### 24. Create Withdrawal

Ajukan penarikan dana.

**Endpoint:** `POST /vendors/:id/withdrawals`

**Authentication:** Required (Vendor)

**Request Body:**

```json
{
  "bank_account_id": "bank-account-id",
  "amount": 10000000,
  "notes": "Withdrawal mingguan"
}
```

**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Withdrawal request created successfully",
  "data": {
    "id": "wdr-001",
    "vendor_id": "vendor-id",
    "bank_account": {
      "bank_name": "BCA",
      "account_number": "****7890",
      "account_holder": "PT Toko Elektronik Jaya"
    },
    "amount": 10000000,
    "admin_fee": 5000,
    "net_amount": 9995000,
    "status": "pending",
    "created_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 25. List Withdrawals

Daftar penarikan dana.

**Endpoint:** `GET /vendors/:id/withdrawals`

**Authentication:** Required (Vendor)

---

### 26. Process Withdrawal (Admin)

Proses penarikan dana.

**Endpoint:** `PUT /withdrawals/:id/process`

**Authentication:** Required (Admin)

**Request Body:**

```json
{
  "status": "completed",
  "transaction_reference": "REF-123456",
  "notes": "Transferred via BCA"
}
```

---

## Error Codes


| Code                              | HTTP Status | Description                |
| --------------------------------- | ----------- | -------------------------- |
| `CART_EMPTY`                      | 400         | Cart is empty              |
| `PRODUCT_UNAVAILABLE`             | 400         | Product not available      |
| `INSUFFICIENT_STOCK`              | 400         | Not enough stock           |
| `ORDER_NOT_FOUND`                 | 404         | Order not found            |
| `ORDER_CANNOT_CANCEL`             | 400         | Order cannot be cancelled  |
| `PAYMENT_FAILED`                  | 400         | Payment processing failed  |
| `PAYMENT_EXPIRED`                 | 400         | Payment has expired        |
| `COUPON_INVALID`                  | 400         | Invalid coupon code        |
| `COUPON_EXPIRED`                  | 400         | Coupon has expired         |
| `COUPON_LIMIT_REACHED`            | 400         | Coupon usage limit reached |
| `WITHDRAWAL_INSUFFICIENT_BALANCE` | 400         | Insufficient balance       |
| `WITHDRAWAL_MIN_AMOUNT`           | 400         | Below minimum withdrawal   |


---

## Order Status Flow

```
pending_payment → processing → shipped → delivered
       ↓              ↓           ↓
   cancelled      cancelled   cancelled
       ↓
   refunded
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Previous:** [05-search-service-api.md](./05-search-service-api.md)
**Next:** [07-shipping-service-api.md](./07-shipping-service-api.md)