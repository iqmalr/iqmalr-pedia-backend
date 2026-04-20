# IqmalrPedia - Database Schema Overview

## 📊 Database Architecture

IqmalrPedia menggunakan arsitektur **Database-per-Service** pattern untuk memastikan loose coupling antar microservice. Setiap service memiliki database PostgreSQL sendiri yang terisolasi.

```
┌─────────────────────────────────────────────────────────────────────┐
│                    IqmalrPedia Database Architecture                 │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐          │
│  │   auth_db    │    │   user_db    │    │  vendor_db   │          │
│  │   :5432      │    │   :5432      │    │   :5432      │          │
│  │              │    │              │    │              │          │
│  │ - users      │    │ - user_      │    │ - vendor_    │          │
│  │ - refresh_   │    │   profiles   │    │   stores     │          │
│  │   tokens     │    │ - user_      │    │ - vendor_    │          │
│  │ - login_     │    │   addresses  │    │   users      │          │
│  │   attempts   │    │              │    │ - vendor_    │          │
│  │              │    │              │    │   settings   │          │
│  │              │    │              │    │ - vendor_    │          │
│  │              │    │              │    │   bank_      │          │
│  │              │    │              │    │   accounts   │          │
│  └──────────────┘    └──────────────┘    └──────────────┘          │
│                                                                      │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐          │
│  │ product_db   │    │transaction_db│    │ search_db    │          │
│  │   :5432      │    │   :5432      │    │ (Elasticsearch)         │
│  │              │    │              │    │   :9200      │          │
│  │ - products   │    │ - carts      │    │              │          │
│  │ - product_   │    │ - cart_items │    │ - products   │          │
│  │   images     │    │ - orders     │    │   (indexed)  │          │
│  │ - product_   │    │ - order_     │    │              │          │
│  │   variants   │    │   items      │    │              │          │
│  │ - product_   │    │ - payments   │    │              │          │
│  │   attributes │    │ - transac-   │    │              │          │
│  │ - product_   │    │   tions      │    │              │          │
│  │   reviews    │    │ - with-      │    │              │          │
│  │ - categories │    │   drawals    │    │              │          │
│  │ - outbox_    │    │ - coupons    │    │              │          │
│  │   events     │    │ - coupon_    │    │              │          │
│  │              │    │   usages     │    │              │          │
│  └──────────────┘    └──────────────┘    └──────────────┘          │
│                                                                      │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐          │
│  │ shipping_db  │    │ promotion_db │    │notification_db│          │
│  │   :5432      │    │   :5432      │    │   :5432      │          │
│  │              │    │              │    │              │          │
│  │ - shipping_  │    │ - coupons    │    │ - notifica-  │          │
│  │   methods    │    │ - promo-     │    │   tions      │          │
│  │ - shipping_  │    │   tions      │    │ - notifica-  │          │
│  │   zones      │    │ - flash_     │    │   tion_      │          │
│  │ - shipping_  │    │   sales      │    │   templates  │          │
│  │   rates      │    │ - banners    │    │              │          │
│  └──────────────┘    └──────────────┘    └──────────────┘          │
│                                                                      │
│  ┌──────────────┐                                                    │
│  │   media_db   │    ┌────────────────────────────────────┐         │
│  │   :5432      │    │         Shared Infrastructure       │         │
│  │              │    │                                     │         │
│  │ - media_     │    │  Redis (Cache & Session)           │         │
│  │   files      │    │  MinIO (Object Storage)            │         │
│  │              │    │  RabbitMQ (Message Broker)         │         │
│  └──────────────┘    └────────────────────────────────────┘         │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 🗂️ Database List

| Database Name | Service | Port | Purpose |
|---------------|---------|------|---------|
| `auth_db` | Auth Service | 5432 | Authentication, authorization, token management |
| `user_db` | User Service | 5432 | User profiles, addresses |
| `vendor_db` | Vendor Service | 5432 | Vendor stores, team management, bank accounts |
| `product_db` | Product Service | 5432 | Products, variants, images, categories, reviews |
| `transaction_db` | Transaction Service | 5432 | Cart, orders, payments, withdrawals |
| `shipping_db` | Shipping Service | 5432 | Shipping methods, zones, rates |
| `promotion_db` | Promotion Service | 5432 | Coupons, promotions, flash sales |
| `notification_db` | Notification Service | 5432 | Notifications, templates |
| `media_db` | Media Service | 5432 | Media files metadata |
| `admin_db` | Admin Service | 5432 | Admin users, roles, permissions, audit logs |

---

## 📐 Design Principles

### 1. Naming Conventions

```sql
-- Table names: snake_case, plural
-- Example: users, product_images, vendor_bank_accounts

