# API Contract: Shipping Service

## Service Overview

| Attribute | Value |
|-----------|-------|
| Service Name | Shipping Service |
| Base URL | `http://shipping-service:3007/api/v1` |
| Version | 1.0.0 |
| Description | Manages shipping calculations, shipment tracking, and courier integrations |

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

### 1. Shipping Cost Calculation

**POST** `/shipping/calculate`

Calculate shipping costs for available couriers based on origin and destination.

#### Request

```http
POST /shipping/calculate
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "origin": {
    "cityId": "154",
    "district": "Tanah Abang",
    "postalCode": "10260"
  },
  "destination": {
    "cityId": "444",
    "district": "Bandung Kulon",
    "postalCode": "40122"
  },
  "items": [
    {
      "weight": 1500,
      "length": 30,
      "width": 20,
      "height": 15
    }
  ],
  "itemValue": 1500000
}
```

#### Request Schema

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| origin | object | yes | Origin address details |
| origin.cityId | string | yes | City ID from RajaOngkir |
| origin.district | string | no | District name |
| origin.postalCode | string | no | Postal code |
| destination | object | yes | Destination address details |
| destination.cityId | string | yes | City ID from RajaOngkir |
| destination.district | string | no | District name |
| destination.postalCode | string | no | Postal code |
| items | array | yes | Array of package items |
| items[].weight | integer | yes | Weight in grams |
| items[].length | integer | no | Length in cm |
| items[].width | integer | no | Width in cm |
| items[].height | integer | no | Height in cm |
| itemValue | integer | no | Total item value for insurance |

#### Response

```json
{
  "success": true,
  "data": {
    "origin": {
      "cityId": "154",
      "cityName": "Jakarta Pusat",
      "province": "DKI Jakarta"
    },
    "destination": {
      "cityId": "444",
      "cityName": "Bandung",
      "province": "Jawa Barat"
    },
    "couriers": [
      {
        "code": "jne",
        "name": "JNE",
        "services": [
          {
            "code": "REG",
            "name": "JNE Regular",
            "description": "Pengiriman reguler 3-5 hari",
            "cost": 12000,
            "etd": "3-5",
            "etdUnit": "days",
            "insurance": 7500,
            "isAvailable": true
          },
          {
            "code": "YES",
            "name": "JNE YES",
            "description": "Yakin Esok Sampai",
            "cost": 28000,
            "etd": "1",
            "etdUnit": "days",
            "insurance": 7500,
            "isAvailable": true
          },
          {
            "code": "OKE",
            "name": "JNE OKE",
            "description": "Ekonomi 5-7 hari",
            "cost": 9000,
            "etd": "5-7",
            "etdUnit": "days",
            "insurance": 7500,
            "isAvailable": true
          }
        ]
      },
      {
        "code": "sicepat",
        "name": "SiCepat",
        "services": [
          {
            "code": "REG",
            "name": "SiCepat Regular",
            "description": "Pengiriman reguler",
            "cost": 10000,
            "etd": "2-3",
            "etdUnit": "days",
            "insurance": 7500,
            "isAvailable": true
          },
          {
            "code": "BEST",
            "name": "SiCepat BEST",
            "description": "Besok Sampai",
            "cost": 22000,
            "etd": "1",
            "etdUnit": "days",
            "insurance": 7500,
            "isAvailable": true
          }
        ]
      },
      {
        "code": "pos",
        "name": "POS Indonesia",
        "services": [
          {
            "code": "Paketpos",
            "name": "Paket Pos Regular",
            "description": "Pengiriman regular POS",
            "cost": 11000,
            "etd": "4-6",
            "etdUnit": "days",
            "insurance": 5000,
            "isAvailable": true
          }
        ]
      },
      {
        "code": "anteraja",
        "name": "AnterAja",
        "services": [
          {
            "code": "REG",
            "name": "AnterAja Regular",
            "description": "Regular Service",
            "cost": 9500,
            "etd": "3-4",
            "etdUnit": "days",
            "insurance": 7500,
            "isAvailable": true
          },
          {
            "code": "SDS",
            "name": "AnterAja Same Day",
            "description": "Same Day Service",
            "cost": 35000,
            "etd": "1",
            "etdUnit": "days",
            "isAvailable": false,
            "unavailableReason": "Service not available for this route"
          }
        ]
      },
      {
        "code": "jnt",
        "name": "J&T Express",
        "services": [
          {
            "code": "EZ",
            "name": "J&T EZ",
            "description": "Regular Service",
            "cost": 11000,
            "etd": "2-3",
            "etdUnit": "days",
            "insurance": 7500,
            "isAvailable": true
          }
        ]
      }
    ],
    "calculatedAt": "2024-01-15T10:30:00Z",
    "expiresAt": "2024-01-15T11:30:00Z"
  }
}
```

