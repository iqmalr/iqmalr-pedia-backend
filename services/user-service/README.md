# User Service

Microservice untuk manajemen profil user. Port default: **8082**.

## Persyaratan

- Go 1.22+
- PostgreSQL (port 5434 untuk user_db, atau sesuaikan di `.env`)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI
- [Air](https://github.com/air-verse/air) (opsional, hot reload)

## Setup

### 1. Database

```bash
createdb -U postgres user_db

migrate -path migrations -database "postgres://postgres:PASSWORD@localhost:5434/user_db?sslmode=disable" up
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
| GET | /api/v1/users/:id | Profil by ID (Bearer token) |
| PUT | /api/v1/users/:id | Update profil (Bearer token, hanya pemilik) |

Semua endpoint profil memerlukan `Authorization: Bearer <access_token>` (token dari Auth Service). Gunakan `JWT_ACCESS_SECRET` yang sama dengan Auth Service.

## Contoh Request

```bash
# Get current user (token dari login Auth Service)
curl -X GET http://localhost:8082/api/v1/users/me \
  -H "Authorization: Bearer <access_token>"

# Get user by ID
curl -X GET http://localhost:8082/api/v1/users/<uuid> \
  -H "Authorization: Bearer <access_token>"

# Update profile
curl -X PUT http://localhost:8082/api/v1/users/<uuid> \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"full_name":"John Doe","avatar_url":"https://example.com/avatar.jpg"}'
```

GET /users/me akan membuat profil minimal (lazy) jika belum ada untuk user ID dari token.

## Struktur Proyek

```
user-service/
├── cmd/main.go
├── config/config.go
├── internal/
│   ├── domain/profile.go
│   ├── dto/request.go
│   ├── handler/
│   │   ├── response.go
│   │   ├── routes.go
│   │   └── user_handler.go
│   ├── repository/profile_repository.go
│   ├── server/server.go
│   └── service/user_service.go
├── migrations/
│   ├── 000001_init_schema.up.sql
│   └── 000001_init_schema.down.sql
├── pkg/
│   ├── database/database.go
│   └── jwt/jwt.go
├── .air.toml
├── .env.example
├── go.mod
└── README.md
```
