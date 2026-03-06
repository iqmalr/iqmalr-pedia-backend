# API Contract: Promotion Service

## Service Overview

| Attribute | Value |
|-----------|-------|
| Service Name | Promotion Service |
| Base URL | `http://promotion-service:3008/api/v1` |
| Version | 1.0.0 |
| Description | Manages promotions, coupons, discounts, flash sales, and loyalty programs |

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

---

## Endpoints

### 1. Create Promotion (Admin)

**POST** `/promotions`

Create a new promotion or discount campaign.

#### Request

```http
POST /promotions
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "name": "Tahun Baru 2024",
  "code": "TAHUNBARU24",
  "description": "Diskon spesial menyambut tahun baru 2024",
  "type": "PERCENTAGE",
  "value": 15,
  "maxDiscount": 500000,
  "minPurchase": 200000,
  "usageLimit": 1000,
  "usagePerUser": 2,
  "startDate": "2024-01-01T00:00:00Z",
  "endDate": "2024-01-07T23:59:59Z",
  "applicableTo": {
    "type": "ALL",
    "productIds": [],
    "categoryIds": [],
    "vendorIds": [],
    "brandIds": []
  },
  "customerSegment": {
    "type": "ALL",
    "customerIds": [],
    "minOrders": 0,
    "isNewCustomer": null
  },
  "firstPurchaseOnly": false,
  "stackable": false,
  "paymentMethods": [],
  "isActive": true
}
```

#### Request Schema

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | yes | Promotion name (max 100 chars) |
| code | string | yes | Unique promo code (max 20 chars) |
| description | string | no | Promotion description |
| type | enum | yes | PERCENTAGE, FIXED_AMOUNT, FREE_SHIPPING, BUY_X_GET_Y |
| value | number | yes | Discount value (percentage or amount) |
| maxDiscount | number | no | Maximum discount amount (for percentage) |
| minPurchase | number | no | Minimum purchase requirement |
| usageLimit | integer | no | Total usage limit |
| usagePerUser | integer | no | Usage limit per user |
| startDate | datetime | yes | Promotion start date |
| endDate | datetime | yes | Promotion end date |
| applicableTo | object | yes | Products/categories where promo applies |
| customerSegment | object | no | Target customer segment |
| firstPurchaseOnly | boolean | no | Only for first purchase |
| stackable | boolean | no | Can be combined with other promos |
| paymentMethods | array | no | Restrict to payment methods |
| isActive | boolean | no | Active status |

#### Response

```json
{
  "success": true,
  "data": {
    "promotionId": "promo_abcdefgh123456",
    "name": "Tahun Baru 2024",
    "code": "TAHUNBARU24",
    "description": "Diskon spesial menyambut tahun baru 2024",
    "type": "PERCENTAGE",
    "value": 15,
    "maxDiscount": 500000,
    "minPurchase": 200000,
    "usageLimit": 1000,
    "usedCount": 0,
    "usagePerUser": 2,
    "startDate": "2024-01-01T00:00:00Z",
    "endDate": "2024-01-07T23:59:59Z",
    "applicableTo": {
      "type": "ALL",
      "productIds": [],
      "categoryIds": [],
      "vendorIds": [],
      "brandIds": []
    },
    "customerSegment": {
      "type": "ALL"
    },
    "firstPurchaseOnly": false,
    "stackable": false,
    "isActive": true,
    "createdAt": "2023-12-20T10:00:00Z",
    "updatedAt": "2023-12-20T10:00:00Z"
  }
}
```

---

### 2. List Promotions (Admin)

**GET** `/promotions`

List all promotions with filtering and pagination.

#### Request

