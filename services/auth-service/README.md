# Auth Service

Layanan autentikasi untuk IqmalrPedia. Port default: **8081**.

## Persyaratan

- Go 1.22+
- PostgreSQL (port 5433 untuk auth_db, atau sesuaikan di `.env`)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI (untuk menjalankan migrasi)
- [Air](https://github.com/air-verse/air) (opsional, untuk hot reload)

## Setup

### 1. Database

Buat database dan jalankan migrasi:

```bash
# Buat database (psql atau GUI)
createdb -U postgres auth_db
# Atau: psql -U postgres -c "CREATE DATABASE auth_db;"

# Install migrate CLI (contoh: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)

# Jalankan migrasi (dari direktori auth-service)
migrate -path migrations -database "postgres://postgres:PASSWORD@localhost:5433/auth_db?sslmode=disable" up
```

### 2. Environment

```bash
cp .env.example .env
# Edit .env: set DB_PASSWORD dan (opsional) JWT_ACCESS_SECRET, JWT_REFRESH_SECRET
```

## Menjalankan

### Cara 1: go run

```bash
cd services/auth-service
go run ./cmd
```

### Cara 2: Air (hot reload)

```bash
cd services/auth-service
go install github.com/air-verse/air@latest   # sekali saja
air
```

Service listen di **http://localhost:8081**.

## Endpoint

| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | /health | Liveness |
| GET | /ready | Readiness |
| POST | /api/v1/auth/register | Daftar user baru |
| POST | /api/v1/auth/login | Login, dapat access + refresh token |
| POST | /api/v1/auth/refresh | Tukar refresh token dengan token baru |
| GET | /api/v1/auth/me | User saat ini (butuh Bearer token) |
| POST | /api/v1/auth/logout | Logout (placeholder) |

## Contoh Request

### Register

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!",
    "confirm_password": "SecurePass123!",
    "full_name": "John Doe",
    "role": "customer"
  }'
```

Contoh response sukses (201):

```json
{
  "success": true,
  "message": "Registration successful. Please verify your email.",
  "data": {
    "user": {
      "id": "...",
      "email": "user@example.com",
      "full_name": "John Doe",
      "role": "customer",
      "is_verified": false,
      "created_at": "..."
    }
  },
  "meta": { "request_id": "...", "timestamp": "..." }
}
```

### Login

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!",
    "remember_me": true
  }'
```

Contoh response sukses (200):

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { "id": "...", "email": "user@example.com", "full_name": "John Doe", "role": "customer", "is_verified": false, "created_at": "...", "last_login_at": "..." },
    "tokens": {
      "access_token": "eyJ...",
      "refresh_token": "eyJ...",
      "token_type": "Bearer",
      "expires_in": 900
    }
  },
  "meta": { "request_id": "...", "timestamp": "..." }
}
```

### Me (dengan token)

```bash
curl -X GET http://localhost:8081/api/v1/auth/me \
  -H "Authorization: Bearer <access_token_dari_login>"
```

### Refresh token

```bash
curl -X POST http://localhost:8081/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{ "refresh_token": "<refresh_token_dari_login>" }'
```

## Struktur Proyek

```
auth-service/
├── cmd/
│   └── main.go
├── config/
│   └── config.go
├── internal/
│   ├── domain/
│   │   └── user.go
│   ├── dto/
│   │   ├── request.go
│   │   └── response.go
│   ├── handler/
│   │   ├── auth_handler.go
│   │   ├── response.go
│   │   ├── routes.go
│   │   └── validation.go
│   ├── repository/
│   │   ├── refresh_token_repository.go
│   │   └── user_repository.go
│   ├── server/
│   │   └── server.go
│   └── service/
│       └── auth_service.go
├── migrations/
│   ├── 000001_init_schema.up.sql
│   └── 000001_init_schema.down.sql
├── pkg/
│   ├── database/
│   │   └── database.go
│   ├── jwt/
│   │   └── jwt.go
│   ├── password/
│   │   └── password.go
│   └── tokenhash/
│       └── tokenhash.go
├── .air.toml
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

## Lingkungan

Lihat `.env.example`. Variabel penting:

- `SERVER_PORT`, `SERVER_ENV`
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`
- `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET`, `JWT_ACCESS_EXPIRY`, `JWT_REFRESH_EXPIRY`

User ID menggunakan **UUID v7** (dibuat di aplikasi).
