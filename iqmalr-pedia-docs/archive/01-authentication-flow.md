# IqmalrPedia - Sequence Diagrams

## 📊 Authentication Flow

### 1. User Registration Flow

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│  Client │     │ Gateway │     │Auth Svc │     │   DB    │     │  Email  │
└────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘
     │               │               │               │               │
     │ POST /auth/register          │               │               │
     │──────────────>│               │               │               │
     │               │               │               │               │
     │               │ Validate request              │               │
     │               │───────────────>│               │               │
     │               │               │               │               │
     │               │               │ Check email exists             │
     │               │               │──────────────>│               │
     │               │               │               │               │
     │               │               │<──────────────│               │
     │               │               │  (not exists) │               │
     │               │               │               │               │
     │               │               │ Hash password │               │
     │               │               │─────────────┐ │               │
     │               │               │             │ │               │
     │               │               │<────────────┘ │               │
     │               │               │               │               │
     │               │               │ Create user   │               │
     │               │               │──────────────>│               │
     │               │               │               │               │
     │               │               │<──────────────│               │
     │               │               │  user_id      │               │
     │               │               │               │               │
     │               │               │ Generate verify token         │
     │               │               │─────────────┐ │               │
     │               │               │             │ │               │
     │               │               │<────────────┘ │               │
     │               │               │               │               │
     │               │               │ Store token   │               │
     │               │               │──────────────>│               │
     │               │               │               │               │
     │               │               │ Send verification email       │
     │               │               │──────────────────────────────>│
     │               │               │               │               │
     │               │               │<──────────────────────────────│
     │               │               │   (queued)    │               │
     │               │               │               │               │
     │               │ Publish user.registered event │               │
     │               │               │──────────────>│ (RabbitMQ)    │
     │               │               │               │               │
     │               │<──────────────│               │               │
     │               │  201 Created  │               │               │
     │               │               │               │               │
     │<──────────────│               │               │               │
     │   Response    │               │               │               │
     │               │               │               │               │
```

---

### 2. User Login Flow (with Brute Force Protection)

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│  Client │     │ Gateway │     │Auth Svc │     │   DB    │     │  Redis  │
└────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘
     │               │               │               │               │
     │ POST /auth/login             │               │               │
     │──────────────>│               │               │               │
     │               │               │               │               │
     │               │ Rate limit check              │               │
     │               │──────────────────────────────────────────────>│
     │               │               │               │               │
     │               │<──────────────────────────────────────────────│
     │               │   (allowed)   │               │               │
     │               │               │               │               │
     │               │ Check lockout status          │               │
     │               │───────────────>│               │               │
     │               │               │               │               │
     │               │               │ GET lockout:{email}          │
     │               │               │──────────────────────────────>│
     │               │               │               │               │
     │               │               │<──────────────────────────────│
     │               │               │  (not locked) │               │
     │               │               │               │               │
     │               │               │ Find user by email            │
     │               │               │──────────────>│               │
     │               │               │               │               │
     │               │               │<──────────────│               │
     │               │               │   user        │               │
     │               │               │               │               │
     │               │               │ Verify password               │
     │               │               │─────────────┐ │               │
     │               │               │             │ │               │
     │               │               │<────────────┘ │               │
     │               │               │               │               │
     │               │      [Password Valid?]        │               │
     │               │               │               │               │
     │               │      ┌────────┴────────┐      │               │
     │               │      │                 │      │               │
     │               │   [YES]             [NO]     │               │
     │               │      │                 │      │               │
     │               │      ▼                 ▼      │               │
     │               │   ┌───┴───┐      ┌────┴────┐ │               │
     │               │   │Success│      │ Failure │ │               │
     │               │   └───┬───┘      └────┬────┘ │               │
     │               │       │                │      │               │
     │               │       │                │ INCR login_attempts:{email}
     │               │       │                │─────────────────────>│
     │               │       │                │                      │
     │               │       │                │<─────────────────────│
     │               │       │                │   attempts++         │
     │               │       │                │                      │
     │               │       │      [attempts >= 5?]                 │
     │               │       │                │                      │
     │               │       │         ┌──────┴──────┐               │
     │               │       │      [YES]          [NO]              │
     │               │       │         │             │               │
     │               │       │         ▼             │               │
     │               │       │   SET lockout:{email}│               │
     │               │       │   TTL 15min          │               │
     │               │       │   ─────────────────>│               │
     │               │       │                      │               │
     │               │       │                      │               │
     │               │       ▼                      │               │
     │               │   Generate JWT               │               │
     │               │   ──────────┐                │               │
     │               │             │                │               │
     │               │   <─────────┘                │               │
     │               │                              │               │
     │               │   Store refresh token        │               │
     │               │   ─────────────────────────>│               │
     │               │                              │               │
     │               │   Clear login attempts       │               │
     │               │   DEL login_attempts:{email} │               │
     │               │   ─────────────────────────>│               │
     │               │                              │               │
     │               │   Update last_login_at       │               │
     │               │   ──────────────────────────>│               │
     │               │                              │               │
     │               │<─────────────│               │               │
     │               │ 200 + tokens │               │               │
     │               │              │               │               │
     │<──────────────│              │               │               │
     │   Response    │              │               │               │
     │               │              │               │               │
```

