# Server Rebuild & Re-seed Guide

Panduan lengkap untuk rebuild database dan re-seed data di production server.

## Prerequisites

- SSH access via `iqmal-ssh.bat` (Cloudflare tunnel)
- Seeder binary di server (`~/seeder-linux`) atau build dari lokal

## Quick Reference

```bash
# SSH ke server
iqmal-ssh.bat

# Di server, semua command dari:
cd ~/iqmalr-pedia-backend
```

---

## Step 1: Reset Database (Postgres)

```bash
# Stop postgres
docker compose stop postgres

# Remove container + volume (HAPUS SEMUA DATA)
docker compose rm -f postgres
docker volume rm $(docker volume ls -q | grep pgdata)

# Start postgres fresh
docker compose up -d postgres

# Tunggu healthy (~10 detik)
docker compose ps | grep postgres
```

## Step 2: Restart All Services

Service perlu restart agar migrasi jalan (bikin table di DB kosong).

```bash
docker compose restart \
  auth-service user-service vendor-service product-service \
  transaction-service promotion-service notification-service \
  search-service media-service admin-service shipping-service
```

Verify migrasi berhasil:

```bash
# Cek table ada
docker exec iqmalr-pedia-backend-postgres-1 psql -U postgres -d product_db -c "\dt"

# Cek data kosong
docker exec iqmalr-pedia-backend-postgres-1 psql -U postgres -d auth_db -c "SELECT count(*) FROM users;"
```

## Step 3: Restart Kong

```bash
docker compose restart kong
```

## Step 4: Seed Data

### Option A: Pakai seeder binary (recommended)

```bash
# Kalau binary sudah ada:
~/seeder-linux -base-url http://localhost:8000 -fixtures ~/iqmalr-pedia-backend/seed/fixtures

# Start dari step tertentu (misal skip categories+users):
~/seeder-linux -base-url http://localhost:8000 -fixtures ~/iqmalr-pedia-backend/seed/fixtures -start 4

# Lebih banyak worker:
~/seeder-linux -base-url http://localhost:8000 -fixtures ~/iqmalr-pedia-backend/seed/fixtures -workers 20
```

### Option B: Build binary dari lokal lalu kirim ke server

```bash
# Di lokal (Windows/Mac):
cd seed/cmd/seeder
GOOS=linux GOARCH=amd64 go build -o seeder-linux .

# Kirim ke server:
scp -o "ProxyCommand=cloudflared access ssh --hostname iqmal.devan.my.id" \
  seeder-linux iqmal@iqmal.devan.my.id:~/seeder-linux
```

### Seed Steps & Duration (~24 menit total)

| Step | Data | Approx Time |
|------|------|-------------|
| 1. Categories | 72 | 10s |
| 2. Users | 2,943 | 19m (bcrypt heavy) |
| 3. Vendors | 242 | 2s |
| 4. Products | 1,743 | 1m |
| 5. Variants | 4,944 | 40s |
| 6. Promotions | 5 | <1s |
| 7. Vendor Vouchers | 84 | 1s |
| 8. Transactions | 3,478 | 2m |
| 9. Reviews | 2,969 | 30s |

## Step 5: Fix Cloudflare Tunnel

Setelah rebuild, tunnel sering punya stale connector. **WAJIB cleanup.**

```bash
# Stop tunnel
sudo systemctl stop cloudflared

# Cleanup stale connectors
cloudflared tunnel cleanup f09299b3-3f45-4cd0-85ce-18db8d7b1d27

# Start ulang
sudo systemctl start cloudflared
```

Verify: cek connector hanya 1 yang aktif:

```bash
cloudflared tunnel info f09299b3-3f45-4cd0-85ce-18db8d7b1d27
```

## Step 6: Verify

```bash
# Dari server (internal):
curl -s http://localhost:8000/api/v1/feed/homepage | head -100

# Dari external:
curl -s https://api.devan.my.id/api/v1/feed/homepage | head -100
```

---

## Troubleshooting

### API return 404 dari external tapi internal OK

**Penyebab:** Stale cloudflared connector.

```bash
sudo systemctl stop cloudflared
cloudflared tunnel cleanup f09299b3-3f45-4cd0-85ce-18db8d7b1d27
sudo systemctl start cloudflared
```

### Feed homepage products kosong

**Penyebab:** Products status masih `draft`, bukan `active`.

```bash
# Cek status
docker exec iqmalr-pedia-backend-postgres-1 psql -U postgres -d product_db \
  -c "SELECT status, count(*) FROM products GROUP BY status;"

# Fix manual kalau perlu
docker exec iqmalr-pedia-backend-postgres-1 psql -U postgres -d product_db \
  -c "UPDATE products SET status = 'active' WHERE status = 'draft' AND deleted_at IS NULL;"
```

### Volume gagal dihapus (volume is in use)

```bash
docker compose rm -f postgres    # remove container dulu
docker volume rm $(docker volume ls -q | grep pgdata)
```

### Service crash setelah postgres rebuild

```bash
# Cek logs
docker compose logs <service-name> --tail=20

# Restart service
docker compose restart <service-name>
```

### Migrasi gagal (table not found)

```bash
# Restart service — migrasi jalan saat startup
docker compose restart <service-name>

# Cek table
docker exec iqmalr-pedia-backend-postgres-1 psql -U postgres -d <db_name> -c "\dt"
```

---

## One-Liner Full Rebuild

```bash
# DANGER: Ini hapus SEMUA data dan seed ulang dari nol
cd ~/iqmalr-pedia-backend && \
docker compose stop postgres && \
docker compose rm -f postgres && \
docker volume rm $(docker volume ls -q | grep pgdata) && \
docker compose up -d postgres && \
sleep 15 && \
docker compose restart auth-service user-service vendor-service product-service transaction-service promotion-service notification-service search-service media-service admin-service shipping-service && \
docker compose restart kong && \
sleep 10 && \
~/seeder-linux -base-url http://localhost:8000 -fixtures ~/iqmalr-pedia-backend/seed/fixtures && \
sudo systemctl stop cloudflared && \
cloudflared tunnel cleanup f09299b3-3f45-4cd0-85ce-18db8d7b1d27 && \
sudo systemctl start cloudflared
```

---

## Credentials

Password semua akun: `password123`

| Role | Email | Count |
|------|-------|-------|
| Admin | admin@iqmalrpedia.com | 1 |
| Customer | customer{1-2700}@example.com | 2,700 |
| Vendor | vendor.{slug}@example.com | 242 |