-- Column names: snake_case
-- Example: first_name, created_at, is_active

-- Primary keys: id (UUID)
-- Example: id UUID PRIMARY KEY DEFAULT uuid_generate_v7()

-- Foreign keys: {referenced_table}_id
-- Example: user_id, vendor_id, product_id

-- Index names: idx_{table}_{columns}
-- Example: idx_users_email, idx_products_category_id

-- Unique constraints: uq_{table}_{columns}
-- Example: uq_users_email, uq_products_slug

-- Check constraints: chk_{table}_{column}
-- Example: chk_products_price_positive
```

### 2. Standard Columns

Setiap tabel harus memiliki kolom standar berikut:

```sql
-- Primary Key
id UUID PRIMARY KEY DEFAULT uuid_generate_v7()

-- Timestamps
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()

-- Soft Delete (optional, untuk tabel yang membutuhkan)
deleted_at TIMESTAMPTZ

-- Optimistic Locking (optional, untuk high-concurrency tables)
version INTEGER NOT NULL DEFAULT 1
```

### 3. Data Types

| Data Type | Usage |
|-----------|-------|
| `UUID` | Primary keys, foreign keys |
| `VARCHAR(n)` | Short text (names, emails, codes) |
| `TEXT` | Long text (descriptions, content) |
| `TEXT[]` | Arrays (tags, keywords) |
| `JSONB` | Semi-structured data (metadata, settings, permissions) |
| `NUMERIC(p,s)` | Money, precise decimals |
| `INTEGER` | Counts, quantities |
| `BOOLEAN` | Flags (is_active, is_default) |
| `TIMESTAMPTZ` | Timestamps with timezone |
| `DATE` | Date only |
| `ENUM` | Status fields (via CREATE TYPE) |

### 4. Index Strategy

```sql
-- Primary key index otomatis dibuat

-- Index untuk foreign keys (jika sering di-join)
CREATE INDEX idx_{table}_{fk_column} ON {table}({fk_column});

-- Index untuk kolom yang sering di-filter
CREATE INDEX idx_{table}_{column} ON {table}({column});

-- Composite index untuk query yang sering dilakukan bersama
CREATE INDEX idx_{table}_{col1}_{col2} ON {table}({col1}, {col2});

-- Partial index untuk kondisi tertentu
CREATE INDEX idx_{table}_{column}_active 
ON {table}({column}) WHERE deleted_at IS NULL;

-- Unique index untuk kolom yang harus unik
CREATE UNIQUE INDEX uq_{table}_{column} ON {table}({column});
```

### 5. Constraints

```sql
-- Foreign Key dengan ON DELETE behavior
REFERENCES {table}(id) ON DELETE CASCADE      -- Hapus child jika parent dihapus
REFERENCES {table}(id) ON DELETE SET NULL    -- Set NULL jika parent dihapus
REFERENCES {table}(id) ON DELETE RESTRICT    -- Prevent delete jika ada child

-- Check constraint untuk validasi data
CHECK ({column} >= 0)                         -- Nilai positif
CHECK ({column} IN ('value1', 'value2'))      -- Enum values

-- Unique constraint
UNIQUE ({column})
UNIQUE ({column1}, {column2})                 -- Composite unique
```

---

## 🔗 Cross-Service Data Reference

Karena setiap service memiliki database terpisah, referensi antar service menggunakan **UUID** sebagai identifier. Berikut adalah mapping reference:

| Entity | Source DB | UUID Column | Referenced By |
|--------|-----------|-------------|---------------|
| User | auth_db | users.id | user_db, vendor_db, transaction_db |
| Vendor | vendor_db | vendor_stores.id | product_db, transaction_db |
| Product | product_db | products.id | transaction_db, search_db |
| Category | product_db | categories.id | product_db, search_db |
| Order | transaction_db | orders.id | payment_db, notification_db |

### Pattern untuk Cross-Service Reference

```sql
-- Di service yang mereferensikan (tidak ada FK constraint)
-- Simpan UUID saja, validasi dilakukan di application layer