```http
GET /promotions?page=1&limit=20&status=active&type=PERCENTAGE&search=TAHUN
Authorization: Bearer {admin_token}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| page | integer | no | Page number (default: 1) |
| limit | integer | no | Items per page (default: 20) |
| status | string | no | Filter by status: active, inactive, expired, scheduled |
| type | string | no | Filter by type |
| search | string | no | Search by name or code |
| startDate | date | no | Filter from start date |
| endDate | date | no | Filter to end date |
| sort | string | no | Sort field (default: -createdAt) |

#### Response

```json
{
  "success": true,
  "data": {
    "promotions": [
      {
        "promotionId": "promo_abcdefgh123456",
        "name": "Tahun Baru 2024",
        "code": "TAHUNBARU24",
        "type": "PERCENTAGE",
        "value": 15,
        "usageLimit": 1000,
        "usedCount": 450,
        "startDate": "2024-01-01T00:00:00Z",
        "endDate": "2024-01-07T23:59:59Z",
        "isActive": true,
        "status": "active"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "totalItems": 45,
      "totalPages": 3
    },
    "summary": {
      "active": 12,
      "scheduled": 5,
      "expired": 20,
      "inactive": 8
    }
  }
}
```

---

### 3. Get Promotion Details

**GET** `/promotions/{promotionId}`

Get detailed information about a promotion.

#### Request

```http
GET /promotions/promo_abcdefgh123456
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "promotionId": "promo_abcdefgh123456",
    "name": "Tahun Baru 2024",
    "code": "TAHUNBARU24",
    "description": "Diskon spesial menyambut tahun baru 2024",
    "type": "PERCENTAGE",
    "value": 15,
    "maxDiscount": 500000,
    "minPurchase": 200000,
    "usageLimit": 1000,
    "usedCount": 450,
    "usagePerUser": 2,
    "startDate": "2024-01-01T00:00:00Z",
    "endDate": "2024-01-07T23:59:59Z",
    "applicableTo": {
      "type": "ALL",
      "productIds": [],
      "categoryIds": [],
      "vendorIds": [],
      "brandIds": []
    },
    "customerSegment": {
      "type": "ALL"
    },
    "firstPurchaseOnly": false,
    "stackable": false,
    "isActive": true,
    "statistics": {
      "totalRedemptions": 450,
      "totalDiscount": 22500000,
      "averageDiscount": 50000,
      "uniqueUsers": 380
    },
    "createdAt": "2023-12-20T10:00:00Z",
    "updatedAt": "2024-01-03T15:30:00Z"
  }
}
```

---

### 4. Update Promotion

**PUT** `/promotions/{promotionId}`

Update promotion details.

#### Request

```http
PUT /promotions/promo_abcdefgh123456
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "name": "Tahun Baru 2024 Extended",
  "endDate": "2024-01-10T23:59:59Z",
  "usageLimit": 1500,
  "isActive": true
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "promotionId": "promo_abcdefgh123456",
    "name": "Tahun Baru 2024 Extended",
    "code": "TAHUNBARU24",
    "endDate": "2024-01-10T23:59:59Z",
    "usageLimit": 1500,
    "isActive": true,
    "updatedAt": "2024-01-05T10:00:00Z"
  }
}
```

---

### 5. Validate Promo Code

**POST** `/promotions/validate`

Validate a promo code for cart/order.

#### Request

```http
POST /promotions/validate
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "code": "TAHUNBARU24",
  "userId": "usr_123456",
  "cartItems": [
    {
      "productId": "prod_abc123",
      "variantId": "var_def456",
      "quantity": 2,
      "price": 1500000,
      "categoryId": "cat_electronics",
      "vendorId": "vnd_789",
      "brandId": "brand_asus"
    }
  ],
  "subtotal": 3000000,
  "shippingCost": 15000,
  "isNewCustomer": false,
  "paymentMethod": "bank_transfer"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "valid": true,
    "promotion": {
      "promotionId": "promo_abcdefgh123456",
      "name": "Tahun Baru 2024",
      "code": "TAHUNBARU24",
      "type": "PERCENTAGE",
      "value": 15
    },
    "discount": {
      "type": "PERCENTAGE",
      "value": 15,
      "calculatedAmount": 450000,
      "maxDiscount": 500000,
      "appliedAmount": 450000,
      "appliedTo": "SUBTOTAL"
    },
    "applicableItems": [
      {
        "productId": "prod_abc123",
        "originalPrice": 1500000,
        "discountAmount": 225000,
        "finalPrice": 1275000
      },
      {
        "productId": "prod_abc123",
        "originalPrice": 1500000,
        "discountAmount": 225000,
        "finalPrice": 1275000
      }
    ],
    "summary": {
      "subtotal": 3000000,
      "discount": 450000,
      "shippingCost": 15000,
      "total": 2565000
    },
    "remainingUsage": 2,
    "message": "Promo berhasil diterapkan! Anda hemat Rp 450.000"
  }
}
```

#### Error Response

```json
{
  "success": false,
  "error": {
    "code": "PROMO_003",
    "message": "Promo code expired",
    "details": {
      "reason": "EXPIRED",
      "expiredAt": "2024-01-07T23:59:59Z"
    }
  }
}
```

---

### 6. Apply Promo to Order

**POST** `/promotions/apply`

Apply promotion to order (internal service call).

#### Request

```http
POST /promotions/apply
Content-Type: application/json
Authorization: Bearer {service_token}
```

```json
{
  "promotionId": "promo_abcdefgh123456",
  "orderId": "ord_123456789",
  "userId": "usr_123456",
  "discountAmount": 450000,
  "appliedItems": [
    {
      "productId": "prod_abc123",
      "variantId": "var_def456",
      "quantity": 2,
      "discountAmount": 450000
    }
  ]
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "applied": true,
    "usageId": "usage_xyz789",
    "promotionId": "promo_abcdefgh123456",
    "orderId": "ord_123456789",
    "userId": "usr_123456",
    "discountAmount": 450000,
    "remainingUsage": 1,
    "appliedAt": "2024-01-03T15:30:00Z"
  }
}
```

---

### 7. Revert Promotion Usage

**POST** `/promotions/revert`

Revert promotion usage (for cancelled orders).

#### Request

```http
POST /promotions/revert
Content-Type: application/json
Authorization: Bearer {service_token}
```

```json
{
  "usageId": "usage_xyz789",
  "orderId": "ord_123456789",
  "reason": "Order cancelled"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "reverted": true,
    "usageId": "usage_xyz789",
    "promotionId": "promo_abcdefgh123456",
    "restoredUsage": 1,
    "revertedAt": "2024-01-04T10:00:00Z"
  }
}
```

---

### 8. Create Flash Sale

**POST** `/flash-sales`

Create a flash sale event.

#### Request

```http
POST /flash-sales
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "name": "Flash Sale Weekend",
  "description": "Diskon hingga 70% untuk produk pilihan",
  "startDate": "2024-01-13T00:00:00Z",
  "endDate": "2024-01-14T23:59:59Z",
  "products": [
    {
      "productId": "prod_abc123",
      "variantId": "var_def456",
      "originalPrice": 1500000,
      "flashSalePrice": 750000,
      "stock": 50,
      "maxPerUser": 2
    },
    {
      "productId": "prod_xyz789",
      "variantId": "var_uvw321",
      "originalPrice": 500000,
      "flashSalePrice": 250000,
      "stock": 100,
      "maxPerUser": 3
    }
  ],
  "bannerImage": "https://storage.example.com/flash-sale-banner.jpg",
  "isActive": true
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "flashSaleId": "fs_abcdefgh123456",
    "name": "Flash Sale Weekend",
    "description": "Diskon hingga 70% untuk produk pilihan",
    "startDate": "2024-01-13T00:00:00Z",
    "endDate": "2024-01-14T23:59:59Z",
    "products": [
      {
        "productId": "prod_abc123",
        "variantId": "var_def456",
        "originalPrice": 1500000,
        "flashSalePrice": 750000,
        "discount": 50,
        "stock": 50,
        "availableStock": 50,
        "soldCount": 0,
        "maxPerUser": 2
      }
    ],
    "status": "SCHEDULED",
    "bannerImage": "https://storage.example.com/flash-sale-banner.jpg",
    "createdAt": "2024-01-10T10:00:00Z"
  }
}
```

---

### 9. Get Active Flash Sales

**GET** `/flash-sales/active`

Get currently active flash sales for customers.

#### Request

```http
GET /flash-sales/active
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "flashSales": [
      {
        "flashSaleId": "fs_abcdefgh123456",
        "name": "Flash Sale Weekend",
        "description": "Diskon hingga 70% untuk produk pilihan",
        "endDate": "2024-01-14T23:59:59Z",
        "remainingTime": 86400,
        "bannerImage": "https://storage.example.com/flash-sale-banner.jpg",
        "products": [
          {
            "productId": "prod_abc123",
            "name": "Laptop ASUS ROG",
            "image": "https://storage.example.com/product.jpg",
            "originalPrice": 1500000,
            "flashSalePrice": 750000,
            "discount": 50,
            "availableStock": 35,
            "soldPercentage": 30,
            "maxPerUser": 2,
            "userPurchased": 0
          }
        ]
      }
    ]
  }
}
```

---

### 10. Reserve Flash Sale Item

**POST** `/flash-sales/{flashSaleId}/reserve`

Reserve a flash sale item during checkout.

#### Request

```http
POST /flash-sales/fs_abcdefgh123456/reserve
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "productId": "prod_abc123",
  "variantId": "var_def456",
  "quantity": 1
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "reservationId": "resv_xyz789",
    "flashSaleId": "fs_abcdefgh123456",
    "productId": "prod_abc123",
    "quantity": 1,
    "price": 750000,
    "expiresAt": "2024-01-13T10:15:00Z",
    "reservedAt": "2024-01-13T10:00:00Z"
  }
}
```

---

### 11. Create Voucher Batch

**POST** `/vouchers/batch`

Generate batch of unique voucher codes.

#### Request

```http
POST /vouchers/batch
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "prefix": "NEWYEAR",
  "quantity": 100,
  "type": "FIXED_AMOUNT",
  "value": 50000,
  "minPurchase": 100000,
  "expiryDays": 30,
  "maxUsagePerCode": 1,
  "notes": "Voucher untuk customer baru"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "batchId": "batch_abcdefgh123456",
    "prefix": "NEWYEAR",
    "quantity": 100,
    "type": "FIXED_AMOUNT",
    "value": 50000,
    "minPurchase": 100000,
    "expiresAt": "2024-02-13T23:59:59Z",
    "codes": [
      "NEWYEAR-ABC123",
      "NEWYEAR-DEF456",
      "NEWYEAR-GHI789"
    ],
    "downloadUrl": "https://storage.example.com/vouchers/batch_abcdefgh123456.csv",
    "createdAt": "2024-01-13T10:00:00Z"
  }
}
```

---

### 12. Get User Vouchers

**GET** `/vouchers/my`

Get vouchers available for the authenticated user.

#### Request

```http
GET /vouchers/my
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "available": [
      {
        "voucherId": "vch_abc123",
        "code": "NEWYEAR-ABC123",
        "name": "New Year Voucher",
        "type": "FIXED_AMOUNT",
        "value": 50000,
        "minPurchase": 100000,
        "maxDiscount": null,
        "expiresAt": "2024-02-13T23:59:59Z",
        "source": "CAMPAIGN"
      }
    ],
    "used": [
      {
        "voucherId": "vch_xyz789",
        "code": "WELCOME123",
        "usedAt": "2024-01-10T15:30:00Z",
        "orderId": "ord_123456789",
        "discountAmount": 50000
      }
    ],
    "expired": [
      {
        "voucherId": "vch_def456",
        "code": "OLDPROMO",
        "expiredAt": "2024-01-01T23:59:59Z"
      }
    ]
  }
}
```

---

### 13. Assign Voucher to User

**POST** `/vouchers/assign`

Assign voucher to specific user(s).

#### Request

```http
POST /vouchers/assign
Content-Type: application/json
Authorization: Bearer {admin_token}
```

```json
{
  "voucherCode": "NEWYEAR-ABC123",
  "userIds": ["usr_123", "usr_456", "usr_789"],
  "expiresAt": "2024-02-28T23:59:59Z"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "assigned": 3,
    "failed": 0,
    "assignments": [
      {
        "userId": "usr_123",
        "voucherCode": "NEWYEAR-ABC123",
        "status": "assigned"
      }
    ]
  }
}
```

---

### 14. Get Promotion Statistics

**GET** `/promotions/{promotionId}/statistics`

Get detailed statistics for a promotion.

#### Request

```http
GET /promotions/promo_abcdefgh123456/statistics?startDate=2024-01-01&endDate=2024-01-07
Authorization: Bearer {admin_token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "promotionId": "promo_abcdefgh123456",
    "name": "Tahun Baru 2024",
    "period": {
      "start": "2024-01-01",
      "end": "2024-01-07"
    },
    "overview": {
      "totalRedemptions": 450,
      "totalDiscount": 22500000,
      "totalOrders": 450,
      "totalOrderValue": 157500000,
      "averageOrderValue": 350000,
      "averageDiscount": 50000
    },
    "redemptionByDay": [
      {
        "date": "2024-01-01",
        "redemptions": 85,
        "discount": 4250000
      }
    ],
    "redemptionByHour": [
      {
        "hour": 0,
        "redemptions": 45
      }
    ],
    "topProducts": [
      {
        "productId": "prod_abc123",
        "name": "Laptop ASUS ROG",
        "redemptions": 50,
        "discount": 2500000
      }
    ],
    "topCategories": [
      {
        "categoryId": "cat_electronics",
        "name": "Electronics",
        "redemptions": 200,
        "discount": 10000000
      }
    ],
    "userSegments": {
      "newCustomers": 120,
      "existingCustomers": 330
    },
    "conversionRate": 68.5
  }
}
```

---

### 15. Loyalty Points - Earn Points

**POST** `/loyalty/earn`

Add loyalty points for a transaction.

#### Request

```http
POST /loyalty/earn
Content-Type: application/json
Authorization: Bearer {service_token}
```

```json
{
  "userId": "usr_123456",
  "orderId": "ord_123456789",
  "amount": 500000,
  "multiplier": 1.0
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "userId": "usr_123456",
    "orderId": "ord_123456789",
    "pointsEarned": 500,
    "totalPoints": 5750,
    "tier": "GOLD",
    "nextTier": "PLATINUM",
    "pointsToNextTier": 4250,
    "earnedAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 16. Loyalty Points - Redeem Points

**POST** `/loyalty/redeem`

Redeem loyalty points for discount.

#### Request

```http
POST /loyalty/redeem
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "points": 1000,
  "orderId": "ord_123456789"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "userId": "usr_123456",
    "orderId": "ord_123456789",
    "pointsRedeemed": 1000,
    "discountValue": 10000,
    "remainingPoints": 4750,
    "redeemedAt": "2024-01-15T10:35:00Z"
  }
}
```

---

### 17. Get Loyalty Balance

**GET** `/loyalty/balance`

Get user's loyalty points balance and tier info.

#### Request

```http
GET /loyalty/balance
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "userId": "usr_123456",
    "points": {
      "available": 4750,
      "pending": 500,
      "total": 5250
    },
    "tier": {
      "current": "GOLD",
      "benefits": {
        "pointsMultiplier": 1.5,
        "freeShippingThreshold": 100000,
        "exclusivePromos": true,
        "birthdayBonus": 500
      }
    },
    "nextTier": {
      "name": "PLATINUM",
      "requiredPoints": 10000,
      "pointsNeeded": 4750,
      "progress": 52.5
    },
    "history": [
      {
        "type": "EARN",
        "points": 500,
        "description": "Purchase order #ORD123",
        "date": "2024-01-15T10:30:00Z"
      },
      {
        "type": "REDEEM",
        "points": -1000,
        "description": "Redeemed for discount",
        "date": "2024-01-15T10:35:00Z"
      }
    ]
  }
}
```

---

## Promotion Types

| Type | Description | Value Meaning |
|------|-------------|---------------|
| PERCENTAGE | Percentage discount | Value = percentage (1-100) |
| FIXED_AMOUNT | Fixed amount discount | Value = amount in IDR |
| FREE_SHIPPING | Free shipping | Value = max shipping covered |
| BUY_X_GET_Y | Buy X get Y free | Value = Y quantity |

---

## Promotion Status

| Status | Description |
|--------|-------------|
| SCHEDULED | Not yet started |
| ACTIVE | Currently active |
| PAUSED | Temporarily paused |
| EXPIRED | End date passed |
| DEPLETED | Usage limit reached |
| INACTIVE | Manually deactivated |

---

## Error Codes

| Code | Description |
|------|-------------|
| PROMO_001 | Invalid promo code |
| PROMO_002 | Promo code not found |
| PROMO_003 | Promo code expired |
| PROMO_004 | Usage limit reached |
| PROMO_005 | User usage limit reached |
| PROMO_006 | Minimum purchase not met |
| PROMO_007 | Not applicable to items in cart |
| PROMO_008 | Not eligible (customer segment) |
| PROMO_009 | First purchase only promotion |
| PROMO_010 | Payment method restricted |
| PROMO_011 | Cannot stack with other promotions |
| PROMO_012 | Promotion inactive |
| PROMO_013 | Flash sale item out of stock |
| PROMO_014 | Flash sale item limit reached |
| PROMO_015 | Insufficient loyalty points |

---

## gRPC Service Methods

### PromotionService

```protobuf
service PromotionService {
  // Validate promo code
  rpc ValidatePromo(ValidatePromoRequest) returns (ValidatePromoResponse);
  
  // Apply promotion to order
  rpc ApplyPromotion(ApplyPromotionRequest) returns (ApplyPromotionResponse);
  
  // Revert promotion usage
  rpc RevertPromotion(RevertPromotionRequest) returns (RevertPromotionResponse);
  
  // Calculate discount
  rpc CalculateDiscount(CalculateDiscountRequest) returns (CalculateDiscountResponse);
  
  // Get applicable promotions for product
  rpc GetApplicablePromotions(GetApplicablePromotionsRequest) returns (GetApplicablePromotionsResponse);
  
  // Loyalty operations
  rpc EarnLoyaltyPoints(EarnLoyaltyPointsRequest) returns (EarnLoyaltyPointsResponse);
  rpc RedeemLoyaltyPoints(RedeemLoyaltyPointsRequest) returns (RedeemLoyaltyPointsResponse);
  rpc GetLoyaltyBalance(GetLoyaltyBalanceRequest) returns (GetLoyaltyBalanceResponse);
}
```

---

## Events Published

| Event | Description | Payload |
|-------|-------------|---------|
| promotion.created | New promotion created | `{promotionId, code, type}` |
| promotion.updated | Promotion updated | `{promotionId, changes}` |
| promotion.redeemed | Promotion redeemed | `{promotionId, userId, orderId, discount}` |
| promotion.reverted | Promotion usage reverted | `{promotionId, userId, orderId}` |
| promotion.depleted | Promotion usage limit reached | `{promotionId}` |
| flash_sale.started | Flash sale started | `{flashSaleId}` |
| flash_sale.ended | Flash sale ended | `{flashSaleId}` |
| flash_sale.sold_out | Flash sale item sold out | `{flashSaleId, productId}` |
| loyalty.points_earned | Loyalty points earned | `{userId, points, totalPoints}` |
| loyalty.points_redeemed | Loyalty points redeemed | `{userId, points, remainingPoints}` |
| loyalty.tier_upgraded | User tier upgraded | `{userId, oldTier, newTier}` |

---

## Loyalty Tiers

| Tier | Required Points | Points Multiplier | Benefits |
|------|-----------------|-------------------|----------|
| BRONZE | 0 | 1.0 | Basic benefits |
| SILVER | 2,500 | 1.25 | + Free shipping > Rp 200K |
| GOLD | 5,000 | 1.5 | + Exclusive promos, Birthday bonus |
| PLATINUM | 10,000 | 2.0 | + Priority support, Special gifts |

---

## Caching Strategy

| Data | Cache Key | TTL | Invalidation |
|------|-----------|-----|--------------|
| Promotion Details | `promo:{id}` | 1 hour | On update |
| Promo Code Validation | `promo:code:{code}` | 5 min | On use/update |
| Flash Sale Products | `flashsale:{id}:products` | 30 sec | On stock change |
| User Vouchers | `vouchers:user:{userId}` | 5 min | On assign/use |
| Loyalty Balance | `loyalty:{userId}` | 1 min | On earn/redeem |

---

## Business Rules

### Promotion Validation Rules
1. Check code existence and active status
2. Validate date range (start/end)
3. Check total usage limit
4. Check user usage limit
5. Validate minimum purchase
6. Check applicable products/categories
7. Verify customer segment eligibility
8. Check first purchase requirement
9. Validate payment method restriction
10. Verify stackability with existing promos

### Flash Sale Rules
1. Flash sale price must be lower than original
2. Stock is reserved during checkout (15 min)
3. Max quantity per user enforced
4. Flash sale items cannot use additional promos
5. Unpaid orders release stock after timeout

### Loyalty Rules
1. Points earned = purchase amount × tier multiplier
2. Minimum 100 points to redeem
3. Points expire after 12 months
4. Points are non-transferable
5. Redeemed points cannot be reversed