---

### 3. Token Refresh Flow

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│  Client │     │ Gateway │     │Auth Svc │     │  Redis  │
└────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘
     │               │               │               │
     │ POST /auth/refresh           │               │
     │ {refresh_token}              │               │
     │──────────────>│               │               │
     │               │               │               │
     │               │ Validate token format        │
     │               │───────────────>│               │
     │               │               │               │
     │               │               │ Hash token    │
     │               │               │─────────────┐ │
     │               │               │             │ │
     │               │               │<────────────┘ │
     │               │               │               │
     │               │               │ Check in Redis│
     │               │               │ GET refresh:{hash}
     │               │               │──────────────>│
     │               │               │               │
     │               │               │<──────────────│
     │               │               │ user_id       │
     │               │               │               │
     │               │      [Token Found?]          │
     │               │               │               │
     │               │      ┌────────┴────────┐      │
     │               │   [YES]             [NO]     │
     │               │      │                 │      │
     │               │      ▼                 ▼      │
     │               │   Generate        Return 401 │
     │               │   new tokens     TOKEN_      │
     │               │      │            BLACKLISTED│
     │               │      │                 │      │
     │               │      ▼                 │      │
     │               │   Invalidate old refresh     │
     │               │   DEL refresh:{old_hash}     │
     │               │   ─────────────────────────>│
     │               │                              │
     │               │   Store new refresh token    │
     │               │   SET refresh:{new_hash}     │
     │               │   ─────────────────────────>│
     │               │                              │
     │               │<─────────────│               │
     │               │ 200 + tokens │               │
     │               │              │               │
     │<──────────────│              │               │
     │   Response    │              │               │
     │               │              │               │
```

---

### 4. Logout Flow

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│  Client │     │ Gateway │     │Auth Svc │     │  Redis  │
└────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘
     │               │               │               │
     │ POST /auth/logout            │               │
     │ Authorization: Bearer <token>│               │
     │──────────────>│               │               │
     │               │               │               │
     │               │ Validate access token        │
     │               │───────────────>│               │
     │               │               │               │
     │               │               │ Extract JTI   │
     │               │               │─────────────┐ │
     │               │               │             │ │
     │               │               │<────────────┘ │
     │               │               │               │
     │               │               │ Add JTI to blacklist
     │               │               │ SET jti_blacklist:{jti}
     │               │               │ TTL = remaining_token_time
     │               │               │──────────────>│
     │               │               │               │
     │               │               │ Invalidate refresh token
     │               │               │ DEL refresh:{user_hash}
     │               │               │──────────────>│
     │               │               │               │
     │               │<─────────────│               │
     │               │ 200 OK       │               │
     │               │              │               │
     │<──────────────│              │               │
     │   Response    │              │               │
     │               │              │               │
```

---

