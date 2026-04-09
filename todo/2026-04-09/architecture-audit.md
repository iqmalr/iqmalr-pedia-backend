# Architecture Compliance Audit — 2026-04-09

**Scope:** auth, user, vendor, product, search, transaction, admin
**Depth:** Medium (stack, port, DB, inter-service comms, Kong, auth flow)
**Reference:** `iqmalr-pedia-docs/00-architecture-overview.md` + `01-architecture-decision-records.md`

---

## Summary

| Service | PASS | DEVIATION | MISSING | Catatan |
|---|---|---|---|---|
| auth-service | 8 | 3 | 5 | No Dockerfile, no RabbitMQ, no Bluemonday |
| user-service | 7 | 3 | 6 | No Dockerfile, no UUIDv7, no Redis |
| vendor-service | 8 | 3 | 4 | PORT CONFLICT (8084 vs spec 8083) |
| product-service | 9 | 2 | 4 | No Dockerfile, no RabbitMQ |
| search-service | 7 | 3 | 5 | No Dockerfile, no UUIDv7, no RabbitMQ |
| transaction-service | 9 | 2 | 4 | No RabbitMQ, no Bluemonday |
| admin-service | 10 | 2 | 3 | Port 8090 not in arch overview |

---

## Critical Findings

### 1. PORT CONFLICT — vendor-service vs product-service (keduanya 8084)

- **Severity:** CRITICAL
- **Expected (Architecture Overview):** vendor=8083, product=8084
- **Actual:** vendor config default=8084, product config default=8084
- **Kong:** vendor-service upstream -> :8084, product-service -> host.docker.internal:8084
- **ADR:** Tidak ada
- **Impact:** Kalau keduanya jalan di host yang sama tanpa env override, port tabrakan
- **Action:** Fix vendor-service config default ke 8083

### 2. admin-service tidak ada di Architecture Overview

- **Severity:** MEDIUM
- **Detail:** Overview hanya list 9 service (auth s/d notification). admin-service (port 8090) tidak tercantum
- **ADR:** Tidak ada
- **Action:** Update `00-architecture-overview.md` — tambah admin-service (8090, admin_db)

### 3. RabbitMQ tidak diimplementasi di satupun service

- **Severity:** HIGH
- **Expected (ADR-004, ADR-013):** REST untuk sync, RabbitMQ untuk async events + Outbox pattern
- **Actual:** 0/7 service punya dependency RabbitMQ/AMQP
- **Events yang belum emit:** user.registered, vendor.verified, product.created, product.updated, order.created, order.paid, dll
- **Noop stubs:** admin-service punya NoopVendorEventPublisher, NoopProductEventPublisher
- **Action:** Wire RabbitMQ saat mulai notification-service (M7). Dokumentasikan deferral ini

### 4. Bluemonday tidak dipakai di satupun service

- **Severity:** MEDIUM
- **Expected (ADR-006):** Semua string input disanitasi via Bluemonday di service layer
- **Actual:** 0/7 service import atau pakai bluemonday
- **Action:** Tambahkan ke service yang terima user text input (product descriptions, vendor profiles, user profiles)

### 5. Google Wire tidak dipakai di satupun service

- **Severity:** LOW
- **Expected (Architecture Overview):** `wire/` directory dengan DI setup per service
- **Actual:** Semua 7 service pakai manual DI di cmd/main.go
- **Action:** Putuskan: adopt Wire atau update architecture overview ke manual DI

---

## Detail Cross-check

### STK — Stack

| ID | Criteria | auth | user | vendor | product | search | transaction | admin |
|---|---|---|---|---|---|---|---|---|
| STK-01 | Go 1.22+ | PASS (1.26) | PASS (1.24) | PASS (1.24) | PASS (1.26) | PASS (1.24) | PASS (1.24) | PASS (1.25) |
| STK-02 | Gin framework | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| STK-03 | PostgreSQL (GORM+pgx) | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| STK-04 | Redis | PASS | MISSING | MISSING | MISSING | MISSING | PASS | PASS |
| STK-05 | RabbitMQ (amqp091) | MISSING | MISSING | MISSING | MISSING | MISSING | MISSING | MISSING |
| STK-06 | Elasticsearch | N/A | N/A | N/A | N/A | PASS | N/A | N/A |
| STK-07 | golang-migrate | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| STK-08 | golang-jwt v5 | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| STK-09 | UUIDv7 | PASS | MISSING | MISSING | PASS | MISSING | PARTIAL | PASS |
| STK-10 | Bluemonday (ADR-006) | MISSING | MISSING | MISSING | MISSING | MISSING | MISSING | MISSING |
| STK-11 | Viper config | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| STK-12 | Zap logger | PASS | MISSING | MISSING | MISSING | MISSING | PASS | PASS |
| STK-13 | Wire DI | MISSING | MISSING | MISSING | MISSING | MISSING | MISSING | MISSING |

### PORT — Port Assignment

| ID | Service | Expected | Actual | Status |
|---|---|---|---|---|
| PORT-01 | auth-service | 8081 | 8081 | PASS |
| PORT-02 | user-service | 8082 | 8082 | PASS |
| PORT-03 | vendor-service | 8083 | 8084 | DEVIATION (no ADR) |
| PORT-04 | product-service | 8084 | 8084 | PASS |
| PORT-05 | search-service | 8085 | 8085 | PASS |
| PORT-06 | transaction-service | 8086 | 8086 | PASS |
| PORT-07 | admin-service | N/A (not in overview) | 8090 | DEVIATION (no ADR) |

### GW — Kong Gateway

