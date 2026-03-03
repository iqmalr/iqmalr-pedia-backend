# API Contract: Notification Service

## Service Overview

| Attribute | Value |
|-----------|-------|
| Service Name | Notification Service |
| Base URL | `http://notification-service:3009/api/v1` |
| Version | 1.0.0 |
| Description | Manages notifications via email, push, SMS, and in-app channels |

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

## Endpoints

### 1. Send Notification (Internal)

**POST** `/notifications/send`

Send notification through one or multiple channels.

#### Request

```http
POST /notifications/send
Content-Type: application/json
Authorization: Bearer {service_token}
```

```json
{
  "userId": "usr_123456",
  "type": "ORDER_CONFIRMED",
  "channels": ["email", "push", "in_app"],
  "template": "order-confirmed",
  "data": {
    "orderNumber": "ORD-20240115123456",
    "customerName": "Ahmad Rizki",
    "totalAmount": 1500000,
    "items": [
      {
        "name": "Laptop ASUS ROG",
        "quantity": 1,
        "price": 1500000
      }
    ],
    "estimatedDelivery": "2024-01-18"
  },
  "priority": "high",
  "scheduledAt": null
}
```

#### Request Schema

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| userId | string | yes* | Target user ID (*or email/phone) |
| email | string | no | Target email (if no userId) |
| phone | string | no | Target phone (if no userId) |
| type | string | yes | Notification type identifier |
| channels | array | yes | Channels: email, push, sms, in_app |
| template | string | yes | Template identifier |
| data | object | yes | Template variables |
| priority | string | no | Priority: low, normal, high |
| scheduledAt | datetime | no | Schedule for later delivery |

#### Response

```json
{
  "success": true,
  "data": {
    "notificationId": "notif_abcdefgh123456",
    "userId": "usr_123456",
    "type": "ORDER_CONFIRMED",
    "channels": {
      "email": {
        "status": "SENT",
        "messageId": "msg_email_123",
        "sentAt": "2024-01-15T10:30:00Z"
      },
      "push": {
        "status": "SENT",
        "messageId": "msg_push_456",
        "sentAt": "2024-01-15T10:30:01Z"
      },
      "in_app": {
        "status": "DELIVERED",
        "notificationId": "inapp_789",
        "deliveredAt": "2024-01-15T10:30:02Z"
      }
    },
    "createdAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 2. Send Bulk Notifications

**POST** `/notifications/send-bulk`

Send notification to multiple users.

#### Request

```http
POST /notifications/send-bulk
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "userIds": ["usr_123", "usr_456", "usr_789"],
  "userSegment": null,
  "type": "PROMOTION",
  "channels": ["email", "push"],
  "template": "promo-announcement",
  "data": {
    "promoCode": "WEEKEND20",
    "discount": "20%",
    "validUntil": "2024-01-20"
  },
  "priority": "normal"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "bulkId": "bulk_abcdefgh123456",
    "totalRecipients": 3,
    "status": "PROCESSING",
    "summary": {
      "queued": 3,
      "sent": 0,
      "failed": 0
    },
    "createdAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 3. Get User Notifications (In-App)

**GET** `/notifications`

Get notifications for authenticated user.

#### Request

