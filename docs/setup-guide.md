# Setup Guide

Panduan lengkap menjalankan IqmalrPedia dari nol sampai data ter-seed.

## Prerequisites

- **Docker Desktop** (v4.x+) dengan Docker Compose v2
- **Git Bash** atau terminal Unix-compatible (untuk menjalankan seed script)
- **curl** (biasanya sudah ada di Git Bash / macOS / Linux)
- RAM minimal **8 GB** (11 service + Postgres + Redis + RabbitMQ + Elasticsearch)

## Step 1: Clone Repository

```bash
git clone <repo-url>
cd iqmalr-pedia
```

## Step 2: Start Docker Compose

Gunakan `run.sh` untuk start secara **partial** (hemat resource):

```bash
# Pilih salah satu level — setiap level include yang sebelumnya:

bash run.sh infra          # Postgres, Redis, RabbitMQ, Elasticsearch saja
bash run.sh core           # + Kong, Auth, User
bash run.sh catalog        # + Vendor, Product, Search, Media
bash run.sh transaction    # + Transaction, Shipping, Promotion  ← cukup untuk seed
bash run.sh full           # + Notification, Admin, Monitoring, Swagger
```

**Rekomendasi untuk development:**
- **Testing auth/user saja** → `bash run.sh core`
- **Browsing produk** → `bash run.sh catalog`
- **Checkout flow + seed data** → `bash run.sh transaction`
- **Demo full** → `bash run.sh full`

Atau kalau mau start semua langsung:
```bash
docker compose up -d --build
```

**Pertama kali build bisa memakan waktu 5-10 menit** tergantung internet dan mesin.

## Step 3: Verify Services

```bash
# Cek semua container running
bash run.sh status

# Atau langsung
docker compose ps

# Cek gateway
curl http://localhost:8000/health
```

Pastikan semua service status `healthy` atau `running`. Jika ada yang `restarting`, cek log:

```bash
# Cek log service tertentu
docker compose logs auth-service
docker compose logs product-service

# Cek log semua
docker compose logs -f
```

### Troubleshooting Umum

| Problem | Solution |
|---------|----------|
| Port 8000 sudah dipakai | Stop proses lain di port 8000, atau ubah di docker-compose.yml |
| Postgres init gagal | `docker compose down -v` lalu `docker compose up -d --build` (reset volume) |
| Service restart loop | Cek log: `docker compose logs <service-name>` |
| Elasticsearch OOM | Tambah RAM Docker Desktop ke 8GB+ |
| Build lambat | Pastikan Docker build cache aktif, jangan pakai `--no-cache` |

## Step 4: Seed Data

Setelah semua service healthy:

```bash
bash run.sh seed
# atau langsung:
bash seed/run.sh
```

Script ini akan:

| Step | Apa yang dilakukan | Estimasi |
|------|--------------------|----------|
| 1 | Seed kategori (4 level) via SQL langsung ke Postgres | ~5 detik |
| 2 | Register 248 user (1 admin + 5 customer + 242 vendor) via API | ~2-5 menit |
| 3 | Buat 242 vendor store via API | ~2-5 menit |
| 4 | Buat 1600+ produk + 5000+ varian via API | ~10-30 menit |
| 5 | Tambah 15 review | ~10 detik |
| 6 | Buat coupon & banner promosi | ~5 detik |
| 7 | Verifikasi data | ~5 detik |

**Total estimasi: ~15-40 menit** (tergantung mesin).

### Run Sebagian

Kalau seed terputus atau mau skip step yang sudah selesai:

```bash
# Mulai dari step 4 (products) — skip categories, users, vendors
bash run.sh seed 4

# Hanya verifikasi
bash run.sh seed 7
```

### Data yang Di-seed

| Data | Jumlah |
|------|--------|
| Users | 248 (1 admin + 5 customer + 242 vendor) |
| Vendors | 242 toko |
| Categories | ~100+ (4 level hierarchy) |
| Products | 1,600+ |
| Variants | 5,000+ |
| Reviews | 15 |
| Coupons | 3 (WELCOME10, HEMAT25K, FREESHIP) |
| Banners | 2 |

### Credentials

Semua akun menggunakan password yang sama: `password123`

| Role | Email | Keterangan |
|------|-------|------------|
| Admin | admin@iqmalrpedia.com | Full admin access |
| Customer | budi@example.com | Contoh customer |
| Vendor | vendor.{slug}@example.com | 242 vendor, lihat `seed/fixtures/vendors.json` |

Detail lengkap: [seed/CREDENTIALS.md](../seed/CREDENTIALS.md)

## Step 5: Test API

### Via curl

```bash
# Login sebagai customer
TOKEN=$(curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"budi@example.com","password":"password123"}' \
  | grep -o '"accessToken":"[^"]*"' | cut -d'"' -f4)

echo "Token: $TOKEN"

# List produk
curl -s http://localhost:8000/api/v1/products?limit=5 \
  -H "Authorization: Bearer $TOKEN" | head -100

# Search
curl -s "http://localhost:8000/api/v1/search?q=laptop&limit=3" \
  -H "Authorization: Bearer $TOKEN"

# List kategori
curl -s http://localhost:8000/api/v1/categories
```

### Via Swagger UI

Buka http://localhost:8080 di browser. Pilih service dari dropdown, klik "Authorize", paste JWT token.

### Via Grafana

Buka http://localhost:3000 (login: admin/admin). Dashboard RED metrics dan log explorer tersedia.

## Perintah Berguna

```bash
# Stop semua
bash run.sh down

# Stop dan hapus data (reset total)
bash run.sh reset

# Rebuild satu service
docker compose up -d --build product-service

# Masuk ke Postgres
docker exec -it iqmalr-pedia-postgres-1 psql -U postgres

# Cek database
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -c "SELECT count(*) FROM products;"

# RabbitMQ management
# Buka http://localhost:15672 (login: guest/guest)
```

## Port Summary

| Port | Service |
|------|---------|
| 8000 | Kong API Gateway (semua API lewat sini) |
| 8080 | Swagger UI |
| 9090 | Prometheus |
| 3000 | Grafana (admin/admin) |
| 15672 | RabbitMQ Management (guest/guest) |
| 5672 | RabbitMQ AMQP |