---

### 2. Create Shipment

**POST** `/shipments`

Create a new shipment for an order.

#### Request

```http
POST /shipments
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "orderId": "ord_123456789",
  "vendorId": "vnd_987654321",
  "courier": {
    "code": "jne",
    "service": "REG"
  },
  "sender": {
    "name": "Toko Elektronik Jaya",
    "phone": "081234567890",
    "address": "Jl. Tanah Abang Blok A No. 15",
    "district": "Tanah Abang",
    "city": "Jakarta Pusat",
    "province": "DKI Jakarta",
    "postalCode": "10260",
    "cityId": "154"
  },
  "recipient": {
    "name": "Ahmad Rizki",
    "phone": "082345678901",
    "address": "Jl. Merdeka No. 45",
    "district": "Bandung Kulon",
    "city": "Bandung",
    "province": "Jawa Barat",
    "postalCode": "40122",
    "cityId": "444"
  },
  "package": {
    "weight": 1500,
    "length": 30,
    "width": 20,
    "height": 15,
    "items": [
      {
        "name": "Laptop ASUS ROG",
        "quantity": 1,
        "value": 1500000
      }
    ],
    "totalValue": 1500000,
    "notes": "Fragile - Handle with care"
  },
  "insurance": true,
  "cod": false
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "shipmentId": "shp_abcdefgh123456",
    "orderId": "ord_123456789",
    "vendorId": "vnd_987654321",
    "trackingNumber": "JNE1234567890",
    "courier": {
      "code": "jne",
      "name": "JNE",
      "service": "REG",
      "serviceName": "JNE Regular"
    },
    "status": "PENDING",
    "sender": {
      "name": "Toko Elektronik Jaya",
      "phone": "081234567890",
      "address": "Jl. Tanah Abang Blok A No. 15, Tanah Abang, Jakarta Pusat, DKI Jakarta 10260"
    },
    "recipient": {
      "name": "Ahmad Rizki",
      "phone": "082345678901",
      "address": "Jl. Merdeka No. 45, Bandung Kulon, Bandung, Jawa Barat 40122"
    },
    "package": {
      "weight": 1500,
      "dimensions": "30x20x15 cm",
      "itemCount": 1,
      "declaredValue": 1500000
    },
    "cost": {
      "shipping": 12000,
      "insurance": 7500,
      "adminFee": 1000,
      "total": 20500
    },
    "insurance": {
      "enabled": true,
      "provider": "courier",
      "coverage": 1500000
    },
    "estimatedDelivery": {
      "min": 3,
      "max": 5,
      "unit": "days",
      "estimatedDate": "2024-01-20"
    },
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 3. Get Shipment by ID

**GET** `/shipments/{shipmentId}`

Retrieve shipment details by ID.

#### Request

```http
GET /shipments/shp_abcdefgh123456
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "shipmentId": "shp_abcdefgh123456",
    "orderId": "ord_123456789",
    "vendorId": "vnd_987654321",
    "trackingNumber": "JNE1234567890",
    "courier": {
      "code": "jne",
      "name": "JNE",
      "service": "REG",
      "serviceName": "JNE Regular"
    },
    "status": "IN_TRANSIT",
    "statusHistory": [
      {
        "status": "PENDING",
        "description": "Shipment created",
        "timestamp": "2024-01-15T10:30:00Z"
      },
      {
        "status": "PICKED_UP",
        "description": "Package picked up by courier",
        "timestamp": "2024-01-15T14:00:00Z",
        "location": "Jakarta Pusat"
      },
      {
        "status": "IN_TRANSIT",
        "description": "Package in transit to destination city",
        "timestamp": "2024-01-15T20:00:00Z",
        "location": "Jakarta Sorting Center"
      }
    ],
    "tracking": {
      "lastUpdate": "2024-01-16T08:00:00Z",
      "currentLocation": "Bandung Sorting Center",
      "nextLocation": "Bandung Delivery Hub",
      "progress": 60
    },
    "sender": {
      "name": "Toko Elektronik Jaya",
      "phone": "081234567890",
      "address": "Jl. Tanah Abang Blok A No. 15, Tanah Abang, Jakarta Pusat, DKI Jakarta 10260"
    },
    "recipient": {
      "name": "Ahmad Rizki",
      "phone": "082345678901",
      "address": "Jl. Merdeka No. 45, Bandung Kulon, Bandung, Jawa Barat 40122"
    },
    "package": {
      "weight": 1500,
      "dimensions": "30x20x15 cm",
      "itemCount": 1,
      "declaredValue": 1500000
    },
    "cost": {
      "shipping": 12000,
      "insurance": 7500,
      "adminFee": 1000,
      "total": 20500
    },
    "estimatedDelivery": {
      "min": 3,
      "max": 5,
      "unit": "days",
      "estimatedDate": "2024-01-20"
    },
    "proofOfDelivery": null,
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-16T08:00:00Z"
  }
}
```

---

### 4. Track Shipment

**GET** `/shipments/track/{trackingNumber}`

Public tracking endpoint (no authentication required).

#### Request

```http
GET /shipments/track/JNE1234567890
```

#### Response

```json
{
  "success": true,
  "data": {
    "trackingNumber": "JNE1234567890",
    "courier": {
      "code": "jne",
      "name": "JNE"
    },
    "status": "IN_TRANSIT",
    "statusLabel": "Dalam Pengiriman",
    "statusDescription": "Paket sedang dalam perjalanan menuju kota tujuan",
    "sender": {
      "city": "Jakarta Pusat",
      "province": "DKI Jakarta"
    },
    "recipient": {
      "name": "Ahmad Rizki",
      "city": "Bandung",
      "province": "Jawa Barat"
    },
    "estimatedDelivery": {
      "min": 3,
      "max": 5,
      "unit": "days",
      "estimatedDate": "2024-01-20"
    },
    "timeline": [
      {
        "status": "PENDING",
        "statusLabel": "Pesanan Dibuat",
        "description": "Pesanan telah dibuat, menunggu penjemputan kurir",
        "timestamp": "2024-01-15T10:30:00Z",
        "isCurrent": false
      },
      {
        "status": "PICKED_UP",
        "statusLabel": "Paket Diambil",
        "description": "Paket telah diambil oleh kurir",
        "timestamp": "2024-01-15T14:00:00Z",
        "location": "Jakarta Pusat",
        "isCurrent": false
      },
      {
        "status": "IN_TRANSIT",
        "statusLabel": "Dalam Pengiriman",
        "description": "Paket sedang dalam perjalanan menuju kota tujuan",
        "timestamp": "2024-01-15T20:00:00Z",
        "location": "Jakarta Sorting Center",
        "isCurrent": false
      },
      {
        "status": "IN_TRANSIT",
        "statusLabel": "Tiba di Kota Tujuan",
        "description": "Paket telah tiba di sorting center kota tujuan",
        "timestamp": "2024-01-16T08:00:00Z",
        "location": "Bandung Sorting Center",
        "isCurrent": true
      }
    ],
    "progress": 60,
    "lastUpdate": "2024-01-16T08:00:00Z"
  }
}
```

---

### 5. Update Shipment Status

**PUT** `/shipments/{shipmentId}/status`

Update shipment status (Internal/Admin/Webhook).

#### Request

```http
PUT /shipments/shp_abcdefgh123456/status
Content-Type: application/json
Authorization: Bearer {token}
X-Internal-Request: true
```

```json
{
  "status": "DELIVERED",
  "description": "Package delivered to recipient",
  "timestamp": "2024-01-18T14:30:00Z",
  "location": "Bandung",
  "proofOfDelivery": {
    "imageUrl": "https://storage.example.com/pod/shp_abc123.jpg",
    "recipientName": "Ahmad Rizki",
    "recipientRelation": "Owner",
    "notes": "Received in good condition"
  }
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "shipmentId": "shp_abcdefgh123456",
    "trackingNumber": "JNE1234567890",
    "status": "DELIVERED",
    "deliveredAt": "2024-01-18T14:30:00Z",
    "proofOfDelivery": {
      "imageUrl": "https://storage.example.com/pod/shp_abc123.jpg",
      "recipientName": "Ahmad Rizki",
      "recipientRelation": "Owner",
      "notes": "Received in good condition"
    },
    "updatedAt": "2024-01-18T14:30:00Z"
  }
}
```

---

### 6. List Shipments (Vendor)

**GET** `/shipments`

List shipments for vendor with filtering and pagination.

#### Request

```http
GET /shipments?page=1&limit=20&status=IN_TRANSIT&startDate=2024-01-01&endDate=2024-01-31
Authorization: Bearer {token}
```

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| page | integer | no | Page number (default: 1) |
| limit | integer | no | Items per page (default: 20, max: 100) |
| status | string | no | Filter by status |
| courierCode | string | no | Filter by courier |
| trackingNumber | string | no | Search by tracking number |
| orderId | string | no | Filter by order ID |
| startDate | date | no | Filter from date |
| endDate | date | no | Filter to date |
| sort | string | no | Sort field (default: -createdAt) |

#### Response

```json
{
  "success": true,
  "data": {
    "shipments": [
      {
        "shipmentId": "shp_abcdefgh123456",
        "orderId": "ord_123456789",
        "trackingNumber": "JNE1234567890",
        "courier": {
          "code": "jne",
          "name": "JNE",
          "service": "REG"
        },
        "status": "IN_TRANSIT",
        "recipient": {
          "name": "Ahmad Rizki",
          "city": "Bandung"
        },
        "cost": {
          "total": 20500
        },
        "estimatedDelivery": "2024-01-20",
        "createdAt": "2024-01-15T10:30:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "totalItems": 45,
      "totalPages": 3,
      "hasNextPage": true,
      "hasPrevPage": false
    },
    "summary": {
      "total": 45,
      "pending": 10,
      "inTransit": 25,
      "delivered": 8,
      "returned": 2
    }
  }
}
```

---

### 7. Request Pickup

**POST** `/shipments/{shipmentId}/pickup`

Request courier pickup for shipment.

#### Request

```http
POST /shipments/shp_abcdefgh123456/pickup
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "pickupTime": {
    "date": "2024-01-16",
    "timeStart": "09:00",
    "timeEnd": "17:00"
  },
  "pickupAddress": {
    "name": "Toko Elektronik Jaya",
    "phone": "081234567890",
    "address": "Jl. Tanah Abang Blok A No. 15",
    "district": "Tanah Abang",
    "city": "Jakarta Pusat",
    "postalCode": "10260"
  },
  "notes": "Please call before pickup",
  "itemsCount": 1,
  "estimatedWeight": 1500
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "shipmentId": "shp_abcdefgh123456",
    "pickupRequestId": "pkp_xyz789",
    "status": "SCHEDULED",
    "pickupTime": {
      "date": "2024-01-16",
      "timeStart": "09:00",
      "timeEnd": "17:00"
    },
    "pickupAddress": {
      "address": "Jl. Tanah Abang Blok A No. 15, Tanah Abang, Jakarta Pusat 10260"
    },
    "courierInfo": {
      "name": null,
      "phone": null,
      "assigned": false
    },
    "createdAt": "2024-01-15T16:00:00Z"
  }
}
```

---

### 8. Cancel Shipment

**POST** `/shipments/{shipmentId}/cancel`

Cancel a pending shipment.

#### Request

```http
POST /shipments/shp_abcdefgh123456/cancel
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "reason": "Order cancelled by customer",
  "refundShipping": true
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "shipmentId": "shp_abcdefgh123456",
    "trackingNumber": "JNE1234567890",
    "status": "CANCELLED",
    "cancelledAt": "2024-01-15T17:00:00Z",
    "reason": "Order cancelled by customer",
    "refund": {
      "shippingCost": 12000,
      "insurance": 7500,
      "total": 19500,
      "status": "PROCESSING"
    }
  }
}
```

---

### 9. Get Shipping Zones

**GET** `/shipping/zones`

Get available shipping zones and coverage.

#### Request

```http
GET /shipping/zones?vendorId=vnd_987654321
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "zones": [
      {
        "id": "zone_1",
        "name": "Jabodetabek",
        "description": "Jakarta, Bogor, Depok, Tangerang, Bekasi",
        "provinces": ["DKI Jakarta", "Jawa Barat"],
        "cities": ["Jakarta Pusat", "Jakarta Utara", "Jakarta Barat", "Jakarta Selatan", "Jakarta Timur", "Bogor", "Depok", "Tangerang", "Bekasi"],
        "couriers": ["jne", "sicepat", "pos", "jnt", "anteraja"],
        "estimatedDelivery": {
          "min": 1,
          "max": 2,
          "unit": "days"
        },
        "isActive": true
      },
      {
        "id": "zone_2",
        "name": "Jawa Barat",
        "description": "West Java Province",
        "provinces": ["Jawa Barat"],
        "cities": ["Bandung", "Bogor", "Cimahi", "Sukabumi", "Bekasi", "Depok", "Cirebon"],
        "couriers": ["jne", "sicepat", "pos", "jnt", "anteraja"],
        "estimatedDelivery": {
          "min": 1,
          "max": 3,
          "unit": "days"
        },
        "isActive": true
      },
      {
        "id": "zone_3",
        "name": "Jawa Tengah",
        "description": "Central Java Province",
        "provinces": ["Jawa Tengah"],
        "cities": ["Semarang", "Solo", "Pekalongan", "Tegal", "Salatiga"],
        "couriers": ["jne", "sicepat", "pos", "jnt"],
        "estimatedDelivery": {
          "min": 2,
          "max": 4,
          "unit": "days"
        },
        "isActive": true
      },
      {
        "id": "zone_4",
        "name": "Jawa Timur",
        "description": "East Java Province",
        "provinces": ["Jawa Timur"],
        "cities": ["Surabaya", "Malang", "Sidoarjo", "Gresik", "Kediri"],
        "couriers": ["jne", "sicepat", "pos", "jnt"],
        "estimatedDelivery": {
          "min": 3,
          "max": 5,
          "unit": "days"
        },
        "isActive": true
      },
      {
        "id": "zone_5",
        "name": "Bali & Nusa Tenggara",
        "description": "Bali, West Nusa Tenggara, East Nusa Tenggara",
        "provinces": ["Bali", "Nusa Tenggara Barat", "Nusa Tenggara Timur"],
        "cities": ["Denpasar", "Mataram", "Kupang"],
        "couriers": ["jne", "pos"],
        "estimatedDelivery": {
          "min": 4,
          "max": 7,
          "unit": "days"
        },
        "isActive": true
      },
      {
        "id": "zone_6",
        "name": "Kalimantan",
        "description": "All Kalimantan Provinces",
        "provinces": ["Kalimantan Barat", "Kalimantan Tengah", "Kalimantan Selatan", "Kalimantan Timur", "Kalimantan Utara"],
        "cities": ["Pontianak", "Banjarmasin", "Samarinda", "Balikpapan", "Tarakan"],
        "couriers": ["jne", "pos"],
        "estimatedDelivery": {
          "min": 5,
          "max": 10,
          "unit": "days"
        },
        "isActive": true
      },
      {
        "id": "zone_7",
        "name": "Sulawesi",
        "description": "All Sulawesi Provinces",
        "provinces": ["Sulawesi Utara", "Sulawesi Tengah", "Sulawesi Selatan", "Sulawesi Tenggara", "Gorontalo", "Sulawesi Barat"],
        "cities": ["Makassar", "Manado", "Palu", "Kendari", "Gorontalo"],
        "couriers": ["jne", "pos"],
        "estimatedDelivery": {
          "min": 5,
          "max": 10,
          "unit": "days"
        },
        "isActive": true
      },
      {
        "id": "zone_8",
        "name": "Papua & Maluku",
        "description": "Papua, West Papua, Maluku, North Maluku",
        "provinces": ["Papua", "Papua Barat", "Maluku", "Maluku Utara"],
        "cities": ["Jayapura", "Sorong", "Ambon", "Ternate"],
        "couriers": ["jne", "pos"],
        "estimatedDelivery": {
          "min": 7,
          "max": 14,
          "unit": "days"
        },
        "isActive": true
      }
    ],
    "totalZones": 8
  }
}
```

---

### 10. Courier Webhook (RajaOngkir/External)

**POST** `/shipping/webhook/courier`

Receive shipping status updates from courier systems.

#### Request

```http
POST /shipping/webhook/courier
Content-Type: application/json
X-Webhook-Signature: {signature}
```

```json
{
  "event": "tracking_update",
  "courier": "jne",
  "tracking_number": "JNE1234567890",
  "timestamp": "2024-01-16T08:00:00Z",
  "status": {
    "code": "IN_TRANSIT",
    "description": "Package arrived at destination sorting center",
    "location": "Bandung Sorting Center"
  },
  "additional_info": {
    "next_location": "Bandung Delivery Hub",
    "estimated_delivery": "2024-01-18"
  }
}
```

#### Response

```json
{
  "success": true,
  "message": "Webhook processed successfully",
  "data": {
    "trackingNumber": "JNE1234567890",
    "processed": true,
    "shipmentId": "shp_abcdefgh123456",
    "newStatus": "IN_TRANSIT",
    "notificationsSent": 2
  }
}
```

---

### 11. Get Courier List

**GET** `/couriers`

Get list of available couriers and their services.

#### Request

```http
GET /couriers
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "couriers": [
      {
        "code": "jne",
        "name": "JNE",
        "logo": "https://storage.example.com/couriers/jne.png",
        "services": [
          {
            "code": "REG",
            "name": "JNE Regular",
            "description": "Pengiriman reguler 3-5 hari",
            "etd": "3-5 hari",
            "features": ["tracking", "insurance"]
          },
          {
            "code": "YES",
            "name": "JNE YES",
            "description": "Yakin Esok Sampai (1 hari)",
            "etd": "1 hari",
            "features": ["tracking", "insurance", "guaranteed"]
          },
          {
            "code": "OKE",
            "name": "JNE OKE",
            "description": "Ekonomi 5-7 hari",
            "etd": "5-7 hari",
            "features": ["tracking"]
          }
        ],
        "coverage": "nationwide",
        "isActive": true
      },
      {
        "code": "sicepat",
        "name": "SiCepat",
        "logo": "https://storage.example.com/couriers/sicepat.png",
        "services": [
          {
            "code": "REG",
            "name": "SiCepat Regular",
            "description": "Pengiriman reguler 2-3 hari",
            "etd": "2-3 hari",
            "features": ["tracking", "insurance"]
          },
          {
            "code": "BEST",
            "name": "SiCepat BEST",
            "description": "Besok Sampai (1 hari)",
            "etd": "1 hari",
            "features": ["tracking", "insurance", "guaranteed"]
          },
          {
            "code": "SIUNT",
            "name": "SiCepat SiUntung",
            "description": "Ekonomi 3-5 hari",
            "etd": "3-5 hari",
            "features": ["tracking"]
          }
        ],
        "coverage": "nationwide",
        "isActive": true
      },
      {
        "code": "jnt",
        "name": "J&T Express",
        "logo": "https://storage.example.com/couriers/jnt.png",
        "services": [
          {
            "code": "EZ",
            "name": "J&T EZ",
            "description": "Regular Service 2-3 hari",
            "etd": "2-3 hari",
            "features": ["tracking", "insurance"]
          }
        ],
        "coverage": "nationwide",
        "isActive": true
      },
      {
        "code": "pos",
        "name": "POS Indonesia",
        "logo": "https://storage.example.com/couriers/pos.png",
        "services": [
          {
            "code": "Paketpos",
            "name": "Paket Pos Regular",
            "description": "Regular 4-6 hari",
            "etd": "4-6 hari",
            "features": ["tracking"]
          },
          {
            "code": "Express",
            "name": "Paket Pos Express",
            "description": "Express 2-3 hari",
            "etd": "2-3 hari",
            "features": ["tracking", "insurance"]
          }
        ],
        "coverage": "nationwide",
        "isActive": true
      },
      {
        "code": "anteraja",
        "name": "AnterAja",
        "logo": "https://storage.example.com/couriers/anteraja.png",
        "services": [
          {
            "code": "REG",
            "name": "AnterAja Regular",
            "description": "Regular Service 3-4 hari",
            "etd": "3-4 hari",
            "features": ["tracking", "insurance"]
          },
          {
            "code": "SDS",
            "name": "AnterAja Same Day",
            "description": "Same Day Service",
            "etd": "1 hari",
            "features": ["tracking", "insurance", "guaranteed"]
          }
        ],
        "coverage": "nationwide",
        "isActive": true
      }
    ],
    "totalCouriers": 5
  }
}
```

---

### 12. Shipping Address Validation

**POST** `/shipping/validate-address`

Validate shipping address and get city ID.

#### Request

```http
POST /shipping/validate-address
Content-Type: application/json
Authorization: Bearer {token}
```

```json
{
  "address": "Jl. Merdeka No. 45, Bandung Kulon, Bandung, Jawa Barat",
  "postalCode": "40122"
}
```

#### Response

```json
{
  "success": true,
  "data": {
    "isValid": true,
    "address": {
      "street": "Jl. Merdeka No. 45",
      "district": "Bandung Kulon",
      "city": "Bandung",
      "cityId": "444",
      "province": "Jawa Barat",
      "provinceId": "9",
      "postalCode": "40122",
      "country": "Indonesia"
    },
    "coordinates": {
      "latitude": -6.9147,
      "longitude": 107.6098
    },
    "suggestions": []
  }
}
```

---

### 13. Get Shipping Statistics (Vendor)

**GET** `/shipping/statistics`

Get shipping statistics for vendor dashboard.

#### Request

```http
GET /shipping/statistics?period=month&startDate=2024-01-01&endDate=2024-01-31
Authorization: Bearer {token}
```

#### Response

```json
{
  "success": true,
  "data": {
    "period": "2024-01",
    "overview": {
      "totalShipments": 156,
      "totalCost": 2450000,
      "averageCost": 15705,
      "averageDeliveryTime": 3.2
    },
    "byStatus": {
      "pending": 12,
      "inTransit": 28,
      "delivered": 110,
      "returned": 4,
      "cancelled": 2
    },
    "byCourier": [
      {
        "courier": "JNE",
        "count": 65,
        "percentage": 41.67,
        "avgCost": 14500,
        "avgDeliveryTime": 3.5
      },
      {
        "courier": "SiCepat",
        "count": 45,
        "percentage": 28.85,
        "avgCost": 12500,
        "avgDeliveryTime": 2.8
      },
      {
        "courier": "J&T",
        "count": 30,
        "percentage": 19.23,
        "avgCost": 13000,
        "avgDeliveryTime": 3.0
      },
      {
        "courier": "POS",
        "count": 16,
        "percentage": 10.26,
        "avgCost": 11000,
        "avgDeliveryTime": 4.5
      }
    ],
    "deliveryPerformance": {
      "onTime": 92,
      "late": 18,
      "onTimeRate": 83.64
    },
    "zones": [
      {
        "zone": "Jabodetabek",
        "count": 45,
        "avgDeliveryTime": 1.5
      },
      {
        "zone": "Jawa Barat",
        "count": 35,
        "avgDeliveryTime": 2.3
      },
      {
        "zone": "Jawa Tengah",
        "count": 28,
        "avgDeliveryTime": 3.5
      },
      {
        "zone": "Jawa Timur",
        "count": 30,
        "avgDeliveryTime": 4.2
      },
      {
        "zone": "Other",
        "count": 18,
        "avgDeliveryTime": 6.5
      }
    ],
    "trend": [
      {
        "date": "2024-01-01",
        "shipments": 5,
        "cost": 75000
      }
    ]
  }
}
```

---

## Shipment Status Values

| Status | Description |
|--------|-------------|
| PENDING | Shipment created, awaiting pickup |
| PICKED_UP | Package picked up by courier |
| IN_TRANSIT | Package in transit to destination |
| OUT_FOR_DELIVERY | Package out for delivery |
| DELIVERED | Package delivered successfully |
| FAILED_DELIVERY | Delivery attempt failed |
| RETURNED | Package returned to sender |
| CANCELLED | Shipment cancelled |
| LOST | Package lost in transit |
| DAMAGED | Package damaged |

---

## Error Codes

| Code | Description |
|------|-------------|
| SHIPPING_001 | Invalid origin address |
| SHIPPING_002 | Invalid destination address |
| SHIPPING_003 | Courier service not available |
| SHIPPING_004 | Shipment not found |
| SHIPPING_005 | Cannot cancel shipment in current status |
| SHIPPING_006 | Pickup scheduling failed |
| SHIPPING_007 | Tracking number not found |
| SHIPPING_008 | Invalid tracking number format |
| SHIPPING_009 | Address validation failed |
| SHIPPING_010 | Weight/dimension exceeds limit |
| SHIPPING_011 | External API error (RajaOngkir) |
| SHIPPING_012 | Insurance claim required |

---

## gRPC Service Methods

### ShippingService

```protobuf
service ShippingService {
  // Calculate shipping cost
  rpc CalculateShipping(CalculateShippingRequest) returns (CalculateShippingResponse);
  
  // Create shipment
  rpc CreateShipment(CreateShipmentRequest) returns (CreateShipmentResponse);
  
  // Get shipment by order ID
  rpc GetShipmentByOrderId(GetShipmentByOrderIdRequest) returns (GetShipmentByOrderIdResponse);
  
  // Update shipment status
  rpc UpdateShipmentStatus(UpdateShipmentStatusRequest) returns (UpdateShipmentStatusResponse);
  
  // Reserve shipping (for checkout)
  rpc ReserveShipping(ReserveShippingRequest) returns (ReserveShippingResponse);
  
  // Confirm shipping (after payment)
  rpc ConfirmShipping(ConfirmShippingRequest) returns (ConfirmShippingResponse);
}
```

---

## Events Published

| Event | Description | Payload |
|-------|-------------|---------|
| shipment.created | New shipment created | `{shipmentId, orderId, trackingNumber}` |
| shipment.status_changed | Shipment status updated | `{shipmentId, oldStatus, newStatus, timestamp}` |
| shipment.delivered | Shipment delivered | `{shipmentId, orderId, deliveredAt, proofOfDelivery}` |
| shipment.failed | Delivery failed | `{shipmentId, orderId, reason, nextAttempt}` |
| shipment.returned | Shipment returned | `{shipmentId, orderId, reason}` |
| pickup.scheduled | Pickup scheduled | `{shipmentId, pickupDate, timeWindow}` |

---

## Integration: RajaOngkir API

### Configuration

```yaml
rajaongkir:
  base_url: "https://api.rajaongkir.com/starter"
  api_key: "${RAJAONGKIR_API_KEY}"
  timeout: 10000
  cache_ttl: 86400  # 24 hours for city data
```

### Supported Endpoints

| Endpoint | Purpose |
|----------|---------|
| /province | Get all provinces |
| /city | Get all cities |
| /cost | Calculate shipping cost |
| /waybill | Track shipment |

### Rate Limits

| Plan | Requests/Day |
|------|--------------|
| Starter | 1,000 |
| Basic | 5,000 |
| Pro | 100,000 |

---

## Caching Strategy

| Data | Cache Key | TTL | Invalidation |
|------|-----------|-----|--------------|
| Provinces | `shipping:provinces` | 7 days | Manual |
| Cities | `shipping:cities` | 7 days | Manual |
| Cost Calculation | `shipping:cost:{hash}` | 1 hour | Time-based |
| Tracking | `shipping:track:{trackingNumber}` | 5 minutes | Time-based |
| Courier List | `shipping:couriers` | 24 hours | Manual |

---

## Webhook Security

### Signature Verification

```javascript
const crypto = require('crypto');

function verifyWebhookSignature(payload, signature, secret) {
  const expectedSignature = crypto
    .createHmac('sha256', secret)
    .update(JSON.stringify(payload))
    .digest('hex');
  
  return crypto.timingSafeEqual(
    Buffer.from(signature),
    Buffer.from(expectedSignature)
  );
}
```