```http
GET /notifications?page=1&limit=20&type=ORDER&unreadOnly=false
Authorization: Bearer {token}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| page | integer | no | Page number (default: 1) |
| limit | integer | no | Items per page (default: 20) |
| type | string | no | Filter by notification type |
| unreadOnly | boolean | no | Only show unread (default: false) |
| startDate | date | no | Filter from date |
| endDate | date | no | Filter to date |

#### Response

```json
{
  "success": true,
  "data": {
    "notifications": [
      {
        "notificationId": "notif_abc123",
        "type": "ORDER_CONFIRMED",
        "title": "Pesanan Dikonfirmasi",
        "message": "Pesanan #ORD-20240115123456 telah dikonfirmasi",
        "data": {
          "orderId": "ord_123456789",
          "orderNumber": "ORD-20240115123456"
        },
        "actionUrl": "/orders/ord_123456789",
        "imageUrl": null,
        "isRead": false,
        "readAt": null,
        "createdAt": "2024-01-15T10:30:00Z"
      },
      {
        "notificationId": "notif_def456",
        "type": "PROMOTION",
        "title": "Promo Spesial!",
        "message": "Dapatkan diskon 20% dengan kode WEEKEND20",
        "data": {
          "promoCode": "WEEKEND20"
        },
        "actionUrl": "/promotions",
        "imageUrl": "https://storage.example.com/promo-banner.jpg",
        "isRead": true,
        "readAt": "2024-01-14T15:00:00Z",
        "createdAt": "2024-01-14T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "totalItems": 45,
      "totalPages": 3,
      "hasNextPage": true
    },
    "unreadCount": 12
  }
}
```

---

### 4. Mark Notification as Read

**PUT** `/notifications/{notificationId}/read`

Mark a notification as read.

#### Request

```http
PUT /notifications/notif_abc123/read
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "notificationId": "notif_abc123",
    "isRead": true,
    "readAt": "2024-01-15T11:00:00Z",
    "unreadCount": 11
  }
}
```

---

### 5. Mark All as Read

**PUT** `/notifications/read-all`

Mark all notifications as read for authenticated user.

#### Request

```http
PUT /notifications/read-all
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "updatedCount": 12,
    "unreadCount": 0
  }
}
```

---

### 6. Delete Notification

**DELETE** `/notifications/{notificationId}`

Delete a notification.

#### Request

```http
DELETE /notifications/notif_abc123
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "notificationId": "notif_abc123",
    "deleted": true
  }
}
```

---

### 7. Get Notification Preferences

**GET** `/notifications/preferences`

Get user's notification preferences.

#### Request

```http
GET /notifications/preferences
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "userId": "usr_123456",
    "preferences": {
      "email": {
        "enabled": true,
        "types": {
          "ORDER_UPDATES": true,
          "PROMOTIONS": true,
          "NEWSLETTER": false,
          "PRICE_ALERTS": true,
          "REVIEW_REMINDERS": true,
          "SHIPPING_UPDATES": true
        }
      },
      "push": {
        "enabled": true,
        "types": {
          "ORDER_UPDATES": true,
          "PROMOTIONS": true,
          "CHAT_MESSAGES": true,
          "FLASH_SALES": true,
          "SHIPPING_UPDATES": true
        }
      },
      "sms": {
        "enabled": false,
        "types": {
          "ORDER_UPDATES": false,
          "SHIPPING_UPDATES": false,
          "SECURITY_ALERTS": true
        }
      },
      "inApp": {
        "enabled": true,
        "types": {
          "ORDER_UPDATES": true,
          "PROMOTIONS": true,
          "SYSTEM": true,
          "SHIPPING_UPDATES": true
        }
      }
    },
    "quietHours": {
      "enabled": true,
      "start": "22:00",
      "end": "07:00",
      "timezone": "Asia/Jakarta"
    },
    "language": "id"
  }
}
```

---

### 8. Update Notification Preferences

**PUT** `/notifications/preferences`

Update user's notification preferences.

#### Request

```http
PUT /notifications/preferences
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "email": {
    "enabled": true,
    "types": {
      "NEWSLETTER": false,
      "PROMOTIONS": true
    }
  },
  "push": {
    "enabled": true,
    "types": {
      "FLASH_SALES": false
    }
  },
  "sms": {
    "enabled": true,
    "types": {
      "ORDER_UPDATES": true
    }
  },
  "quietHours": {
    "enabled": true,
    "start": "22:00",
    "end": "07:00"
  }
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "userId": "usr_123456",
    "preferences": {
      "email": {
        "enabled": true
      },
      "push": {
        "enabled": true
      },
      "sms": {
        "enabled": true
      }
    },
    "quietHours": {
      "enabled": true,
      "start": "22:00",
      "end": "07:00",
      "timezone": "Asia/Jakarta"
    },
    "updatedAt": "2024-01-15T11:00:00Z"
  }
}
```

---

### 9. Register Device Token (Push Notifications)

**POST** `/devices/register`

Register device for push notifications.

#### Request

```http
POST /devices/register
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "token": "fcm_token_abcdefgh123456",
  "platform": "ANDROID",
  "deviceId": "device_unique_id",
  "deviceInfo": {
    "model": "Samsung Galaxy S23",
    "osVersion": "Android 13",
    "appVersion": "1.5.0"
  }
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "deviceId": "device_unique_id",
    "platform": "ANDROID",
    "registered": true,
    "registeredAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 10. Unregister Device Token

