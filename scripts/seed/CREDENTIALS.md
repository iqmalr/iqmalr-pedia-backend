# Seeder Credentials

All seeded accounts use the same password: `Seeder1234!`

## Admin

| Email | Password | Role |
|---|---|---|
| admin@iqmalrpedia.com | Seeder1234! | admin |

## Customers

| Email | Password | Name |
|---|---|---|
| budi@example.com | Seeder1234! | Budi Santoso |
| siti@example.com | Seeder1234! | Siti Rahayu |
| andi@example.com | Seeder1234! | Andi Pratama |
| dewi@example.com | Seeder1234! | Dewi Lestari |
| riko@example.com | Seeder1234! | Riko Firmansyah |

## Vendors

| Email | Password | Store Name | Focus |
|---|---|---|---|
| vendor.elektronik@example.com | Seeder1234! | Toko Elektronik Jaya | Electronics |
| vendor.fashion@example.com | Seeder1234! | Fashion House ID | Fashion |
| vendor.dapur@example.com | Seeder1234! | Dapur Nusantara | Food & Home |

## Quick Login (via API)

```bash
# Admin
curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@iqmalrpedia.com","password":"Seeder1234!"}'

# Customer
curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"budi@example.com","password":"Seeder1234!"}'

# Vendor
curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"vendor.elektronik@example.com","password":"Seeder1234!"}'
```
