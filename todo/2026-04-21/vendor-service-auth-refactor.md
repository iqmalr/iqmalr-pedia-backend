# Vendor Service Auth Refactor

**Date:** 2026-04-21
**Priority:** P1 — konsistensi auth antar semua service
**Scope:** `services/vendor-service/`
**Reference:** `services/product-service/` (standard pattern)

---

## 1. Problem

Vendor-service tidak punya auth middleware layer. Auth dilakukan inline di handler:
- `bearerClaims()`, `requireVendor()`, `requirePlatformAdmin()` — helper method di handler
- Token extraction manual di setiap handler method
- Role check hardcoded: `if claims.Role != "vendor"`
- Route file tidak menunjukkan endpoint mana yang protected

Semua service lain (product, media, notification, promotion, shipping) pakai pattern:
```
routes.go → RequireAuth middleware → RequireRole middleware → handler (baca context)
```

---

## 2. Tasks

### Task 1: Add `BearerToken()` helper ke `pkg/jwt/jwt.go`
- [ ] Tambah fungsi `BearerToken(authHeader string) string`
- [ ] Extract "Bearer xxx" → return "xxx"
- [ ] Match pattern dari `product-service/pkg/jwt/jwt.go`

### Task 2: Create `RequireAuth` middleware
- [ ] Buat file `pkg/middleware/auth.go`
- [ ] `RequireAuth(secret string) gin.HandlerFunc`
- [ ] Extract Bearer token dari Authorization header
- [ ] Validate JWT via `pkg/jwt`
- [ ] Set context: `user_id` (uuid.UUID), `user_email` (string), `user_role` (string)
- [ ] Return 401 jika token missing/invalid

### Task 3: Create `RequireRole` middleware
- [ ] Tambah di `pkg/middleware/auth.go` atau file terpisah
- [ ] `RequireRole(roles ...string) gin.HandlerFunc`
- [ ] Check `c.GetString("user_role")` terhadap allowed roles
- [ ] Return 403 jika role tidak match

### Task 4: Register middleware di routes
- [ ] Import middleware package di routes/server
- [ ] Endpoint public (GET vendor by ID, etc.) — tanpa middleware
- [ ] Endpoint vendor — `RequireAuth` + `RequireRole("vendor")`
- [ ] Endpoint admin — `RequireAuth` + `RequireRole("admin")`
- [ ] Endpoint internal — tetap pakai `RequireInternalToken`

### Task 5: Refactor handlers
- [ ] Hapus `bearerClaims()` helper method
- [ ] Hapus `requireVendor()` helper method
- [ ] Hapus `requirePlatformAdmin()` helper method
- [ ] Ganti semua `claims.Subject` → `c.GetString("user_id")`
- [ ] Ganti semua `claims.Email` → `c.GetString("user_email")`
- [ ] Ganti semua `claims.Role` → `c.GetString("user_role")`
- [ ] Pastikan UUID parsing dari `c.GetString("user_id")` di handler yang butuh `uuid.UUID`

### Task 6: Verify & test
- [ ] `go build ./...` sukses
- [ ] Semua route terproteksi sesuai requirement
- [ ] Tidak ada handler yang masih manual extract token
- [ ] Pattern match dengan product-service

---

## 3. Dependency Graph

```
Task 1 (jwt helper)  ──┐
                        ├──→ Task 4 (routes) ──→ Task 5 (handlers) ──→ Task 6 (verify)
Task 2 (RequireAuth) ──┤
Task 3 (RequireRole) ──┘
```

Task 1, 2, 3 bisa parallel. Task 4 depends on 2+3. Task 5 depends on 4. Task 6 last.

---

## 4. Context Keys (Standard)

| Key | Type | Source |
|-----|------|--------|
| `user_id` | `string` (UUID) | JWT Subject |
| `user_email` | `string` | JWT Email claim |
| `user_role` | `string` | JWT Role claim |

---

## 5. Acceptance Criteria

- [ ] Vendor-service auth pattern identical dengan product-service
- [ ] `routes.go` jelas menunjukkan endpoint mana yang protected dan role apa
- [ ] Zero inline auth logic di handler layer
- [ ] `go build ./...` pass
- [ ] Existing API behavior tidak berubah (backward compatible)