**DELETE** `/devices/{deviceId}`

Unregister device from push notifications.

#### Request

```http
DELETE /devices/device_unique_id
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "deviceId": "device_unique_id",
    "unregistered": true
  }
}
```

---

### 11. Get Notification Templates (Admin)

**GET** `/templates`

Get notification templates.

#### Request

```http
GET /templates?channel=email&type=ORDER
Authorization: Bearer {admin_token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "templates": [
      {
        "templateId": "tpl_abc123",
        "name": "order-confirmed",
        "type": "ORDER_CONFIRMED",
        "channel": "EMAIL",
        "subject": "Pesanan Anda #{{orderNumber}} Dikonfirmasi",
        "body": "<html>...</html>",
        "variables": ["orderNumber", "customerName", "totalAmount", "items", "estimatedDelivery"],
        "isActive": true,
        "updatedAt": "2024-01-10T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "totalItems": 45
    }
  }
}
```

---

### 12. Create/Update Template (Admin)

**POST** `/templates`

Create or update notification template.

#### Request

```http
POST /templates
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "name": "order-shipped",
  "type": "ORDER_SHIPPED",
  "channel": "EMAIL",
  "subject": "Pesanan #{{orderNumber}} Sedang Dikirim",
  "body": "<!DOCTYPE html><html><body><h1>Halo {{customerName}},</h1><p>Pesanan Anda dengan nomor <strong>#{{orderNumber}}</strong> sedang dalam perjalanan.</p><p>Kurir: {{courierName}}</p><p>No. Resi: <strong>{{trackingNumber}}</strong></p><p>Estimasi tiba: {{estimatedDelivery}}</p><a href=\"{{trackingUrl}}\">Lacak Pesanan</a></body></html>",
  "variables": ["orderNumber", "customerName", "courierName", "trackingNumber", "estimatedDelivery", "trackingUrl"],
  "isActive": true
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "templateId": "tpl_xyz789",
    "name": "order-shipped",
    "type": "ORDER_SHIPPED",
    "channel": "EMAIL",
    "subject": "Pesanan #{{orderNumber}} Sedang Dikirim",
    "isActive": true,
    "createdAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 13. Send Test Notification (Admin)

**POST** `/notifications/test`

Send test notification for template verification.

#### Request

```http
POST /notifications/test
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "template": "order-confirmed",
  "channel": "email",
  "recipient": "test@example.com",
  "data": {
    "orderNumber": "TEST-123",
    "customerName": "Test User",
    "totalAmount": 100000,
    "items": [
      {"name": "Test Product", "quantity": 1, "price": 100000}
    ],
    "estimatedDelivery": "2024-01-20"
  }
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "testId": "test_abcdefgh123456",
    "template": "order-confirmed",
    "channel": "email",
    "recipient": "test@example.com",
    "status": "SENT",
    "sentAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 14. Get Notification Statistics (Admin)

**GET** `/notifications/statistics`

Get notification delivery statistics.

#### Request

