# Test Case & Unit Testing - Auth Service

Dokumen ini merangkum test case dan unit testing untuk `auth-service` sesuai **00-architecture-overview.md** (target coverage > 80%, tools: testing, testify).

---

## Cara Menjalankan Test

```bash
# Semua test
go test ./...

# Dengan coverage
go test ./... -coverprofile=coverage.out -covermode=atomic
go tool cover -html=coverage.out -o coverage.html

# Per paket
go test ./internal/service/... -v
go test ./internal/handler/... -v
go test ./pkg/jwt/... ./pkg/password/... ./pkg/tokenhash/... -v
```

---

## Ringkasan Test Case

### 1. Service Layer (`internal/service`)

| Test Case | Deskripsi |
|-----------|------------|
| **Register** | |
| `TestAuthService_Register_Success` | Registrasi berhasil: email valid, role customer, user baru. |
| `TestAuthService_Register_EmailExists` | Email sudah terdaftar → error `ErrEmailExists`. |
| `TestAuthService_Register_InvalidEmail` | Format email tidak valid → error `ErrInvalidCreds`. |
| `TestAuthService_Register_RoleVendorAndAdmin` | Role `vendor` dan `admin` tersimpan dengan benar. |
| `TestAuthService_Register_CreateError` | Error dari repository saat Create → error dikembalikan. |
| **Login** | |
| `TestAuthService_Login_Success` | Login berhasil: kredensial benar, token & user response. |
| `TestAuthService_Login_UserNotFound` | User tidak ada (pgx.ErrNoRows) → `ErrInvalidCreds`. |
| `TestAuthService_Login_UserInactive` | User tidak aktif → `ErrInvalidCreds`. |
| `TestAuthService_Login_WrongPassword` | Password salah → `ErrInvalidCreds`. |
| `TestAuthService_Login_WithDeviceInfo` | Login dengan device info (IP, User-Agent) → refresh token tercatat. |
| **GetUserFromAccessToken** | |
| `TestAuthService_GetUserFromAccessToken_Success` | Token valid → user response. |
| `TestAuthService_GetUserFromAccessToken_InvalidToken` | Token invalid → error. |
| `TestAuthService_GetUserFromAccessToken_UserInactive` | User inactive → error. |
| **Refresh** | |
| `TestAuthService_Refresh_Success` | Refresh token valid → access + refresh token baru. |
| `TestAuthService_Refresh_InvalidToken` | Token invalid/expired → `ErrInvalidRefresh`. |
| `TestAuthService_Refresh_NotFoundInDB` | Token tidak ada di DB → `ErrInvalidRefresh`. |
| `TestAuthService_Refresh_UserInactive` | User tidak aktif → `ErrInvalidRefresh`. |
| **Helpers** | |
| `Test_userToResponse` | Konversi domain User ke DTO UserResponse. |
| `Test_strPtr` | Helper string pointer (empty → nil). |
| `Test_isNotFound` | Deteksi pgx.ErrNoRows. |

### 2. Handler Layer (`internal/handler`)

| Test Case | Deskripsi |
|-----------|------------|
| **Register** | |
| `TestAuthHandler_Register_Success` | POST /register JSON valid → 201, success + user. |
| `TestAuthHandler_Register_InvalidJSON` | Body invalid → 400, VALIDATION_ERROR. |
| `TestAuthHandler_Register_EmailExists` | Email sudah ada → 409, CONFLICT. |
| **Login** | |
| `TestAuthHandler_Login_Success` | POST /login kredensial benar → 200, user + tokens. |
| `TestAuthHandler_Login_InvalidCredentials` | Kredensial salah → 401, INVALID_CREDENTIALS. |
| **Refresh** | |
| `TestAuthHandler_Refresh_Success` | POST /refresh token valid → 200, access_token + refresh_token. |
| `TestAuthHandler_Refresh_InvalidToken` | Token invalid → 401, TOKEN_BLACKLISTED. |
| **Me** | |
| `TestAuthHandler_Me_NoHeader` | Tanpa Authorization → 401, UNAUTHORIZED. |
| `TestAuthHandler_Me_InvalidHeaderFormat` | Header bukan "Bearer &lt;token&gt;" → 401. |
| `TestAuthHandler_Me_Success` | Authorization Bearer valid → 200, user. |
| **Lainnya** | |
| `TestAuthHandler_Logout` | POST /logout → 200, success. |
| `TestAuthHandler_ForgotPassword` | POST /forgot-password → 200. |
| `TestAuthHandler_ResetPassword_NotImplemented` | POST /reset-password → 501, NOT_IMPLEMENTED. |
| `TestAuthHandler_VerifyEmail_NotImplemented` | GET /verify-email → 501. |
| `TestAuthHandler_ResendVerification` | POST /resend-verification → 200. |
| **Validation** | |
| `Test_validationDetails_*` | Nil error, error biasa, validator.ValidationErrors → format details. |

### 3. Package `pkg/jwt`

| Test Case | Deskripsi |
|-----------|------------|
| `TestNewManager` | Inisialisasi manager & AccessExpirySeconds. |
| `TestParseExpiry_Success` | Parse string durasi (15m, 1h, 168h). |
| `TestParseExpiry_Invalid` | String invalid → error. |
| `TestManager_CreateAccessToken_Success` | Create access token berhasil. |
| `TestManager_CreateRefreshToken_Success` | Create refresh token berhasil. |
| `TestManager_ValidateAccessToken_RoundTrip` | Create lalu validate → claims benar. |
| `TestManager_ValidateAccessToken_Invalid` | Token invalid / wrong secret → error. |
| `TestManager_ValidateRefreshToken_RoundTrip` | Create lalu validate refresh token. |
| `TestManager_ValidateRefreshToken_Invalid` | Refresh token invalid → error. |
| `TestManager_AccessExpirySeconds` | Nilai expiry dalam detik. |

### 4. Package `pkg/password`

| Test Case | Deskripsi |
|-----------|------------|
| `TestHash_Success` | Hash password, hasil tidak sama dengan plain, bcrypt salt. |
| `TestHash_EmptyString` | Hash string kosong tidak error. |
| `TestCompare_Match` | Compare hash dengan plain yang benar → true. |
| `TestCompare_NoMatch` | Compare dengan plain salah / hash kosong → false. |
| `TestCompare_InvalidHash` | Hash bukan bcrypt valid → false (aman). |

### 5. Package `pkg/tokenhash`

| Test Case | Deskripsi |
|-----------|------------|
| `TestHash_Deterministic` | Input sama → output sama. |
| `TestHash_Length` | Output 64 karakter hex (SHA256). |
| `TestHash_DifferentInputDifferentOutput` | Input beda → output beda. |
| `TestHash_EmptyString` | SHA256 empty string known value. |

---

## Dependency untuk Testing

- **testify** (`assert`, `require`) untuk assertions.
- Repository & JWT di service di-mock via **interfaces** di `internal/service/interfaces.go` sehingga tidak butuh database/Redis saat unit test.

---

## Coverage

Target arsitektur: **Unit Test coverage > 80%**.

Setelah menambahkan test di atas, coverage per paket (contoh):

- `internal/service`: ~85%
- `internal/handler`: ~58%+ (HTTP + validation)
- `pkg/jwt`: ~89%
- `pkg/password`: ~83%
- `pkg/tokenhash`: 100%

Repository, config, cmd, server, dan domain saat ini tidak di-cover unit test (biasanya diuji lewat integration/E2E atau test terpisah).
