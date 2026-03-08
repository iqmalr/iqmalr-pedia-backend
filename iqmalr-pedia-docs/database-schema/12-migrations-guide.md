# IqmalrPedia - Database Migrations Guide

## 📋 Overview

Panduan ini menjelaskan strategi dan prosedur untuk melakukan database migration di IqmalrPedia platform.

---

## 🛠️ Tools

### Primary Tool: golang-migrate

golang-migrate dipakai sebagai **CLI** untuk menjalankan migrasi manual dan sebagai **library Go** di Auth Service dan User Service (migrasi otomatis saat startup). Detail pemakaian library ada di bagian [Programmatic migrations (Go library) – Auth & User](#programmatic-migrations-go-library--auth--user).

```bash
# Install golang-migrate CLI
# macOS
brew install golang-migrate

# Linux
curl -L https://packagecloud.io/golang-migrate/migrate/gpgkey | sudo apt-key add -
echo "deb https://packagecloud.io/golang-migrate/migrate/ubuntu/ $(lsb_release -sc) main" | sudo tee /etc/apt/sources.list.d/migrate.list
sudo apt-get update
sudo apt-get install -y migrate

# Windows (scoop)
scoop install migrate

# Verify installation
migrate -version
```

### Alternative: dbmate

```bash
# Install dbmate
# macOS
brew install dbmate

# Linux
curl -fsSL https://raw.githubusercontent.com/amacneil/dbmate/main/scripts/install.sh | bash

# Verify installation
dbmate --version
```

---

## 📁 Directory Structure

```
ecommerce-ms/
├── services/
│   ├── auth/
│   │   └── migrations/
│   │       ├── 000001_init.up.sql
│   │       ├── 000001_init.down.sql
│   │       ├── 000002_add_email_verification.up.sql
│   │       └── 000002_add_email_verification.down.sql
│   ├── user/
│   │   └── migrations/
│   ├── vendor/
│   │   └── migrations/
│   ├── product/
│   │   └── migrations/
│   ├── transaction/
│   │   └── migrations/
│   ├── shipping/
│   │   └── migrations/
│   ├── promotion/
│   │   └── migrations/
│   ├── notification/
│   │   └── migrations/
│   └── media/
│       └── migrations/
└── shared/
    └── migrations/
        ├── 000001_create_extensions.up.sql
        └── 000001_create_extensions.down.sql
```

---

## 📝 Naming Conventions

### Migration File Naming

```
{version}_{description}.{direction}.sql

{version}     : Sequential number (000001, 000002, etc.) or timestamp (20250118120000)
{description} : Snake_case description of what the migration does
{direction}   : "up" for apply, "down" for rollback

Examples:
000001_init.up.sql
000001_init.down.sql
000002_create_users_table.up.sql
000002_create_users_table.down.sql
20250118120000_add_index_to_products.up.sql
20250118120000_add_index_to_products.down.sql
```

### Version Numbering

```bash
# Sequential (recommended for teams)
000001
000002
000003

# Timestamp (alternative)
20250118120000
20250118130000
20250118140000
```

---

## 📄 Migration File Template

### Up Migration Template

```sql
-- +migrate Up
-- Migration: Create users table
-- Created at: 2025-01-18

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create enum types
CREATE TYPE user_role AS ENUM ('customer', 'vendor', 'admin');

-- Create table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    email VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    role user_role NOT NULL DEFAULT 'customer',
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Add comments
COMMENT ON TABLE users IS 'User accounts untuk autentikasi';
COMMENT ON COLUMN users.id IS 'Unique identifier (UUID)';

-- Create indexes
CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_role ON users(role) WHERE deleted_at IS NULL;

-- Create constraints
ALTER TABLE users ADD CONSTRAINT uq_users_email UNIQUE (email);
```

### Down Migration Template

```sql
-- +migrate Down
-- Migration: Rollback create users table

-- Drop constraints
ALTER TABLE users DROP CONSTRAINT IF EXISTS uq_users_email;

-- Drop indexes
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_role;

-- Drop table
DROP TABLE IF EXISTS users;

-- Drop enum types
DROP TYPE IF EXISTS user_role;
```

---

## 🚀 Running Migrations

### Development Environment

```bash
# Run all pending migrations for a service
migrate -path ./services/auth/migrations \
        -database "postgres://postgres:password@localhost:5433/auth_db?sslmode=disable" \
        up

# Rollback last migration
migrate -path ./services/auth/migrations \
        -database "postgres://postgres:password@localhost:5433/auth_db?sslmode=disable" \
        down 1

# Rollback all migrations
migrate -path ./services/auth/migrations \
        -database "postgres://postgres:password@localhost:5433/auth_db?sslmode=disable" \
        down

# Check migration version
migrate -path ./services/auth/migrations \
        -database "postgres://postgres:password@localhost:5433/auth_db?sslmode=disable" \
        version

# Force migration version (use with caution)
migrate -path ./services/auth/migrations \
        -database "postgres://postgres:password@localhost:5433/auth_db?sslmode=disable" \
        force 20250118120000
```

### Using Makefile

```makefile
# Makefile
.PHONY: migrate-up migrate-down migrate-create migrate-version

# Database URLs
AUTH_DB_URL = postgres://postgres:$(DB_PASSWORD)@localhost:5433/auth_db?sslmode=disable
USER_DB_URL = postgres://postgres:$(DB_PASSWORD)@localhost:5434/user_db?sslmode=disable
VENDOR_DB_URL = postgres://postgres:$(DB_PASSWORD)@localhost:5435/vendor_db?sslmode=disable
PRODUCT_DB_URL = postgres://postgres:$(DB_PASSWORD)@localhost:5436/product_db?sslmode=disable
TRANSACTION_DB_URL = postgres://postgres:$(DB_PASSWORD)@localhost:5437/transaction_db?sslmode=disable

# Migrate all services
migrate-up:
	@echo "Migrating auth_db..."
	@migrate -path services/auth/migrations -database "$(AUTH_DB_URL)" up
	@echo "Migrating user_db..."
	@migrate -path services/user/migrations -database "$(USER_DB_URL)" up
	@echo "Migrating vendor_db..."
	@migrate -path services/vendor/migrations -database "$(VENDOR_DB_URL)" up
	@echo "Migrating product_db..."
	@migrate -path services/product/migrations -database "$(PRODUCT_DB_URL)" up
	@echo "Migrating transaction_db..."
	@migrate -path services/transaction/migrations -database "$(TRANSACTION_DB_URL)" up
	@echo "All migrations completed!"

# Migrate specific service
migrate-up-%:
	@echo "Migrating $*..."
	@migrate -path services/$*/migrations -database "$($*_DB_URL)" up

# Rollback last migration for all services
migrate-down:
	@echo "Rolling back auth_db..."
	@migrate -path services/auth/migrations -database "$(AUTH_DB_URL)" down 1
	@echo "Rolling back user_db..."
	@migrate -path services/user/migrations -database "$(USER_DB_URL)" down 1
	@echo "Done!"

# Create new migration
migrate-create:
	@read -p "Enter service name: " service; \
	read -p "Enter migration name: " name; \
	migrate create -ext sql -dir services/$$service/migrations -seq $$name

# Check version
migrate-version:
	@echo "auth_db:" && migrate -path services/auth/migrations -database "$(AUTH_DB_URL)" version
	@echo "user_db:" && migrate -path services/user/migrations -database "$(USER_DB_URL)" version
```

### Programmatic migrations (Go library) – Auth & User

Auth Service dan User Service memakai **library** golang-migrate di dalam aplikasi. Migrasi dijalankan otomatis saat service start (sebelum koneksi pool dipakai), sehingga tidak perlu menjalankan CLI `migrate` secara manual di lingkungan dev.

**Dependency (sudah ditambahkan di `go.mod`):**

```bash
# Di dalam services/auth-service atau services/user-service
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file
```

**Lokasi kode:**

| Service        | Package migrasi     | Pemanggilan di main                    |
|----------------|--------------------|----------------------------------------|
| Auth Service   | `pkg/migrate`      | `migrate.Up(cfg.Database.DSN(), "file://migrations")` sebelum `database.Connect` |
| User Service   | `pkg/migrate`      | Sama seperti Auth Service             |

**Alur saat service start:**

1. Load config (termasuk DSN database).
2. Panggil `migrate.Up(dsn, "file://migrations")` — semua migrasi yang belum jalan akan di-apply.
3. Bila tidak ada migrasi baru, `ErrNoChange` diabaikan (dianggap sukses).
4. Setelah itu koneksi pool ke database dibuat dan server HTTP dijalankan.

**Catatan:**

- Jalankan binary dari **root folder service** (mis. `services/auth-service` atau `services/user-service`) agar path `file://migrations` mengarah ke folder `migrations` yang benar.
- Di production, jika ingin migrasi dijalankan terpisah (mis. lewat job/CI), bisa nonaktifkan pemanggilan `migrate.Up` di main (env var atau build tag) dan tetap pakai CLI `migrate` seperti di bagian "Running Migrations" di atas.

---

## 📊 Migration Order

### Phase 1: Core Services (M1)

```bash
# 1. Auth Service
migrate -path services/auth/migrations -database "$(AUTH_DB_URL)" up

# 2. User Service (depends on auth)
migrate -path services/user/migrations -database "$(USER_DB_URL)" up

# 3. Vendor Service (depends on auth)
migrate -path services/vendor/migrations -database "$(VENDOR_DB_URL)" up
```

### Phase 2: Product Services (M2)

```bash
# 4. Product Service (depends on vendor, user)
migrate -path services/product/migrations -database "$(PRODUCT_DB_URL)" up

# 5. Media Service
migrate -path services/media/migrations -database "$(MEDIA_DB_URL)" up
```

### Phase 3: Transaction Services (M3-M4)

```bash
# 6. Transaction Service (depends on product, vendor, user)
migrate -path services/transaction/migrations -database "$(TRANSACTION_DB_URL)" up

# 7. Shipping Service
migrate -path services/shipping/migrations -database "$(SHIPPING_DB_URL)" up

# 8. Promotion Service
migrate -path services/promotion/migrations -database "$(PROMOTION_DB_URL)" up
```

### Phase 4: Support Services (M5-M6)

```bash
# 9. Notification Service
migrate -path services/notification/migrations -database "$(NOTIFICATION_DB_URL)" up
```

---

## ✅ Best Practices

### 1. Always Make Migrations Reversible

```sql
-- ✅ Good: Reversible
-- +migrate Up
ALTER TABLE users ADD COLUMN phone VARCHAR(20);

-- +migrate Down
ALTER TABLE users DROP COLUMN IF EXISTS phone;

-- ❌ Bad: Not reversible
-- +migrate Up
DROP TABLE users;

-- +migrate Down
-- Cannot recover dropped table with data!
```

### 2. Use Transactions for Complex Migrations

```sql
-- +migrate Up
BEGIN;

-- Multiple operations
ALTER TABLE orders ADD COLUMN status VARCHAR(50);
UPDATE orders SET status = 'pending' WHERE status IS NULL;
CREATE INDEX idx_orders_status ON orders(status);

COMMIT;

-- +migrate Down
BEGIN;

DROP INDEX IF EXISTS idx_orders_status;
ALTER TABLE orders DROP COLUMN IF EXISTS status;

COMMIT;
```

### 3. Handle Large Tables Carefully

```sql
-- For large tables, avoid locking the entire table

-- ❌ Bad: Locks entire table
ALTER TABLE large_table ADD COLUMN new_column VARCHAR(255);

-- ✅ Good: Add column with default in batches
-- Step 1: Add column without default
ALTER TABLE large_table ADD COLUMN new_column VARCHAR(255);

-- Step 2: Update in batches
UPDATE large_table SET new_column = 'default_value' 
WHERE id IN (SELECT id FROM large_table WHERE new_column IS NULL LIMIT 1000);
-- Repeat until all rows updated

-- Step 3: Add NOT NULL constraint
ALTER TABLE large_table ALTER COLUMN new_column SET NOT NULL;
```

### 4. Create Indexes Concurrently

```sql
-- For production databases, create indexes concurrently to avoid locks

-- +migrate Up
CREATE INDEX CONCURRENTLY idx_products_name ON products(name);

-- +migrate Down
DROP INDEX CONCURRENTLY IF EXISTS idx_products_name;
```

### 5. Test Migrations Locally First

```bash
# Always test migrations in this order:
# 1. Local development database
# 2. Staging database
# 3. Production database (with backup)

# Run migration with dry-run (if supported)
migrate -path ./migrations -database "$DB_URL" up --dry-run
```

### 6. Backup Before Production Migration

```bash
# Create backup before migration
pg_dump -U postgres -h localhost -p 5433 auth_db > auth_db_backup_$(date +%Y%m%d_%H%M%S).sql

# Or use pg_dumpall for all databases
pg_dumpall -U postgres > all_databases_backup_$(date +%Y%m%d_%H%M%S).sql

# Restore if needed
psql -U postgres -h localhost -p 5433 auth_db < auth_db_backup_20250118.sql
```

---

## 🌱 Seeding

### Seed File Structure

```
services/auth/seeds/
├── 001_users.seed.sql
├── 002_admin_users.seed.sql
└── 003_test_users.seed.sql
```

### Example Seed File

```sql
-- seeds/001_admin_users.seed.sql
-- This file is for development/testing only, DO NOT run in production

-- Insert admin user
INSERT INTO users (id, email, password, role, is_verified, full_name)
VALUES (
    uuid_generate_v7(),
    'admin@iqmalrpedia.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYIBwtk4dca',  -- password: admin123
    'admin',
    TRUE,
    'System Admin'
) ON CONFLICT (email) DO NOTHING;

-- Insert test vendor
INSERT INTO users (id, email, password, role, is_verified, full_name)
VALUES (
    uuid_generate_v7(),
    'vendor@example.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYIBwtk4dca',
    'vendor',
    TRUE,
    'Test Vendor'
) ON CONFLICT (email) DO NOTHING;
```

### Run Seeds

```bash
# Run seed file
psql -U postgres -h localhost -p 5433 -d auth_db -f services/auth/seeds/001_admin_users.seed.sql

# Using Makefile
make seed-auth
make seed-all
```

---

## 🔄 CI/CD Integration

### GitHub Actions

```yaml
# .github/workflows/migrate.yml
name: Database Migration

on:
  push:
    branches: [main, develop]
    paths:
      - 'services/*/migrations/**'

jobs:
  migrate-staging:
    runs-on: ubuntu-latest
    environment: staging
    steps:
      - uses: actions/checkout@v4
      
      - name: Install migrate
        run: |
          curl -L https://packagecloud.io/golang-migrate/migrate/gpgkey | sudo apt-key add -
          echo "deb https://packagecloud.io/golang-migrate/migrate/ubuntu/ $(lsb_release -sc) main" | sudo tee /etc/apt/sources.list.d/migrate.list
          sudo apt-get update && sudo apt-get install -y migrate
      
      - name: Run migrations
        env:
          DB_PASSWORD: ${{ secrets.STAGING_DB_PASSWORD }}
        run: |
          make migrate-up
```

---

## 🚨 Troubleshooting

### Common Issues

#### 1. Dirty Database Version

```bash
# Error: Dirty database version
# Solution: Force the version and fix manually

migrate -path ./migrations -database "$DB_URL" force 20250118120000
```

#### 2. Migration Locked

```bash
# Check for lock
psql -d auth_db -c "SELECT * FROM schema_migrations;"

# If dirty, check the migration file and fix manually
# Then mark as clean
migrate -path ./migrations -database "$DB_URL" force 20250118120000
```

#### 3. Foreign Key Violation

```sql
-- If rollback fails due to FK
-- Drop FK constraint first
ALTER TABLE child_table DROP CONSTRAINT fk_parent;

-- Then drop parent table
DROP TABLE parent_table;
```

#### 4. Index Already Exists

```sql
-- Use IF NOT EXISTS or IF EXISTS
CREATE INDEX IF NOT EXISTS idx_name ON table(column);
DROP INDEX IF EXISTS idx_name;
```

### Reset Database

```bash
# ⚠️ WARNING: This will delete all data!

# Drop and recreate database
psql -U postgres -c "DROP DATABASE IF EXISTS auth_db;"
psql -U postgres -c "CREATE DATABASE auth_db;"

# Run migrations
migrate -path services/auth/migrations -database "$AUTH_DB_URL" up
```

---

## 📋 Checklist

### Before Each Migration

- [ ] Backup database (production)
- [ ] Test migration locally
- [ ] Verify down migration works
- [ ] Check for data loss
- [ ] Estimate execution time
- [ ] Notify team if migration is risky

### After Each Migration

- [ ] Verify migration success
- [ ] Check application functionality
- [ ] Update documentation if needed
- [ ] Commit migration files

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