```http
GET /notifications/statistics?startDate=2024-01-01&endDate=2024-01-15&groupBy=day
Authorization: Bearer {admin_token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "period": {
      "start": "2024-01-01",
      "end": "2024-01-15"
    },
    "overview": {
      "totalSent": 125000,
      "totalDelivered": 118750,
      "totalOpened": 56250,
      "totalFailed": 6250,
      "deliveryRate": 95.0,
      "openRate": 47.37
    },
    "byChannel": {
      "email": {
        "sent": 50000,
        "delivered": 47500,
        "opened": 23750,
        "failed": 2500,
        "deliveryRate": 95.0,
        "openRate": 50.0
      },
      "push": {
        "sent": 60000,
        "delivered": 57000,
        "opened": 28500,
        "failed": 3000,
        "deliveryRate": 95.0,
        "openRate": 50.0
      },
      "sms": {
        "sent": 10000,
        "delivered": 9500,
        "opened": null,
        "failed": 500,
        "deliveryRate": 95.0,
        "openRate": null
      },
      "in_app": {
        "sent": 5000,
        "delivered": 4750,
        "opened": 4000,
        "failed": 250,
        "deliveryRate": 95.0,
        "openRate": 84.21
      }
    },
    "byType": [
      {
        "type": "ORDER_CONFIRMED",
        "sent": 30000,
        "delivered": 28500,
        "opened": 15000
      },
      {
        "type": "PROMOTION",
        "sent": 45000,
        "delivered": 42750,
        "opened": 18000
      }
    ],
    "daily": [
      {
        "date": "2024-01-01",
        "sent": 8000,
        "delivered": 7600,
        "opened": 3600
      }
    ],
    "failures": {
      "byReason": [
        {
          "reason": "INVALID_EMAIL",
          "count": 2500
        },
        {
          "reason": "DEVICE_UNREGISTERED",
          "count": 2000
        },
        {
          "reason": "RATE_LIMITED",
          "count": 1000
        }
      ]
    }
  }
}
```

---

### 15. Get Unread Count

**GET** `/notifications/unread-count`

Get unread notification count for badge.

#### Request

```http
GET /notifications/unread-count
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "unreadCount": 12,
    "lastNotification": {
      "type": "ORDER_CONFIRMED",
      "title": "Pesanan Dikonfirmasi",
      "createdAt": "2024-01-15T10:30:00Z"
    }
  }
}
```

---

### 16. WebSocket Connection for Real-time Notifications

**WebSocket** `/ws/notifications`

Establish WebSocket connection for real-time notifications.

#### Connection

```javascript
const ws = new WebSocket('wss://api.iqmalrpedia.com/ws/notifications', {
  headers: {
    'Authorization': 'Bearer {token}'
  }
});
```

#### Message Format (Server → Client)

```json
{
  "type": "NOTIFICATION",
  "data": {
    "notificationId": "notif_abc123",
    "type": "ORDER_CONFIRMED",
    "title": "Pesanan Dikonfirmasi",
    "message": "Pesanan #ORD-20240115123456 telah dikonfirmasi",
    "data": {
      "orderId": "ord_123456789"
    },
    "actionUrl": "/orders/ord_123456789",
    "createdAt": "2024-01-15T10:30:00Z"
  }
}
```

#### Heartbeat

