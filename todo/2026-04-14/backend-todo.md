# Backend TODO — 2026-04-14

**Carried from:** 2026-04-13 spec compliance review

---

## Priority 1 — Should Fix

- [ ] product-service: add auth middleware on protected routes (POST/PUT/DELETE products, variants, images, reviews)
- [ ] media-service: update DB spec doc (`10-media-database.md`) to Cloudinary-first design (decision made 2026-04-13)
- [ ] media-service: fix media_variants schema — add missing columns (file_path, file_size, quality, format)

## Priority 2 — Nice to Have

- [ ] shipping-service: add missing migration columns to match spec (api_endpoint, api_key, config JSONB, cutoff_time, cod_fee_percent, max dimensions, etc.)
- [ ] shipping-service: add service/repository layers (currently handler queries DB directly)
- [ ] media-service: add media_folders + media_access_logs tables
- [ ] media-service: add role-based access control on endpoints
- [ ] media-service: fix `contains` helper → strings.Contains

## Priority 3 — Deferred Endpoints

- [ ] media-service: video upload, search, statistics, optimized URLs, webhook, gRPC, events
- [ ] shipping-service: full shipment lifecycle — blocked on courier API account (FedEx/JNE)
- [ ] promotion-service: /internal/coupons/usage-aggregate — unblocks admin reporting

## Phase 5 — Infra & Quality

- [ ] Prometheus + Grafana (ADR-014) — metrics collection + dashboards
- [ ] Loki log aggregation — centralized logging
- [ ] golangci-lint CI/CD (ADR-016) — automated code quality checks
- [ ] k6 load tests (ADR-015) — performance benchmarks
- [ ] Kubernetes manifests (ADR-005) — production deployment

## Suggested Focus for Tomorrow

**Option A — Quality First:**
1. Auth middleware for product-service (P1)
2. golangci-lint setup across all services
3. Fix remaining lint warnings (interface{} → any, rangeint, etc.)

**Option B — Feature Forward:**
1. Auth middleware for product-service (P1)
2. promotion-service /internal/coupons/usage-aggregate
3. Start Phase 5 with Prometheus + Grafana

**Option C — Polish & Deploy:**
1. Auth middleware for product-service (P1)
2. `docker compose up --build` full integration test
3. Fix any runtime issues discovered
4. Update spec docs to match Cloudinary-first decision

---

## Service Health Summary

| Service | Status | Events | Interfaces | Auth MW | Notes |
|---|---|---|---|---|---|
| auth-service | ✅ Done | ✅ | ✅ | ✅ | Reference implementation |
| user-service | ✅ Done | - | - | ✅ | No events needed |
| vendor-service | ✅ Done | ✅ | ✅ | ✅ | Cloudinary → media-service |
| product-service | ✅ Done | ✅ | ✅ | ❌ Missing | Reviews added, needs auth MW |
| search-service | 🚧 WIP | consumer ✅ | - | - | ES indexing via RabbitMQ |
| transaction-service | ✅ Done | ✅ | - | ✅ | ShippingStub → HTTP client |
| admin-service | ✅ Done | ✅ | - | ✅ | RabbitMQ vendor+product publishers |
| promotion-service | ✅ Done | ✅ | - | - | Missing /internal/coupons/usage-aggregate |
| notification-service | ✅ Done | consumer ✅ | - | - | Consumes all exchange events |
| shipping-service | 🟡 Placeholder | - | ❌ | ✅ | Hardcoded rates, needs courier API |
| media-service | ✅ Done | ❌ | ✅ | ✅ | Cloudinary-first, spec doc needs update |
