# User Service

Microservice untuk manajemen profil user. Port default: **8082**.

## Persyaratan

- Go 1.22+
- PostgreSQL (port 5434 untuk user_db, atau sesuaikan di `.env`)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI
- [Air](https://github.com/air-verse/air) (opsional, hot reload)

## Setup

### 1. Database

Buat database dan jalankan migrasi:

**Install golang-migrate (jika belum):**

- Windows (scoop): `scoop install migrate`
- macOS: `brew install golang-migrate`
- Atau unduh dari: https://github.com/golang-migrate/migrate/releases

**Buat database (PostgreSQL):**

```bash
# Contoh: lewat psql
psql -U postgres -c "CREATE DATABASE user_db;"
```

**Jalankan migrasi:**

Dari folder **services/user-service** (agar path `migrations` benar):

```bash
cd services/user-service

# Ganti YOUR_PASSWORD dengan password PostgreSQL Anda
migrate -path migrations -database "postgres://postgres:YOUR_PASSWORD@localhost:5434/user_db?sslmode=disable" up
```

Jika database Anda di port lain (misalnya 5432), ganti `5434`:

```bash
migrate -path migrations -database "postgres://postgres:YOUR_PASSWORD@localhost:5432/user_db?sslmode=disable" up
```

**Cek status migrasi:**

```bash
migrate -path migrations -database "postgres://postgres:YOUR_PASSWORD@localhost:5434/user_db?sslmode=disable" version
```

**Rollback satu versi (opsional):**

```bash
migrate -path migrations -database "postgres://postgres:YOUR_PASSWORD@localhost:5434/user_db?sslmode=disable" down 1
```

### 2. Environment

```bash
cp .env.example .env
# Set DB_PASSWORD dan JWT_ACCESS_SECRET (sama dengan Auth Service)
```

## Menjalankan

```bash
cd services/user-service
go run ./cmd
# atau
air
```

Service listen di **http://localhost:8082**.

## Endpoint

| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | /health | Liveness |
| GET | /ready | Readiness |
| GET | /api/v1/users/me | Profil user saat ini (Bearer token) |
| PUT | /api/v1/users/me | Update profil (Bearer token) |
| GET | /api/v1/users/:id | Profil by ID (Bearer token) |
| PUT | /api/v1/users/:id | Update profil (Bearer token, hanya pemilik) |
| GET | /api/v1/users/me/addresses | Daftar alamat user |
| POST | /api/v1/users/me/addresses | Tambah alamat |
| GET | /api/v1/users/me/addresses/:id | Detail alamat |
| PUT | /api/v1/users/me/addresses/:id | Update alamat |
| DELETE | /api/v1/users/me/addresses/:id | Hapus alamat (soft delete) |

Semua endpoint profil dan alamat memerlukan `Authorization: Bearer <access_token>` (token dari Auth Service). Gunakan `JWT_ACCESS_SECRET` yang sama dengan Auth Service. Response mengikuti format contract: `{ "success", "message", "data", "meta" }`.

## Contoh Request

```bash
# Get current user (token dari login Auth Service)
curl -X GET http://localhost:8082/api/v1/users/me \
  -H "Authorization: Bearer <access_token>"

# Update profile (via /me)
curl -X PUT http://localhost:8082/api/v1/users/me \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"full_name":"John Doe","avatar_url":"https://example.com/avatar.jpg"}'

# Get user by ID
curl -X GET http://localhost:8082/api/v1/users/<uuid> \
  -H "Authorization: Bearer <access_token>"

# Addresses
curl -X GET http://localhost:8082/api/v1/users/me/addresses \
  -H "Authorization: Bearer <access_token>"

curl -X POST http://localhost:8082/api/v1/users/me/addresses \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"recipient_name":"John Doe","phone":"+6281234567890","address_line1":"Jl. Sudirman No. 123","city":"Jakarta Selatan","state":"DKI Jakarta","postal_code":"12345"}'
```

GET /users/me akan membuat profil minimal (lazy) jika belum ada untuk user ID dari token.

## Struktur Proyek

```
user-service/
├── cmd/main.go
├── config/config.go
├── internal/
│   ├── domain/
│   │   ├── address.go
│   │   └── profile.go
│   ├── dto/request.go
│   ├── handler/
│   │   ├── response.go
│   │   ├── routes.go
│   │   └── user_handler.go
│   ├── repository/
│   │   ├── address_repository.go
│   │   └── profile_repository.go
│   ├── server/server.go
│   └── service/user_service.go
├── migrations/
│   ├── 000001_init_schema.up.sql
│   ├── 000001_init_schema.down.sql
│   ├── 000002_user_addresses.up.sql
│   └── 000002_user_addresses.down.sql
├── pkg/
│   ├── database/database.go
│   └── jwt/jwt.go
├── .air.toml
├── .env.example
├── go.mod
└── README.md
```
