# Backend TODO List — iqmalr-pedia

**Updated:** 2026-04-09 (end of session)

---

## Selesai Hari Ini

- [x] M6 Admin & Reporting (10/10 task, 307+ tests)
- [x] Architecture Compliance Audit — 7 service
- [x] P0: vendor-service port fix (8084 → 8083)
- [x] P0: admin-service ditambahkan ke architecture overview
- [x] P1: Dockerfiles (auth, user, product, search)
- [x] P1: Postgres init scripts (auth_db, user_db, product_db, search_db)
- [x] P2: Bluemonday sanitization (vendor, user, product)
- [x] P2: Idempotency keys (transaction-service)
- [x] P3: Go 1.26 semua service
- [x] P3: UUIDv7 (user-service, search-service)
- [x] P3: Architecture overview Wire → manual DI
- [x] P3: Zap logging (user, vendor, product, search)
- [x] Phase 1: REST upstream gaps — sudah ada dari session sebelumnya (vendor/performance, users/cohort, orders/retention-cohort)
- [x] Phase 2: search-service — popular period filtering, field boost integration, Redis caching layer

---

## Remaining Work

### Phase 3 — New Services

- [ ] promotion-service (unblocks admin reports/promotions endpoint)
- [ ] RabbitMQ setup + notification-service
- [ ] Wire event producers/consumers across all services
- [ ] Replace NoopPublishers di admin-service

### Phase 4 — Remaining Services

- [ ] shipping-service
- [ ] media-service (refactor dari inline Cloudinary)

### Phase 5 — Infra & Quality

- [ ] Prometheus + Grafana (ADR-014)
- [ ] Loki log aggregation
- [ ] golangci-lint CI/CD (ADR-016)
- [ ] k6 load tests (ADR-015)
- [ ] Kubernetes manifests (ADR-005)

### Deferred

- [ ] RabbitMQ — bundle with notification-service (Phase 3)
- [ ] ES indexing worker in search-service — needs RabbitMQ
- [ ] promotion-service /internal/coupons/usage-aggregate — needs promotion-service
- [ ] Synonym/stop-word sync to ES analyzer — pipeline DevOps task
