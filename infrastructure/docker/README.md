# API Gateway (Kong) - Docker

Kong berjalan dalam mode **db-less** dengan konfigurasi deklaratif. Semua request ke `/api/v1/auth` dan `/api/v1/users` di-proxy ke service yang berjalan di host.

## Prasyarat

- Docker & Docker Compose
- Auth Service berjalan di **localhost:8081**
- User Service berjalan di **localhost:8082**

## Menjalankan Kong

**Stack lengkap (vendor + transaction + Kong)** dari **root repository**:

```bash
docker compose up -d --build
```

**Stack minimal (hanya cart + Kong + Postgres + Redis)** dari folder `infrastructure/docker`:

```bash
docker compose up -d --build
```

Jangan menjalankan kedua compose sekaligus pada host yang sama tanpa mengubah port proxy Kong (keduanya memakai `:8000`).

Kong akan listen di:

- **HTTP:** http://localhost:8000
- **HTTPS:** https://localhost:8443

## Routing

| Path | Upstream |
|------|----------|
| `/api/v1/auth` | http://host.docker.internal:8081 |
| `/api/v1/users` | http://host.docker.internal:8082 |
| `/api/v1/cart` | `http://transaction-service:8086` (stack yang menyertakan kontainer `transaction-service`, lihat `docker-compose.yml` di folder ini atau di root repo) |

## Testing

Pastikan auth-service dan user-service sudah jalan, lalu:

```bash
# Health auth (via gateway)
curl http://localhost:8000/api/v1/auth/health

# Health user (via gateway)
curl http://localhost:8000/api/v1/users/health

# Login (via gateway)
curl -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password"}'
```

## Konfigurasi

- File deklaratif: `kong/kong.yml`
- Untuk menambah route/service, edit `kong.yml` lalu restart: `docker compose up -d --force-recreate`

## Rate limiting (opsional)

Rate limiting sesuai M1 bisa ditambah sebagai plugin Kong di `kong.yml` (plugin `rate-limiting`) per service/route. Saat ini belum diaktifkan; validasi dan auth tetap di tiap service.
