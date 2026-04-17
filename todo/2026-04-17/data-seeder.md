# Data Seeder — PRD & Implementation Plan

**Date:** 2026-04-17
**Priority:** P1 — dependency for FE development dan demo
**Approach:** Hybrid (SQL for reference data, API calls for transactional data)

---

## 1. Goals

- Repo bisa di-clone → `docker compose up` → `./scripts/seed.sh` → platform terisi data realistis
- Search index (Elasticsearch) otomatis terupdate via RabbitMQ events
- Demo-ready: recruiter bisa browse products, login, add to cart, checkout
- FE development tidak blocked — ada data untuk semua halaman

---

## 2. Seed Data Inventory

### Phase 1: Reference Data (SQL seed — sudah sebagian ada)

| Data | Target | Database | Status |
|---|---|---|---|
| Shipping providers (JNE, SiCepat, J&T) | 3 | shipping_db | ✅ Sudah (migration 000002) |
| Shipping provinces/cities | ~500 | shipping_db | ✅ Sudah (SyncLocations dari RajaOngkir) |
| Product categories | 15-20 | product_db | ❌ Belum |

### Phase 2: Users & Vendors (API calls — auth + user + vendor service)

| Data | Target | API | Notes |
|---|---|---|---|
| Admin user | 1 | POST /auth/register | role=admin, verified |
| Customer users | 5 | POST /auth/register | verified, varied names |
| Vendor users | 3 | POST /auth/register | verified, lalu create vendor |
| Vendor stores | 3 | POST /vendors | electronics, fashion, food |
| Vendor bank accounts | 3 | POST /vendors/:id/bank-accounts | 1 per vendor |

### Phase 3: Products & Content (API calls — product service)

| Data | Target | API | Notes |
|---|---|---|---|
| Products | 20-30 | POST /products | spread across 3 vendors, varied categories |
| Product images | 20-30 | POST /products/:id/images | Cloudinary placeholder URLs |
| Product variants | 10-15 | POST /products/:id/variants | size/color variations |
| Product publish | 20-30 | PUT /products/:id/publish | trigger event → search index |
| Product reviews | 15-20 | POST /products/:id/reviews | from customer users |

### Phase 4: Transactions (API calls — transaction service)

| Data | Target | API | Notes |
|---|---|---|---|
| Cart items | 5 | POST /cart/items | beberapa customer punya cart |
| Checkout sessions | 2-3 | POST /checkout | demonstrate checkout flow |
| Completed orders | 3-5 | Full checkout flow | end-to-end: cart → pay → confirm |

### Phase 5: Promotions (API calls — promotion service)

| Data | Target | API | Notes |
|---|---|---|---|
| Coupons | 3 | POST /promotions | percentage, fixed, free shipping |
| Banners | 2 | POST /banners | homepage banners |

---

## 3. Fixture Data Design

### Categories (15 categories, 2-level hierarchy)

```
Electronics
├── Smartphones
├── Laptops
├── Audio & Headphones
Fashion
├── Men's Clothing
├── Women's Clothing
├── Shoes
├── Accessories
Home & Living
├── Kitchen
├── Furniture
Food & Beverages
├── Snacks
├── Beverages
Sports & Outdoors
Health & Beauty
```

### Vendor Stores (3 vendors)

| Store Name | Slug | Category Focus | City |
|---|---|---|---|
| Toko Elektronik Jaya | toko-elektronik-jaya | Electronics | Jakarta |
| Fashion House ID | fashion-house-id | Fashion | Bandung |
| Dapur Nusantara | dapur-nusantara | Food, Home | Surabaya |

### Users (9 total)

| Email | Role | Name |
|---|---|---|
| admin@iqmalrpedia.com | admin | Admin IqmalrPedia |
| budi@example.com | customer | Budi Santoso |
| siti@example.com | customer | Siti Rahayu |
| andi@example.com | customer | Andi Pratama |
| dewi@example.com | customer | Dewi Lestari |
| riko@example.com | customer | Riko Firmansyah |
| vendor.elektronik@example.com | vendor | Jaya Electronics |
| vendor.fashion@example.com | vendor | Fashion House |
| vendor.dapur@example.com | vendor | Dapur Nusantara |

**Password semua:** `Seeder1234!`

### Products (25 products across 3 vendors)

**Toko Elektronik Jaya (10 products):**
- iPhone 15 Pro Max — Rp 21.999.000
- Samsung Galaxy S24 Ultra — Rp 19.499.000
- MacBook Air M3 — Rp 18.999.000
- ASUS ROG Strix G16 — Rp 24.999.000
- Sony WH-1000XM5 — Rp 4.299.000
- AirPods Pro 2 — Rp 3.799.000
- Samsung Galaxy Tab S9 — Rp 11.999.000
- Logitech MX Master 3S — Rp 1.499.000
- Mechanical Keyboard Keychron K2 — Rp 1.299.000
- JBL Flip 6 Speaker — Rp 1.699.000

