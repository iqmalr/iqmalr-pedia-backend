# IqmalrPedia - Notification Service API Contract

## 📋 Service Information

| Property | Value |
|----------|-------|
| Service Name | Notification Service |
| Port | 8011 |
| Base URL | `/api/v1/notifications` |
| Description | In-app notifications, push notifications, email, SMS |

---

## 📡 Endpoints

### 1. Get User Notifications

Daftar notifikasi user.

**Endpoint:** `GET /notifications`

**Authentication:** Required

**Query Parameters:**
| Param | Type | Description |
|-------|------|-------------|
| page | int | Page number |
| limit | int | Items per page (default: 20, max: 100) |
| is_read | bool | Filter by read status |
| type | string | Filter by notification type |
| sort | string | Sort field (created_at, priority) |
| order | string | Sort order (asc, desc) |

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Notifications retrieved successfully",
  "data": {
    "notifications": [
      {
        "id": "notif-001",
        "type": "order.shipped",
        "title": "Pesanan Sedang Dikirim",
        "message": "Pesanan #ORD-20250118-0001 sedang dalam perjalanan via JNE Reguler. No. Resi: JNE123456789",
        "data": {
          "order_id": "order-id",
          "order_number": "ORD-20250118-0001",
          "tracking_number": "JNE123456789",
          "courier": "JNE Reguler"
        },
        "action_url": "/orders/order-id",
        "image_url": "https://cdn.iqmalrpedia.com/notifications/shipping.png",
        "priority": "normal",
        "is_read": false,
        "read_at": null,
        "created_at": "2025-01-18T14:00:00Z"
      },
      {
        "id": "notif-002",
        "type": "payment.success",
        "title": "Pembayaran Berhasil",
        "message": "Pembayaran Rp27.500.000 untuk pesanan #ORD-20250118-0001 telah berhasil.",
        "data": {
          "order_id": "order-id",
          "order_number": "ORD-20250118-0001",
          "amount": 27500000
        },
        "action_url": "/orders/order-id",
        "priority": "high",
        "is_read": true,
        "read_at": "2025-01-18T12:00:00Z",
        "created_at": "2025-01-18T11:00:00Z"
      },
      {
        "id": "notif-003",
        "type": "promotion.new",
        "title": "Flash Sale Weekend!",
        "message": "Diskon hingga 50% untuk produk pilihan. Berlaku hingga Minggu malam!",
        "data": {
          "promotion_id": "promo-id",
          "promotion_slug": "flash-sale-weekend"
        },
        "action_url": "/promotions/flash-sale-weekend",
        "image_url": "https://cdn.iqmalrpedia.com/promos/flash-sale-thumb.jpg",
        "priority": "normal",
        "is_read": false,
        "created_at": "2025-01-18T10:00:00Z"
      }
    ],
    "pagination": {
      "total": 25,
      "page": 1,
      "limit": 20,
      "total_pages": 2
    },
    "unread_count": 5
  }
}
```

---

### 2. Get Notification by ID

Detail notifikasi.

**Endpoint:** `GET /notifications/:id`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Notification retrieved successfully",
  "data": {
    "id": "notif-001",
    "user_id": "user-id",
    "type": "order.shipped",
    "category": "shipping",
    "title": "Pesanan Sedang Dikirim",
    "message": "Pesanan #ORD-20250118-0001 sedang dalam perjalanan via JNE Reguler. No. Resi: JNE123456789",
    "data": {
      "order_id": "order-id",
      "order_number": "ORD-20250118-0001",
      "tracking_number": "JNE123456789",
      "courier": "JNE Reguler",
      "estimated_delivery": "2025-01-21"
    },
    "action_url": "/orders/order-id",
    "action_text": "Lacak Pesanan",
    "image_url": "https://cdn.iqmalrpedia.com/notifications/shipping.png",
    "priority": "normal",
    "channel": "in_app",
    "is_read": false,
    "read_at": null,
    "sent_at": "2025-01-18T14:00:00Z",
    "status": "delivered",
    "template_id": "tpl-shipping-001",
    "created_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 3. Mark Notification as Read

Tandai notifikasi sebagai sudah dibaca.

**Endpoint:** `PUT /notifications/:id/read`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Notification marked as read",
  "data": {
    "id": "notif-001",
    "is_read": true,
    "read_at": "2025-01-18T15:00:00Z",
    "unread_count": 4
  }
}
```

---

### 4. Mark All Notifications as Read