```json
{
  "type": "PING",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

---

## Notification Types

| Type | Category | Description |
|------|----------|-------------|
| ORDER_CONFIRMED | Order | Order confirmation |
| ORDER_SHIPPED | Order | Order shipped notification |
| ORDER_DELIVERED | Order | Order delivered notification |
| ORDER_CANCELLED | Order | Order cancelled notification |
| PAYMENT_SUCCESS | Payment | Payment success notification |
| PAYMENT_FAILED | Payment | Payment failed notification |
| REFUND_PROCESSED | Payment | Refund processed notification |
| PROMOTION | Marketing | Promotional notification |
| FLASH_SALE | Marketing | Flash sale reminder |
| PRICE_ALERT | Marketing | Price drop alert |
| REVIEW_REMINDER | Engagement | Review reminder |
| WISHLIST_BACK_IN_STOCK | Product | Wishlist item available |
| VOUCHER_ASSIGNED | Loyalty | New voucher received |
| LOYALTY_POINTS_EARNED | Loyalty | Points earned notification |
| LOYALTY_TIER_UPGRADED | Loyalty | Tier upgrade notification |
| SECURITY_ALERT | Security | Security-related alert |
| PASSWORD_CHANGED | Security | Password change confirmation |
| NEW_LOGIN | Security | New device login alert |
| CHAT_MESSAGE | Communication | New chat message |
| VENDOR_ORDER_RECEIVED | Vendor | New order for vendor |
| VENDOR_PAYMENT_RECEIVED | Vendor | Payment received for vendor |
| SYSTEM_MAINTENANCE | System | Maintenance notification |

---

## Email Templates Variables

### Order Confirmation

| Variable | Description |
|----------|-------------|
| `{{customerName}}` | Customer's name |
| `{{orderNumber}}` | Order number |
| `{{orderDate}}` | Order date |
| `{{totalAmount}}` | Total order amount |
| `{{items}}` | Array of order items |
| `{{shippingAddress}}` | Shipping address |
| `{{estimatedDelivery}}` | Estimated delivery date |
| `{{paymentMethod}}` | Payment method used |

### Order Shipped

| Variable | Description |
|----------|-------------|
| `{{customerName}}` | Customer's name |
| `{{orderNumber}}` | Order number |
| `{{courierName}}` | Courier name |
| `{{trackingNumber}}` | Tracking number |
| `{{trackingUrl}}` | Tracking URL |
| `{{estimatedDelivery}}` | Estimated delivery |

---

## Push Notification Payload

### Android (FCM)

```json
{
  "to": "fcm_token_here",
  "notification": {
    "title": "Pesanan Dikonfirmasi",
    "body": "Pesanan #ORD-20240115123456 telah dikonfirmasi",
    "icon": "notification_icon",
    "color": "#4CAF50",
    "sound": "default",
    "click_action": "OPEN_ORDER_DETAIL"
  },
  "data": {
    "type": "ORDER_CONFIRMED",
    "orderId": "ord_123456789",
    "actionUrl": "/orders/ord_123456789"
  },
  "android": {
    "priority": "high",
    "notification": {
      "channel_id": "order_updates",
      "notification_priority": "PRIORITY_HIGH"
    }
  }
}
```

### iOS (APNs)

```json
{
  "aps": {
    "alert": {
      "title": "Pesanan Dikonfirmasi",
      "body": "Pesanan #ORD-20240115123456 telah dikonfirmasi"
    },
    "sound": "default",
    "badge": 12,
    "category": "ORDER_CONFIRMED"
  },
  "data": {
    "type": "ORDER_CONFIRMED",
    "orderId": "ord_123456789",
    "actionUrl": "/orders/ord_123456789"
  }
}
```

---

## Error Codes

| Code | Description |
|------|-------------|
| NOTIF_001 | Invalid notification type |
| NOTIF_002 | Template not found |
| NOTIF_003 | Invalid template variables |
| NOTIF_004 | User not found |
| NOTIF_005 | Device token invalid |
| NOTIF_006 | Channel unavailable |
| NOTIF_007 | Rate limit exceeded |
| NOTIF_008 | Email delivery failed |
| NOTIF_009 | Push delivery failed |
| NOTIF_010 | SMS delivery failed |
| NOTIF_011 | Notification not found |
| NOTIF_012 | Unauthorized access |

---

## gRPC Service Methods

### NotificationService

```protobuf
service NotificationService {
  // Send notification
  rpc SendNotification(SendNotificationRequest) returns (SendNotificationResponse);
  
  // Send bulk notifications
  rpc SendBulkNotifications(SendBulkNotificationsRequest) returns (SendBulkNotificationsResponse);
  
  // Get user notifications
  rpc GetUserNotifications(GetUserNotificationsRequest) returns (GetUserNotificationsResponse);
  
  // Mark as read
  rpc MarkAsRead(MarkAsReadRequest) returns (MarkAsReadResponse);
  
  // Register device
  rpc RegisterDevice(RegisterDeviceRequest) returns (RegisterDeviceResponse);
  
  // Unregister device
  rpc UnregisterDevice(UnregisterDeviceRequest) returns (UnregisterDeviceResponse);
  
  // Get preferences
  rpc GetPreferences(GetPreferencesRequest) returns (GetPreferencesResponse);
  
  // Update preferences
  rpc UpdatePreferences(UpdatePreferencesRequest) returns (UpdatePreferencesResponse);
}
```

---

## Events Consumed

| Event | Description | Action |
|-------|-------------|--------|
| order.created | Order placed | Send order confirmation |
| order.paid | Payment received | Send payment confirmation |
| order.shipped | Order shipped | Send shipping notification |
| order.delivered | Order delivered | Send delivery confirmation |
| order.cancelled | Order cancelled | Send cancellation notification |
| payment.failed | Payment failed | Send payment failure notification |
| refund.processed | Refund processed | Send refund notification |
| user.registered | User registered | Send welcome email |
| password.reset_requested | Password reset | Send reset email |
| promotion.assigned | Voucher assigned | Send voucher notification |
| loyalty.points_earned | Points earned | Send points notification |
| loyalty.tier_upgraded | Tier upgraded | Send tier upgrade notification |
| review.verified_purchase | Order delivered | Send review reminder (delayed) |

---

## Events Published

| Event | Description | Payload |
|-------|-------------|---------|
| notification.sent | Notification sent | `{notificationId, channel, status}` |
| notification.delivered | Notification delivered | `{notificationId, deliveredAt}` |
| notification.opened | Notification opened | `{notificationId, openedAt}` |
| notification.failed | Delivery failed | `{notificationId, reason}` |

---

## External Integrations

### Email Provider (SendGrid/Mailgun)

```yaml
email:
  provider: sendgrid
  api_key: ${SENDGRID_API_KEY}
  from_email: noreply@iqmalrpedia.com
  from_name: IqmalrPedia
  templates:
    order_confirmed: d-xxxxx
    order_shipped: d-yyyyy
    welcome: d-zzzzz
