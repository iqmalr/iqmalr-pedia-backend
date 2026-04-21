# Next Steps — 2026-04-09

## Status Recap

### Selesai hari ini
- [x] M6 Admin & Reporting — 10/10 task, 307+ tests, pushed ke `feat/admin-reporting`
- [x] Architecture Compliance Audit — semua 7 service diaudit
- [x] P0: Fix vendor-service port 8084 → 8083
- [x] P0: Tambah admin-service ke architecture overview
- [x] P1: Dockerfiles untuk auth, user, product, search
- [x] P1: Postgres init scripts (auth_db, user_db, product_db, search_db)
- [x] P2: Bluemonday sanitization (vendor, user, product)
- [x] P2: Idempotency keys (transaction-service payment endpoints)
- [x] P3: Go 1.26 semua service
- [x] P3: UUIDv7 di user-service + search-service
- [x] P3: Architecture overview Wire → manual DI
- [x] P3: Zap logging di user, vendor, product, search

### Pending
- [ ] PR `feat/admin-reporting` → `master` (user handle sendiri)

---

## Prioritized Next Work

### 1. REST Upstream Gaps (dari M6 admin-service)

Quick wins — endpoint internal yang di-stub TODO(upstream) di admin-service. Mengerjakan ini langsung "menghidupkan" report/dashboard admin yang sekarang return zero-fill.

| # | Service target | Endpoint | Konsumer | Effort |
|---|---|---|---|---|
| 1a | vendor-service | `GET /internal/vendors/performance` | admin reports/vendors | Medium |
| 1b | user-service | `GET /internal/users/cohort` | admin reports/customers | Medium |
| 1c | transaction-service | `GET /internal/orders/retention-cohort` | admin reports/customers | Medium |
| 1d | promotion-service | `GET /internal/coupons/usage-aggregate` | admin reports/promotions | Blocked (service belum ada) |

**Catatan:** 1d blocked sampai promotion-service dibuat (M5/M7). Fokus 1a-1c dulu.

### 2. Selesaikan search-service (WIP)

search-service sudah punya skeleton tapi statusnya masih WIP. Perlu:
- [ ] Review gap vs `05-search-service-api.md`
- [ ] Implementasi endpoint yang belum ada
- [ ] Elasticsearch indexing worker (product sync)
- [ ] Integration dengan product-service events (nanti setelah RabbitMQ)

### 3. RabbitMQ + notification-service (M7 scope)

Ini satu paket besar:
- [ ] Setup RabbitMQ di docker-compose + Kong
- [ ] Implementasi notification-service (email, push, in-app)
- [ ] Wire event producers di service yang sudah ada (admin, vendor, product, transaction)
- [ ] Wire event consumers di notification-service + search-service
- [ ] Replace NoopPublishers di admin-service dengan real publishers

### 4. Remaining services

| Service | PRD | Dependency |
|---|---|---|
| promotion-service | M5 | Bisa standalone, unblocks 1d |
| shipping-service | M5 | Butuh FedEx account / stub |
| media-service | M2 | Cloudinary sudah inline di vendor+product, ini refactor ke dedicated service |

### 5. Non-functional / DevOps

- [ ] Prometheus + Grafana setup (ADR-014)
- [ ] Loki log aggregation (ADR-014)
- [ ] golangci-lint CI/CD pipeline (ADR-016)
- [ ] k6 load tests (ADR-015)
- [ ] Kubernetes manifests (ADR-005)

---

## Recommended Order

```
Phase 1 (Backend gaps)
  1a. vendor-service /internal/vendors/performance
  1b. user-service /internal/users/cohort
  1c. transaction-service /internal/orders/retention-cohort

Phase 2 (WIP cleanup)
  2. Selesaikan search-service

Phase 3 (New services)
  3a. promotion-service (unblocks 1d)
  3b. RabbitMQ + notification-service

Phase 4 (Remaining)
  4a. shipping-service
  4b. media-service (refactor)

Phase 5 (Infra & Quality)
  5. Observability, CI/CD, load tests, K8s
```

---

## Decision needed dari user

- Mau mulai dari Phase 1 (REST gaps) atau Phase 2 (search-service)?
- promotion-service mau dikerjakan kapan? (unblocks admin reports/promotions)
- Shipping service: pakai FedEx sungguhan atau stub?