### 5. Password Reset Flow

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│  Client │     │ Gateway │     │Auth Svc │     │   DB    │     │  Email  │
└────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘
     │               │               │               │               │
     │ POST /auth/forgot-password   │               │               │
     │ {email}       │               │               │               │
     │──────────────>│               │               │               │
     │               │               │               │               │
     │               │ Rate limit    │               │               │
     │               │───────────────>│               │               │
     │               │               │               │               │
     │               │               │ Find user by email            │
     │               │               │──────────────>│               │
     │               │               │               │               │
     │               │               │<──────────────│               │
     │               │      [User Found?]           │               │
     │               │               │               │               │
     │               │      ┌────────┴────────┐      │               │
     │               │   [YES]             [NO]     │               │
     │               │      │                 │      │               │
     │               │      ▼                 │      │               │
     │               │   Generate reset token │      │               │
     │               │   ───────────────┐     │      │               │
     │               │                  │     │      │               │
     │               │   <──────────────┘     │      │               │
     │               │                        │      │               │
     │               │   Store token in DB    │      │               │
     │               │   (hashed, expires)    │      │               │
     │               │   ─────────────────────>│      │               │
     │               │                        │      │               │
     │               │   Send reset email     │      │               │
     │               │   ──────────────────────────────────────────>│
     │               │                        │      │               │
     │               │<───────────────────────────────────────────│
     │               │                        │      │               │
     │<──────────────│ 200 OK (always success)│      │               │
     │   Response    │ (don't reveal if email exists)│               │
     │               │               │               │               │
     │               │               │               │               │
     │               │   [Later: User clicks link]  │               │
     │               │               │               │               │
     │ POST /auth/reset-password    │               │               │
     │ {token, new_password}        │               │               │
     │──────────────>│               │               │               │
     │               │               │               │               │
     │               │ Validate token│               │               │
     │               │───────────────>│               │               │
     │               │               │               │               │
     │               │               │ Find token in DB              │
     │               │               │──────────────>│               │
     │               │               │               │               │
     │               │               │<──────────────│               │
     │               │               │               │               │
     │               │      [Valid & Not Expired?]  │               │
     │               │               │               │               │
     │               │      ┌────────┴────────┐      │               │
     │               │   [YES]             [NO]     │               │
     │               │      │                 │      │               │
     │               │      ▼                 ▼      │               │
     │               │   Hash new pwd    Return 400 │               │
     │               │   Update password  TOKEN_    │               │
     │               │   ───────────────>│ EXPIRED  │               │
     │               │                    │          │               │
     │               │   Mark token used  │          │               │
     │               │   ───────────────>│          │               │
     │               │                    │          │               │
     │               │<──────────────────│          │               │
     │               │ 200 OK            │          │               │
     │               │                    │          │               │
     │<──────────────│                    │          │               │
     │   Response    │                    │          │               │
     │               │                    │          │               │
```

---

## 🔐 JWT Token Structure

### Access Token Payload

```json
{
  "sub": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "role": "customer",
  "jti": "unique-jwt-id-123",
  "iat": 1705576800,
  "exp": 1705577700
}
```

### Token Flow Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                         JWT Token Flow                               │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Login                                                              │
│   ─────                                                              │
│   ┌─────────┐     ┌──────────────────────────────────┐              │
│   │  User   │ ──> │ Access Token (15 min)            │              │
│   │         │     │ - sub: user_id                   │              │
│   │         │     │ - role: customer/vendor/admin    │              │
│   │         │     │ - jti: unique id (for blacklist) │              │
│   │         │     └──────────────────────────────────┘              │
│   │         │     ┌──────────────────────────────────┐              │
│   │         │ ──> │ Refresh Token (30 days)          │              │
│   │         │     │ - Hashed & stored in Redis       │              │
│   │         │     │ - Linked to user_id              │              │
│   └─────────┘     └──────────────────────────────────┘              │
│                                                                      │
│                                                                      │
│   Token Usage                                                        │
│   ───────────                                                        │
│   ┌─────────┐     ┌─────────┐     ┌──────────────────────────┐     │
│   │ Client  │ ──> │ API     │ ──> │ 1. Verify JWT signature  │     │
│   │         │     │ Gateway │     │ 2. Check exp (expiry)    │     │
│   │ Bearer  │     │         │     │ 3. Check jti in Redis    │     │
│   │ <token> │     │         │     │    (blacklist check)     │     │
│   └─────────┘     └─────────┘     │ 4. Extract user info     │     │
│                                    └──────────────────────────┘     │
│                                                                      │
│                                                                      │
│   Token Refresh                                                      │
│   ──────────────                                                     │
│   ┌─────────┐     ┌─────────────────────────────────────────────┐   │
│   │ Client  │ ──> │ POST /auth/refresh                          │   │
│   │         │     │ Body: { refresh_token }                     │   │
│   └─────────┘     └─────────────────────────────────────────────┘   │
│                           │                                          │
│                           ▼                                          │
│                    ┌──────────────────────────────────────────┐     │
│                    │ 1. Validate refresh token               │     │
│                    │ 2. Check hash in Redis                  │     │
│                    │ 3. Invalidate old refresh token         │     │
│                    │ 4. Generate new access + refresh tokens │     │
│                    │ 5. Store new refresh token in Redis     │     │
│                    │ 6. Return new tokens                     │     │
│                    └──────────────────────────────────────────┘     │
│                                                                      │
│                                                                      │
│   Logout                                                             │
│   ───────                                                            │
│   ┌─────────┐     ┌─────────────────────────────────────────────┐   │
│   │ Client  │ ──> │ POST /auth/logout                           │   │
│   │         │     │ 1. Extract jti from access token            │   │
│   │         │     │ 2. Add jti to Redis blacklist               │   │
│   │         │     │    TTL = remaining access token lifetime    │   │
│   │         │     │ 3. Delete refresh token from Redis          │   │
│   └─────────┘     └─────────────────────────────────────────────┘   │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 🛡️ Security Considerations

### 1. Brute Force Protection

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Brute Force Protection                            │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Redis Keys:                                                        │
│   ────────────                                                       │
│   login_attempts:{email}  → Counter of failed attempts              │
│   lockout:{email}         → Lock flag with TTL                      │
│                                                                      │
│   Flow:                                                              │
│   ──────                                                             │
│   1. Check lockout:{email} exists                                    │
│      └─> If exists: Return 423 ACCOUNT_LOCKED                       │
│                                                                      │
│   2. Validate credentials                                            │
│      ├─> Success: Clear login_attempts, proceed                     │
│      └─> Failure: INCR login_attempts:{email}                       │
│                   └─> If attempts >= 5:                              │
│                       SET lockout:{email} TTL=15min                  │
│                       DEL login_attempts:{email}                     │
│                       Return 423 ACCOUNT_LOCKED                      │
│                                                                      │
│   Limits:                                                            │
│   ───────                                                            │
│   - Max attempts: 5                                                  │
│   - Lockout duration: 15 minutes                                     │
│   - Attempt window: 10 minutes (TTL of counter)                      │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### 2. Token Blacklist Flow

```
┌─────────────────────────────────────────────────────────────────────┐
│                      Token Blacklist Flow                            │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   On Logout:                                                         │
│   ───────────                                                        │
│   ┌────────────────────────────────────────────────────────────┐    │
│   │ 1. Decode access token (without verification)             │    │
│   │ 2. Extract jti (JWT ID)                                   │    │
│   │ 3. Calculate remaining TTL: exp - now                     │    │
│   │ 4. SET jti_blacklist:{jti} = 1                            │    │
│   │    TTL = remaining TTL                                     │    │
│   └────────────────────────────────────────────────────────────┘    │
│                                                                      │
│   On Every Request:                                                  │
│   ─────────────────                                                  │
│   ┌────────────────────────────────────────────────────────────┐    │
│   │ 1. Verify JWT signature                                    │    │
│   │ 2. Check exp claim                                         │    │
│   │ 3. GET jti_blacklist:{jti}                                 │    │
│   │    └─> If exists: Reject with 401 TOKEN_BLACKLISTED        │    │
│   │ 4. Proceed with request                                    │    │
│   └────────────────────────────────────────────────────────────┘    │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Next:** [02-checkout-payment-flow.md](./02-checkout-payment-flow.md)
