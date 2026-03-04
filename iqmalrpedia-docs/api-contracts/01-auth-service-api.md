# IqmalrPedia - Auth Service API Contract

## Service Information


| Property     | Value                                           |
| ------------ | ----------------------------------------------- |
| Service Name | Auth Service                                    |
| Port         | 8082                                            |
| Base URL     | `/api/v1/auth`                                  |
| Description  | Authentication, Authorization, Token Management |


---

## Authentication

Sebagian besar endpoint memerlukan Bearer token authentication.

```
Authorization: Bearer <access_token>
```

---

## Standard Response Format

### Success Response

```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": { ... },
  "meta": {
    "request_id": "uuid",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message",
    "details": []
  },
  "meta": {
    "request_id": "uuid",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

---

## Error Codes


| Code                  | HTTP Status | Description                   |
| --------------------- | ----------- | ----------------------------- |
| `VALIDATION_ERROR`    | 400         | Request validation failed     |
| `UNAUTHORIZED`        | 401         | Authentication required       |
| `TOKEN_EXPIRED`       | 401         | Access token has expired      |
| `TOKEN_BLACKLISTED`   | 401         | Token has been revoked        |
| `FORBIDDEN`           | 403         | Insufficient permissions      |
| `NOT_FOUND`           | 404         | Resource not found            |
| `CONFLICT`            | 409         | Resource already exists       |
| `ACCOUNT_LOCKED`      | 423         | Account is temporarily locked |
| `INVALID_CREDENTIALS` | 401         | Wrong email or password       |
| `EMAIL_NOT_VERIFIED`  | 403         | Email needs verification      |
| `TOO_MANY_REQUESTS`   | 429         | Rate limit exceeded           |


---

## Endpoints

### 1. Register User

Mendaftarkan user baru.

**Endpoint:** `POST /auth/register`

**Authentication:** None (Public)

**Request Headers:**

```
Content-Type: application/json
X-Request-ID: <uuid> (optional)
```

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "confirm_password": "SecurePass123!",
  "full_name": "John Doe",
  "role": "customer"
}
```

**Request Schema:**


| Field            | Type   | Required | Validation                                  |
| ---------------- | ------ | -------- | ------------------------------------------- |
| email            | string | Yes      | Valid email format, unique                  |
| password         | string | Yes      | Min 8 chars, uppercase, lowercase, number   |
| confirm_password | string | Yes      | Must match password                         |
| full_name        | string | Yes      | Min 3 chars, max 255 chars                  |
| role             | string | No       | One of: customer, vendor. Default: customer |


**Success Response (201 Created):**

```json
{
  "success": true,
  "message": "Registration successful. Please verify your email.",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "user@example.com",
      "full_name": "John Doe",
      "role": "customer",
      "is_verified": false,
      "created_at": "2025-01-18T10:00:00Z"
    }
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Error Response (409 Conflict):**

```json
{
  "success": false,
  "error": {
    "code": "CONFLICT",
    "message": "Email already registered",
    "details": [
      {
        "field": "email",
        "message": "This email is already in use"
      }
    ]
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!",
    "confirm_password": "SecurePass123!",
    "full_name": "John Doe"
  }'
```

---

### 2. Login

Login user dan mendapatkan access token.

**Endpoint:** `POST /auth/login`

**Authentication:** None (Public)

**Request Headers:**

```
Content-Type: application/json
X-Request-ID: <uuid> (optional)
X-Device-ID: <device_identifier> (optional)
```

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "remember_me": true
}
```

**Request Schema:**


| Field       | Type    | Required | Validation                  |
| ----------- | ------- | -------- | --------------------------- |
| email       | string  | Yes      | Valid email format          |
| password    | string  | Yes      | Min 1 char                  |
| remember_me | boolean | No       | Extend refresh token expiry |


**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "user@example.com",
      "full_name": "John Doe",
      "role": "customer",
      "is_verified": true,
      "avatar_url": "https://cdn.iqmalrpedia.com/avatars/user.jpg"
    },
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "token_type": "Bearer",
      "expires_in": 900
    }
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Error Response (423 Locked - Brute Force Protection):**