-- Example di transaction_db.orders
CREATE TABLE orders (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,           -- Reference ke auth_db.users.id
    shipping_address_id UUID,        -- Reference ke user_db.user_addresses.id
    -- Tidak ada FK constraint, validasi via API call
);
```

---

## 📊 ERD Overview

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              IqmalrPedia ERD Overview                            │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ┌─────────────┐         ┌─────────────┐         ┌─────────────┐               │
│  │   users     │───1:1───│user_profiles│         │   vendors   │               │
│  │  (auth_db)  │         │ (user_db)   │         │(vendor_db)  │               │
│  └──────┬──────┘         └──────┬──────┘         └──────┬──────┘               │
│         │                       │                       │                        │
│         │                       │                       │                        │
│         │ 1:N                   │ 1:N                   │ 1:N                    │
│         ▼                       ▼                       ▼                        │
│  ┌─────────────┐         ┌─────────────┐         ┌─────────────┐               │
│  │user_addresses│        │     -       │         │   products  │               │
│  │ (user_db)   │         │             │         │(product_db) │               │
│  └─────────────┘         └─────────────┘         └──────┬──────┘               │
│                                                         │                        │
│                                                         │ 1:N                    │
│                                         ┌───────────────┼───────────────┐       │
│                                         │               │               │       │
│                                         ▼               ▼               ▼       │
│                                  ┌────────────┐ ┌────────────┐ ┌────────────┐  │
│                                  │  product_  │ │  product_  │ │  product_  │  │
│                                  │   images   │ │  variants  │ │  reviews   │  │
│                                  └────────────┘ └────────────┘ └────────────┘  │
│                                                                                  │
│  ┌─────────────┐         ┌─────────────┐         ┌─────────────┐               │
│  │   carts     │───1:N───│ cart_items  │         │   orders    │               │
│  │(trans_db)   │         │(trans_db)   │         │(trans_db)   │               │
│  └─────────────┘         └─────────────┘         └──────┬──────┘               │
│                                                         │                        │
│                                                         │ 1:N                    │
│                                                         ▼                        │
│                                                  ┌─────────────┐               │
│                                                  │ order_items │               │
│                                                  │(trans_db)   │               │
│                                                  └──────┬──────┘               │
│                                                         │                        │
│                                                         │ 1:1                    │
│                                                         ▼                        │
│                                                  ┌─────────────┐               │
│                                                  │  payments   │               │
│                                                  │(trans_db)   │               │
│                                                  └─────────────┘               │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 📁 Document Structure

Dokumen database schema dibagi menjadi file-file berikut:

| File | Description |
|------|-------------|
| `01-database-schema-overview.md` | Overview arsitektur database (file ini) |
| `02-auth-database.md` | Schema untuk Auth Service |
| `03-user-database.md` | Schema untuk User Service |
| `04-vendor-database.md` | Schema untuk Vendor Service |
| `05-product-database.md` | Schema untuk Product Service |
| `06-transaction-database.md` | Schema untuk Transaction Service (Cart, Order, Payment) |
| `07-shipping-database.md` | Schema untuk Shipping Service |
| `08-promotion-database.md` | Schema untuk Promotion Service |
| `09-notification-database.md` | Schema untuk Notification Service |
| `10-media-database.md` | Schema untuk Media Service |
| `11-search-index.md` | Elasticsearch index mapping |
| `12-migrations-guide.md` | Panduan migration dan seeding |

---

## 🚀 Getting Started

### Prerequisites

```bash
# PostgreSQL 16
psql --version  # psql (PostgreSQL) 16.x

# Extensions yang diperlukan
# - uuid-ossp (UUID generation)
# - pg_trgm (Trigram similarity untuk search)
# - btree_gin (Composite indexes)
```

### Create Databases

```sql
-- Connect sebagai superuser
psql -U postgres

-- Create databases
CREATE DATABASE auth_db;
CREATE DATABASE user_db;
CREATE DATABASE vendor_db;
CREATE DATABASE product_db;
CREATE DATABASE transaction_db;
CREATE DATABASE shipping_db;
CREATE DATABASE promotion_db;
CREATE DATABASE notification_db;
CREATE DATABASE media_db;

-- Enable extensions di setiap database
\c auth_db
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Repeat untuk database lainnya
```

### Migration Tools

```bash
# Menggunakan golang-migrate
migrate -version

# Menggunakan dbmate (alternative)
dbmate --version
```

---

## 📝 Next Steps

1. Baca file schema berikutnya sesuai dengan urutan
2. Jalankan migration untuk setiap database
3. Verifikasi dengan query test
4. Setup connection pooling di application layer

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Author:** IqmalrPedia Development Team