Tandai semua notifikasi sebagai sudah dibaca.

**Endpoint:** `PUT /notifications/read-all`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "All notifications marked as read",
  "data": {
    "updated_count": 5,
    "unread_count": 0
  }
}
```

---

### 5. Delete Notification

Hapus notifikasi.

**Endpoint:** `DELETE /notifications/:id`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Notification deleted successfully"
}
```

---

### 6. Get Unread Count

Jumlah notifikasi belum dibaca.

**Endpoint:** `GET /notifications/unread-count`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Unread count retrieved successfully",
  "data": {
    "total": 5,
    "by_priority": {
      "urgent": 0,
      "high": 1,
      "normal": 4,
      "low": 0
    },
    "by_type": {
      "order": 2,
      "payment": 1,
      "shipping": 1,
      "promotion": 1
    }
  }
}
```

---

### 7. Get Notification Preferences

Preferensi notifikasi user.

**Endpoint:** `GET /notifications/preferences`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Notification preferences retrieved successfully",
  "data": {
    "id": "pref-001",
    "user_id": "user-id",
    "preferences": {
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
      "system": {
        "in_app": true,
        "email": true,
        "push": true,
        "sms": false
      }
    },
    "quiet_hours": {
      "enabled": true,
      "start": "22:00:00",
      "end": "07:00:00",
      "timezone": "Asia/Jakarta"
    },
    "language": "id",
    "updated_at": "2025-01-18T10:00:00Z"
  }
}
```

---

### 8. Update Notification Preferences

Update preferensi notifikasi.

**Endpoint:** `PUT /notifications/preferences`

**Authentication:** Required

**Request Body:**
```json
{
  "preferences": {
    "order_updates": {
      "in_app": true,
      "email": true,
      "push": true,
      "sms": false
    },
    "promotions": {
      "in_app": false,
      "email": false,
      "push": false,
      "sms": false
    }
  },
  "quiet_hours": {
    "enabled": true,
    "start": "23:00:00",
    "end": "06:00:00",
    "timezone": "Asia/Jakarta"
  }
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Notification preferences updated successfully",
  "data": {
    "updated_at": "2025-01-18T15:00:00Z"
  }
}
```

---

## 📱 Device Token Endpoints

### 9. Register Device Token

Registrasi device token untuk push notification.

**Endpoint:** `POST /notifications/devices`

**Authentication:** Required

**Request Body:**
```json
{
  "token": "fCM_token_string_here",
  "platform": "android",
  "device_name": "Samsung Galaxy S23",
  "device_id": "device-unique-id",
  "device_model": "SM-S911B",
  "app_version": "1.0.0",
  "os_version": "14"
}
```

**Success Response (201 Created):**
```json
{
  "success": true,
  "message": "Device registered successfully",
  "data": {
    "id": "device-001",
    "platform": "android",
    "device_name": "Samsung Galaxy S23",
    "is_active": true,
    "registered_at": "2025-01-18T14:00:00Z"
  }
}
```

---

### 10. List User Devices

Daftar device user.

**Endpoint:** `GET /notifications/devices`

**Authentication:** Required

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Devices retrieved successfully",
  "data": {
    "devices": [
      {
        "id": "device-001",
        "platform": "android",
        "device_name": "Samsung Galaxy S23",
        "device_model": "SM-S911B",
        "app_version": "1.0.0",
        "os_version": "14",
        "is_active": true,
        "last_used_at": "2025-01-18T14:00:00Z",
        "registered_at": "2025-01-01T10:00:00Z"
      },
      {
        "id": "device-002",
        "platform": "web",
        "device_name": "Chrome on Windows",
        "is_active": true,
        "last_used_at": "2025-01-18T12:00:00Z"
      }
    ],
    "total": 2
  }
}
```

---

### 11. Update Device Status

Update status device (active/inactive).

**Endpoint:** `PUT /notifications/devices/:id`

**Authentication:** Required

**Request Body:**
```json
{
  "is_active": false
}
```

---

### 12. Unregister Device

Hapus device token.

**Endpoint:** `DELETE /notifications/devices/:id`

**Authentication:** Required

---

## 📧 Email Log Endpoints (Admin)

### 13. Get Email Logs

Log email (admin only).

**Endpoint:** `GET /notifications/email-logs`

**Authentication:** Required (Admin)

**Query Parameters:**
| Param | Type | Description |
|-------|------|-------------|
| page | int | Page number |
| limit | int | Items per page |
| email | string | Filter by email |
| status | string | Filter by status |
| start_date | date | Filter start date |
| end_date | date | Filter end date |

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Email logs retrieved successfully",
  "data": {
    "logs": [
      {
        "id": "email-001",
        "notification_id": "notif-001",
        "user_id": "user-id",
        "email": "user@example.com",
        "subject": "Pesanan #ORD-20250118-0001 Sedang Dikirim",
        "status": "delivered",
        "provider": "sendgrid",
        "provider_message_id": "sg-msg-id-123",
        "sent_at": "2025-01-18T14:00:00Z",
        "delivered_at": "2025-01-18T14:00:05Z",
        "opened_at": "2025-01-18T15:30:00Z",
        "open_count": 2,
        "click_count": 1,
        "created_at": "2025-01-18T14:00:00Z"
      }
    ],
    "pagination": {...}
  }
}
```