```

### Push Notifications (Firebase)

```yaml
firebase:
  project_id: iqmalrpedia-app
  credentials: ${FIREBASE_CREDENTIALS}
  android:
    notification_channel: default
  ios:
    apns_cert: ${APNS_CERT}
    apns_key: ${APNS_KEY}
```

### SMS Provider (Twilio/Vonage)

```yaml
sms:
  provider: twilio
  account_sid: ${TWILIO_ACCOUNT_SID}
  auth_token: ${TWILIO_AUTH_TOKEN}
  from_number: "+1234567890"
```

---

## Rate Limits

| Channel | Limit | Window |
|---------|-------|--------|
| Email (per user) | 50 | 1 hour |
| Push (per user) | 100 | 1 hour |
| SMS (per user) | 10 | 1 hour |
| In-App (per user) | Unlimited | - |
| Bulk (admin) | 10000 | 1 hour |

---

## Caching Strategy

| Data | Cache Key | TTL | Invalidation |
|------|-----------|-----|--------------|
| User Preferences | `notif:pref:{userId}` | 24 hours | On update |
| Device Tokens | `notif:device:{userId}` | 7 days | On register/unregister |
| Unread Count | `notif:unread:{userId}` | 5 minutes | On read/new |
| Templates | `notif:template:{name}` | 1 hour | On update |

---

## Background Jobs

| Job | Schedule | Description |
|-----|----------|-------------|
| Retry Failed | Every 5 min | Retry failed notifications |
| Cleanup Old | Daily | Remove old notifications (90 days) |
| Analytics Aggregation | Hourly | Aggregate delivery stats |
| Review Reminder | Hourly | Send review reminders (7 days after delivery) |