**Fashion House ID (10 products):**
- Kemeja Batik Premium Pria — Rp 389.000
- Dress Casual Wanita — Rp 299.000
- Jaket Denim Unisex — Rp 459.000
- Sepatu Sneakers Putih — Rp 599.000
- Tas Ransel Kulit — Rp 749.000
- Topi Baseball Cap — Rp 149.000
- Celana Chino Slim Fit — Rp 349.000
- Kaos Polos Cotton Combed — Rp 129.000
- Sandal Kulit Casual — Rp 279.000
- Jam Tangan Minimalis — Rp 899.000

**Dapur Nusantara (5 products):**
- Sambal Matah Premium 250g — Rp 45.000
- Kopi Arabika Gayo 500g — Rp 125.000
- Teh Oolong Premium 100g — Rp 85.000
- Panci Stainless Steel 24cm — Rp 349.000
- Set Pisau Dapur 5pcs — Rp 299.000

### Coupons (3)

| Code | Type | Value | Min Order |
|---|---|---|---|
| WELCOME10 | percentage | 10% (max 50k) | Rp 100.000 |
| HEMAT25K | fixed | Rp 25.000 | Rp 200.000 |
| FREESHIP | shipping | free | Rp 150.000 |

---

## 4. Implementation Plan

### File Structure

```
scripts/
├── seed.sh                 # Main entry point
├── seed/
│   ├── fixtures/
│   │   ├── categories.json
│   │   ├── users.json
│   │   ├── vendors.json
│   │   ├── products.json
│   │   ├── reviews.json
│   │   └── promotions.json
│   └── steps/
│       ├── 01-categories.sh    # SQL insert ke product_db
│       ├── 02-users.sh         # API: register + verify
│       ├── 03-vendors.sh       # API: create vendor stores
│       ├── 04-products.sh      # API: create + publish products
│       ├── 05-reviews.sh       # API: add reviews
│       ├── 06-promotions.sh    # API: create coupons + banners
│       └── 07-sample-orders.sh # API: cart → checkout → pay (optional)
```

### Execution

```bash
# Prerequisite: docker compose up -d (semua service running)
./scripts/seed.sh

# Output:
# [1/7] Seeding categories... ✓ (15 categories)
# [2/7] Registering users... ✓ (9 users)
# [3/7] Creating vendor stores... ✓ (3 vendors)
# [4/7] Creating products... ✓ (25 products)
# [5/7] Adding reviews... ✓ (15 reviews)
# [6/7] Creating promotions... ✓ (3 coupons, 2 banners)
# [7/7] Sample orders... ✓ (3 orders)
# 
# Seed complete! Browse at http://localhost:8000/api/v1/products
```

### Dependencies & Ordering

```
categories (SQL, no dependency)
    ↓
users (API, no dependency)
    ↓
vendors (API, depends: vendor user tokens)
    ↓
products (API, depends: vendor tokens + category IDs)
    ↓
publish products (API, triggers: search index via RabbitMQ)
    ↓
reviews (API, depends: customer tokens + product IDs)
    ↓
promotions (API, depends: admin token)
    ↓
sample orders (API, depends: customer tokens + product IDs)
```

---

## 5. Technical Notes

### Authentication Flow
- Register via API → user created in auth_db
- Verify email langsung via SQL (UPDATE users SET is_verified = true)
- Login via API → dapat access_token
- Token dipakai untuk subsequent API calls

### Image Strategy
- Products pakai placeholder Cloudinary URLs (tidak upload real images)
- Format: `https://res.cloudinary.com/demo/image/upload/v1/iqmalrpedia/products/{slug}.jpg`
- Atau pakai picsum.photos untuk placeholder: `https://picsum.photos/seed/{product-slug}/800/800`

### Search Index
- Saat product di-publish, event `product.approved` dikirim via RabbitMQ
- search-service consumer otomatis index ke Elasticsearch
- Setelah seed, `GET /search?q=iphone` harus return results

### Idempotency
- Script harus idempotent — bisa dijalankan ulang tanpa error
- Check existing data sebelum insert (email exists? skip)
- Gunakan unique constraints yang sudah ada (email, slug, dll)

---

## 6. Acceptance Criteria

- [ ] `./scripts/seed.sh` berjalan tanpa error setelah fresh `docker compose up`
- [ ] 15 categories tersedia di `GET /products/categories`
- [ ] 25 products tersedia di `GET /products` dengan gambar placeholder
- [ ] Search `GET /search?q=laptop` return minimal 2 results
- [ ] Login dengan `budi@example.com` / `Seeder1234!` berhasil
- [ ] 3 vendor stores tersedia di `GET /vendors`
- [ ] 3 coupons tersedia (admin endpoint)
- [ ] Cart dan checkout flow bisa dijalankan manual setelah seed