---

## 📊 Notification Types

### Order Notifications
| Type | Category | Description |
|------|----------|-------------|
| `order.created` | order | Order berhasil dibuat |
| `order.confirmed` | order | Order dikonfirmasi |
| `order.shipped` | shipping | Order sedang dikirim |
| `order.delivered` | shipping | Order telah sampai |
| `order.cancelled` | order | Order dibatalkan |

### Payment Notifications
| Type | Category | Description |
|------|----------|-------------|
| `payment.pending` | payment | Menunggu pembayaran |
| `payment.success` | payment | Pembayaran berhasil |
| `payment.failed` | payment | Pembayaran gagal |
| `payment.refunded` | payment | Refund diproses |

### Promotion Notifications
| Type | Category | Description |
|------|----------|-------------|
| `promotion.new` | promotion | Promo baru tersedia |
| `promotion.ending` | promotion | Promo akan berakhir |
| `flash_sale.starting` | promotion | Flash sale dimulai |

### Review Notifications
| Type | Category | Description |
|------|----------|-------------|
| `review.request` | review | Minta review produk |
| `review.replied` | review | Vendor membalas review |

### System Notifications
| Type | Category | Description |
|------|----------|-------------|
| `system.maintenance` | system | Maintenance scheduled |
| `system.announcement` | system | Pengumuman sistem |
| `account.verify` | account | Verifikasi email |
| `account.password_reset` | account | Reset password |

### Vendor Notifications
| Type | Category | Description |
|------|----------|-------------|
| `vendor.approved` | vendor | Vendor disetujui |
| `vendor.rejected` | vendor | Vendor ditolak |
| `vendor.new_order` | vendor | Pesanan baru masuk |
| `vendor.withdrawal` | vendor | Status penarikan dana |

---

## 📊 Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `NOTIFICATION_NOT_FOUND` | 404 | Notification not found |
| `DEVICE_NOT_FOUND` | 404 | Device not found |
| `INVALID_DEVICE_TOKEN` | 400 | Invalid device token |
| `DEVICE_LIMIT_EXCEEDED` | 400 | Maximum devices per user exceeded |
| `PREFERENCE_NOT_FOUND` | 404 | Notification preferences not found |

---

## 🔔 Push Notification Payload

### FCM Payload Structure
```json
{
  "message": {
    "token": "fCM_token_string",
    "notification": {
      "title": "Pesanan Sedang Dikirim",
      "body": "Pesanan #ORD-20250118-0001 sedang dalam perjalanan...",
      "image": "https://cdn.iqmalrpedia.com/notifications/shipping.png"
    },
    "data": {
      "type": "order.shipped",
      "order_id": "order-id",
      "order_number": "ORD-20250118-0001",
      "action_url": "/orders/order-id",
      "click_action": "FLUTTER_NOTIFICATION_CLICK"
    },
    "android": {
      "notification": {
        "channel_id": "order_updates",
        "priority": "high",
        "sound": "default"
      }
    },
    "apns": {
      "payload": {
        "aps": {
          "sound": "default",
          "badge": 5
        }
      }
    }
  }
}
```

---

## 📱 Notification Channel Configuration

### Android Channels
| Channel ID | Name | Priority | Sound |
|------------|------|----------|-------|
| `order_updates` | Pesanan | High | default |
| `payment_updates` | Pembayaran | High | default |
| `shipping_updates` | Pengiriman | High | default |
| `promotions` | Promo | Normal | default |
| `reviews` | Review | Normal | silent |
| `system` | Sistem | High | default |

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Previous:** [09-media-service-api.md](./09-media-service-api.md)
