# Seeder Credentials

All seeded accounts use the same password: `password123`

## How to Run

```bash
# 1. Start all services
docker compose up -d --build

# 2. Wait until healthy, then run seeder
bash seed/run.sh

# 3. Or run from a specific step (e.g., skip categories/users)
bash seed/run.sh 4
```

## Admin

| Email | Password | Role |
|---|---|---|
| admin@iqmalrpedia.com | password123 | admin |

## Customers

| Email | Password | Name |
|---|---|---|
| budi@example.com | password123 | Budi Santoso |
| siti@example.com | password123 | Siti Rahayu |
| andi@example.com | password123 | Andi Pratama |
| dewi@example.com | password123 | Dewi Lestari |
| riko@example.com | password123 | Riko Firmansyah |

## Vendors

242 vendor accounts. Email pattern: `vendor.{slug}@example.com`

Examples:

| Email | Store Name |
|---|---|
| vendor.apple-indonesia@example.com | Apple |
| vendor.samsung-indonesia@example.com | Samsung |
| vendor.fashion-store-id@example.com | Fashion |
| vendor.wardah-beauty@example.com | Wardah Beauty |

Full list: see `seed/fixtures/vendors.json`

## Quick Login (via API)

```bash
# Admin
curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@iqmalrpedia.com","password":"password123"}'

# Customer
curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"budi@example.com","password":"password123"}'

# Vendor
curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"vendor.apple-indonesia@example.com","password":"password123"}'
```
