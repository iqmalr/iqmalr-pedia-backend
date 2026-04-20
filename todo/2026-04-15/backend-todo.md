# Backend TODO — 2026-04-15

**Carried from:** 2026-04-14

---

## Selesai Kemarin (2026-04-14)

- [x] product-service: JWT auth middleware on protected routes (POST/PUT/DELETE)
- [x] Docker compose full integration test — 17/17 services running
- [x] Fix: All Dockerfiles aligned to golang:1.26
- [x] Fix: auth/product/search tolerate missing .env in Docker
- [x] Fix: shipping-service uuid_generate_v7 → gen_random_uuid
- [x] Fix: transaction-service missing migrations COPY in Dockerfile
- [x] Fix: product-service migration backfill is_active → status
- [x] Fix: transaction-service migration indexes vendor_id on order_items
- [x] Fix: Gin route conflicts (:productId/:orderId → :id)
- [x] All .env files created for 11 services
- [x] media-service DB spec doc updated to Cloudinary-first
- [x] env-list.md added to .gitignore

---

## Remaining Work

### Priority 2 — Should Fix

- [x] media-service: fix media_variants schema (add file_size, quality, format columns) — done in `d646ed1`, spec doc synced
- [x] shipping-service: add missing migration columns — done in `d646ed1`
- [x] shipping-service: add service/repository layers — done in `5054efb`
- [x] shipping-service: RajaOngkir integration — done in `d11572c`
- [x] transaction-service: pass city_id to shipping-service — done in `ff5625e`

### Priority 3 — Nice to Have

- [x] media-service: add role-based access control on endpoints — write endpoints require vendor/admin role
- [x] media-service: fix `contains` helper → strings.Contains — already compliant, no change needed

### Deferred Endpoints

- [ ] media-service: video upload, search, statistics, optimized URLs, webhook, gRPC, events
- [ ] shipping-service: full shipment lifecycle — blocked on courier API account
- [x] promotion-service: /internal/coupons/usage-aggregate — unblocks admin reporting

### Phase 5 — Infra & Quality

- [x] Prometheus + Grafana (ADR-014) — docker-compose + prometheus.yml + /metrics on shipping-service
- [x] Loki log aggregation — Loki + Promtail in docker-compose, Grafana auto-provisioned datasources
- [x] golangci-lint config (ADR-016) — .golangci.yml created, runs per-service
- [x] k6 load tests (ADR-015) — 5 test scripts: auth, products, search, shipping, checkout
- [x] Kubernetes manifests (ADR-005) — Kustomize base + dev/prod overlays, 4core/8GB VPS target

---

## Suggested Focus

**Option A — Quality & CI:**
1. golangci-lint setup + fix lint warnings across all services
2. Prometheus + Grafana for metrics
3. k6 load test baseline

**Option B — Feature Completion:**
1. promotion-service /internal/coupons/usage-aggregate
2. media-service video upload + events
3. shipping-service service/repository layers

**Option C — Production Readiness:**
1. Kubernetes manifests for all services
2. Health check standardization
3. Loki log aggregation
4. Rate limiting + security hardening

---

## Service Health Summary (post-integration test)

| Service | Docker | Health | Auth | Events | Notes |
|---|---|---|---|---|---|
| postgres | ✅ Up | ✅ healthy | - | - | 8 databases initialized |
| redis | ✅ Up | ✅ healthy | - | - | |
| rabbitmq | ✅ Up | ✅ healthy | - | - | 5672 + 15672 exposed |
| elasticsearch | ✅ Up | ✅ healthy | - | - | Single-node, 256MB heap |
| kong | ✅ Up | ✅ healthy | - | - | All routes → container names |
| auth-service | ✅ Up | ✅ | ✅ | ✅ publisher | |
| user-service | ✅ Up | ✅ | ✅ | - | |
| vendor-service | ✅ Up | ✅ | ✅ | ✅ publisher | Media → media-service |
| product-service | ✅ Up | ✅ | ✅ NEW | ✅ publisher | Reviews + auth MW added |
| search-service | ✅ Up | ✅ | ✅ | ✅ consumer | ES index auto-created |
| transaction-service | ✅ Up | ✅ | ✅ | ✅ publisher | Shipping → shipping-service |
| admin-service | ✅ Up | ✅ healthy | ✅ | ✅ publisher | |
| promotion-service | ✅ Up | ✅ healthy | ✅ | ✅ publisher | |
| notification-service | ✅ Up | ✅ healthy | ✅ | ✅ consumer | SMTP wired (Mailtrap) |
| shipping-service | ✅ Up | ✅ | ✅ | - | Placeholder, hardcoded rates |
| media-service | ✅ Up | ✅ | ✅ | - | Cloudinary wired |
| swagger-ui | ✅ Up | ✅ | - | - | Port 8080 |
