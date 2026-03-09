# Product Service

Layanan katalog produk untuk IqmalrPedia. Port default: **8084**.

## Fitur (saat ini)

- **Categories**: CRUD kategori hierarkis (parent/child), list, tree, get by ID/slug.
- Icon dan image kategori: **input URL/data** (tidak upload file).

## Persyaratan

- Go 1.22+
- PostgreSQL (database `product_db`)

## Setup

```bash
# Buat database
createdb -U postgres product_db

# Copy env
cp .env.example .env
# Edit .env (DB_PASSWORD, dll)

# Migrasi (dari repo root atau dari cmd)
cd services/product-service
go run ./cmd
# Migrasi jalan otomatis saat startup.
```

## Menjalankan

```bash
cd services/product-service
go run ./cmd
```

Service listen di `http://localhost:8084`.

## API Categories (Base: `/api/v1/categories`)

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/api/v1/categories` | List kategori (query: parent_id, level, is_active, sort, order) |
| GET | `/api/v1/categories/tree` | Tree kategori |
| GET | `/api/v1/categories/slug/:slug` | Detail by slug |
| GET | `/api/v1/categories/:id` | Detail by ID |
| POST | `/api/v1/categories` | Buat kategori (Admin) |
| PUT | `/api/v1/categories/:id` | Update kategori (Admin) |
| DELETE | `/api/v1/categories/:id` | Hapus kategori (Admin) |

Contoh request body **Create** (icon/image sebagai URL/string):

```json
{
  "parent_id": null,
  "name": "Elektronik",
  "description": "Produk elektronik",
  "icon_url": "https://cdn.example.com/icons/electronics.svg",
  "image_url": "https://cdn.example.com/categories/elektronik.jpg",
  "position": 1,
  "is_active": true,
  "is_featured": false
}
```

## Health

- `GET /health` – health check
- `GET /ready` – readiness check