| ID | Criteria | Status | Detail |
|---|---|---|---|
| GW-01 | Kong as single entry point | PASS | Port 8000/8443 |
| GW-02 | auth-service route | PASS | /api/v1/auth -> :8081 |
| GW-03 | user-service route | PASS | /api/v1/users -> :8082 |
| GW-04 | vendor-service route | PASS | /api/v1/vendors -> vendor-service:8084 |
| GW-05 | product-service route | PASS | /api/v1/products -> :8084 |
| GW-06 | search-service route | PASS | /api/v1/search -> :8085 |
| GW-07 | transaction-service route | PASS | /api/v1/orders,cart,checkout,payments -> :8086 |
| GW-08 | admin-service route | PASS | /api/v1/admin -> admin-service:8090 (CORS + rate-limit) |
| GW-09 | SSL termination | PASS | Kong handles 8443 |

### AUTH — Authentication

| ID | Criteria | Status | Detail |
|---|---|---|---|
| AUTH-01 | JWT access + refresh token | PASS | auth-service implements both |
| AUTH-02 | X-Internal-Token for S2S | PASS | admin->(user,vendor,product,transaction), auth->user, vendor->user |
| AUTH-03 | Token blacklist via Redis | PASS | auth-service uses Redis for token revocation |

### DATA — Data Isolation

| ID | Criteria | Status | Detail |
|---|---|---|---|
| DATA-01 | DB per service | PASS | auth_db, user_db, vendor_db, product_db, search_db, transaction_db, admin_db |
| DATA-02 | No cross-DB queries | PASS | Semua inter-service via REST client |
| DATA-03 | Postgres init scripts | PARTIAL | Hanya transaction_db + admin_db punya init script |
| DATA-04 | auth_db init script | MISSING | Tidak ada di docker-entrypoint-initdb.d |
| DATA-05 | user_db init script | MISSING | Tidak ada |
| DATA-06 | product_db init script | MISSING | Tidak ada |
| DATA-07 | search_db init script | MISSING | Tidak ada |

### COMM — Communication

| ID | Criteria | Status | Detail |
|---|---|---|---|
| COMM-01 | Sync REST untuk critical ops | PASS | Stock check, user validation, vendor verification via HTTP |
| COMM-02 | Async RabbitMQ untuk events | MISSING | Tidak diimplementasi (ADR-004, ADR-013) |
| COMM-03 | Outbox pattern | MISSING | Tidak diimplementasi (ADR-013) |
| COMM-04 | Event types table | MISSING | 0 dari 10 event type yang produce/consume |

### OBS — Observability

| ID | Criteria | auth | user | vendor | product | search | transaction | admin |
|---|---|---|---|---|---|---|---|---|
| OBS-01 | GET /health | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| OBS-02 | GET /ready (DB check) | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| OBS-03 | Graceful shutdown | PASS | PASS | PASS | PASS | PASS | PASS | PASS |

### STRUCT — Structure & Conventions

| ID | Criteria | auth | user | vendor | product | search | transaction | admin |
|---|---|---|---|---|---|---|---|---|
| STRUCT-01 | Standard folder layout | PASS | PASS | PASS | PASS | PASS | PASS | PASS |
| STRUCT-02 | Dockerfile (multi-stage) | MISSING | MISSING | PASS | MISSING | MISSING | PASS | PASS |
| STRUCT-03 | .env.example | PASS | PASS | PASS | PASS | PASS | PASS | PASS |

### SEC — Security

| ID | Criteria | Status | Detail |
|---|---|---|---|
| SEC-01 | Bluemonday sanitization | MISSING | 0/7 services (ADR-006) |
| SEC-02 | Rate limiting | PASS | Kong handles; admin punya 60/min |
| SEC-03 | Idempotency keys | MISSING | 0/7 services; kritis untuk transaction-service |
| SEC-04 | RBAC | PASS | auth-service (customer/vendor), admin-service (admin/super_admin/moderator/finance/support) |

---

## Go Version Inconsistency

| Service | Go Version |
|---|---|
| auth-service | 1.26 |
| user-service | 1.24.0 |
| vendor-service | 1.24.0 |
| product-service | 1.26 |
| search-service | 1.24.0 |
| transaction-service | 1.24.0 |
| admin-service | 1.25.0 |

Semua memenuhi minimum 1.22+ tapi tidak seragam.

---

## Action Items

| Priority | Item | Owner | ADR Ref |
|---|---|---|---|
| P0 | Fix vendor-service port default: 8084 -> 8083 | @backend | - |
| P0 | Update `00-architecture-overview.md`: tambah admin-service (8090, admin_db) | @docs | - |
| P1 | Tambah Dockerfile: auth, user, product, search | @devops | - |
| P1 | Tambah Postgres init scripts: auth_db, user_db, product_db, search_db | @devops | - |
| P2 | Tambah Bluemonday sanitization ke service dengan user input | @backend | ADR-006 |
| P2 | Implementasi RabbitMQ + events (bundle dengan notification-service M7) | @backend+devops | ADR-004, ADR-013 |
| P2 | Tambah idempotency keys ke transaction-service payment endpoints | @backend | - |
| P3 | Standardisasi Go version di semua service | @backend | ADR-002 |
| P3 | Standardisasi UUIDv7 di user-service, search-service | @backend | ADR-007 |
| P3 | Putuskan Wire DI vs manual DI -> update arch overview | @tech-lead | - |
| P3 | Tambah Zap structured logging ke user, vendor, product, search | @backend | - |

---

## Scope Decisions (bukan deviasi)

- Shipping, promotion, notification, media services masih Pending — tidak diaudit
- search-service diaudit penuh meski WIP
- ClickHouse analytics deferred ke M8
- RabbitMQ deferral pragmatis (belum ada consumer service) tapi perlu didokumentasikan