```json
{
  "success": false,
  "error": {
    "code": "ACCOUNT_LOCKED",
    "message": "Account temporarily locked due to multiple failed login attempts",
    "details": {
      "lock_duration_minutes": 15,
      "remaining_attempts": 0,
      "unlock_at": "2025-01-18T10:15:00Z"
    }
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Error Response (401 Unauthorized):**

```json
{
  "success": false,
  "error": {
    "code": "INVALID_CREDENTIALS",
    "message": "Invalid email or password",
    "details": {
      "remaining_attempts": 4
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
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'
```

---

### 3. Logout

Logout user dan invalidate tokens.

**Endpoint:** `POST /auth/logout`

**Authentication:** Required (Bearer Token)

**Request Headers:**

```
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Request Body:** None

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Logout successful",
  "data": null,
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/logout \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

### 4. Refresh Token

Mendapatkan access token baru menggunakan refresh token.

**Endpoint:** `POST /auth/refresh`

**Authentication:** Required (Refresh Token)

**Request Headers:**

```
Content-Type: application/json
```

**Request Body:**

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_in": 900
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Error Response (401 Unauthorized):**

```json
{
  "success": false,
  "error": {
    "code": "TOKEN_BLACKLISTED",
    "message": "Refresh token has been revoked"
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }'
```

---

### 5. Forgot Password

Request reset password link via email.

**Endpoint:** `POST /auth/forgot-password`

**Authentication:** None (Public)

**Request Body:**

```json
{
  "email": "user@example.com"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "If the email exists, a password reset link has been sent",
  "data": null,
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/forgot-password \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com"
  }'
```

---

### 6. Reset Password

Reset password menggunakan token dari email.

**Endpoint:** `POST /auth/reset-password`

**Authentication:** None (Public)

**Request Body:**

```json
{
  "token": "reset_token_from_email",
  "password": "NewSecurePass123!",
  "confirm_password": "NewSecurePass123!"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Password reset successful. Please login with your new password.",
  "data": null,
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Error Response (400 Bad Request):**

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid or expired reset token",
    "details": [
      {
        "field": "token",
        "message": "Token has expired"
      }
    ]
  },
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/reset-password \
  -H "Content-Type: application/json" \
  -d '{
    "token": "abc123resettoken",
    "password": "NewSecurePass123!",
    "confirm_password": "NewSecurePass123!"
  }'
```

---

### 7. Verify Email

Verifikasi email menggunakan token.

**Endpoint:** `POST /auth/verify-email`

**Authentication:** None (Public)

**Request Body:**

```json
{
  "token": "verification_token_from_email"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Email verified successfully",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "user@example.com",
      "is_verified": true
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
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/verify-email \
  -H "Content-Type: application/json" \
  -d '{
    "token": "abc123verificationtoken"
  }'
```

---

### 8. Resend Verification

Kirim ulang email verifikasi.

**Endpoint:** `POST /auth/resend-verification`

**Authentication:** None (Public)

**Request Body:**

```json
{
  "email": "user@example.com"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "If the email exists and is not verified, a verification email has been sent",
  "data": null,
  "meta": {
    "request_id": "req_550e8400-e29b-41d4-a716-446655440000",
    "timestamp": "2025-01-18T10:00:00Z"
  }
}
```

**Example:**

```bash
curl -X POST https://api.iqmalrpedia.com/api/v1/auth/resend-verification \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com"
  }'
```

---

### 9. Get Current User

Mendapatkan informasi user yang sedang login.

**Endpoint:** `GET /auth/me`

**Authentication:** Required (Bearer Token)

**Request Headers:**

```
Authorization: Bearer <access_token>
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "user@example.com",
      "full_name": "John Doe",
      "role": "customer",
      "is_verified": true,
      "is_active": true,
      "avatar_url": "https://cdn.iqmalrpedia.com/avatars/user.jpg",
      "created_at": "2025-01-18T10:00:00Z",
      "last_login_at": "2025-01-18T15:00:00Z"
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
curl -X GET https://api.iqmalrpedia.com/api/v1/auth/me \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## JWT Token Format

### Access Token Payload

```json
{
  "sub": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "role": "customer",
  "jti": "unique_token_id",
  "iat": 1705576800,
  "exp": 1705577700
}
```

### Token Headers

```
{
  "alg": "HS256",
  "typ": "JWT"
}
```

### Token Expiration


| Token Type          | Expiration | Notes                          |
| ------------------- | ---------- | ------------------------------ |
| Access Token        | 15 minutes | Short-lived for security       |
| Refresh Token       | 30 days    | Can be revoked                 |
| Remember Me Refresh | 90 days    | Extended with remember_me flag |


---

## Rate Limiting


| Endpoint                       | Limit       | Window     |
| ------------------------------ | ----------- | ---------- |
| POST /auth/login               | 5 attempts  | 10 minutes |
| POST /auth/register            | 5 requests  | 1 hour     |
| POST /auth/forgot-password     | 3 requests  | 1 hour     |
| POST /auth/resend-verification | 3 requests  | 1 hour     |
| Other endpoints                | 60 requests | 1 minute   |


**Rate Limit Headers:**

```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 58
X-RateLimit-Reset: 1705577700
Retry-After: 600
```

---

## Security Headers

All responses include security headers:

```
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
X-XSS-Protection: 1; mode=block
Strict-Transport-Security: max-age=31536000; includeSubDomains
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Next:** [02-user-service-api.md](./02-user-service-api.md)