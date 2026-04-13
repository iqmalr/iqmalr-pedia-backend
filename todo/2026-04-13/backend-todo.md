# Backend TODO List — iqmalr-pedia

**Updated:** 2026-04-13 (end of session)

---

## Selesai Hari Ini

- [x] RabbitMQ event publishers: product-service (product.events) + vendor-service (vendor.events)
- [x] Replace NoopPublishers — all services now try real RabbitMQ first, Noop only as fallback
- [x] Docker-compose full stack: 17 services (was 6)
- [x] Added to docker-compose: auth, user, product, search, shipping, media, elasticsearch
- [x] Kong routes updated: all upstreams → container names (no more host.docker.internal)
- [x] RabbitMQ port 5672 exposed to host
- [x] Postgres init scripts: promotion_db, shipping_db, media_db
- [x] shipping-service (placeholder): hardcoded rates, JNE/SiCepat/J&T, port 8087
- [x] media-service (Cloudinary): centralized upload/delete/list, port 3010
- [x] Refactor: product-service & vendor-service Cloudinary → media-service HTTP client
- [x] Cloudinary SDK removed from product-service & vendor-service (credentials only in media-service)

---

## Spec Compliance Review — 2026-04-13

### product-service

**PASS:** Structure, event publisher, media refactor, domain structs match DB, routes match contract, 8 migration pairs, build clean.

**FAIL:**
- [ ] P1: Event payload minimal — missing description, stock, images, tags. Search-service uses payload as ES doc body → fields won't be indexed. **Enrich `publishProductEvent` payload.**
- [ ] P1: No repository/service interfaces defined — CLAUDE.md mandates interface-based pattern. `ProductRepository` and `CategoryRepository` are concrete structs, not interfaces.
- [ ] P2: Reviews endpoints missing — contract endpoints 26-28 (GET/POST reviews, POST helpful) not implemented.
- [ ] P2: No auth middleware on protected routes — contract requires JWT on POST/PUT/DELETE.

**DEVIATION (acceptable):**
- `product.created` routing key has no consumer (search only binds approved/updated/taken_down)
- `product.rejected` published by admin-service only — correct separation
- `.env.example` still references Cloudinary vars (stale) — remove & add MEDIA_SERVICE_URL, RABBITMQ_URL
- No cursor-based pagination (contract mentions `cursor` param, implementation uses offset)

---

### vendor-service

**PASS:** Structure, RabbitMQ config, event publisher wiring, media refactor, all 21 routes registered, 6 migration pairs, build clean.

**FAIL:**
- [ ] P1: `UpdateStatus()` does NOT publish vendor events — notification-service expects `vendor.approved`/`vendor.rejected`/`vendor.suspended`. **Add `publishVendorEvent` in `UpdateStatus()`.**
- [ ] P2: Port mismatch — API contract says 8084, config defaults 8083. Align or update contract.
- [ ] P2: No repository interfaces — CLAUDE.md mandates interface-based. All repos are concrete structs.

**DEVIATION (acceptable):**
- `vendor.created`/`vendor.updated` routing keys have no consumer yet
- `.env.example` still references Cloudinary vars (stale) — remove & add MEDIA_SERVICE_URL
- `ErrMediaNotConfigured` message still says "set CLOUDINARY_URL" — update to MEDIA_SERVICE_URL
- `VendorService` accepts concrete `*client.MediaClient` not interface — minor

---

### shipping-service (placeholder)

**PASS:** Folder structure, file naming, config via struct, migration pairs, response envelope, health/ready, internal routes with token middleware.

**FAIL:**
- [ ] P2: Calculate request/response shape doesn't match contract — flat fields vs nested origin/destination/items structs.
- [ ] P2: Couriers response missing nested `services[]` per courier.
- [ ] P3: `shipping_providers` migration missing 10+ spec columns (api_endpoint, api_key, config JSONB, etc.)
- [ ] P3: `shipping_methods` migration missing 17+ spec columns (cutoff_time, cod_fee_percent, max dimensions, etc.)
- [ ] P3: No service/repository layers — CLAUDE.md mandates interface pattern.
- [ ] P3: Domain structs missing many columns that exist in migration.

**DEVIATION (intentional — placeholder):**
- 10 of 13 endpoints not implemented (shipment CRUD, tracking, zones, webhook, statistics)
- 4 DB tables not created (shipping_zones, shipping_rates, shipments, shipment_trackings)
- No RabbitMQ/event integration
- transaction-service still uses ShippingClientStub
- Full implementation blocked on courier API account

---

### media-service

**PASS:** Structure follows convention, interfaces defined (MediaService, MediaRepository), domain purity, migration pair present, 7 core endpoints match contract shapes, Cloudinary SDK correct, upload signature SHA-1 per spec, error codes match, internal routes, port 3010 matches contract.

**FAIL:**
- [ ] P1: DB schema diverges from spec — migration is Cloudinary-oriented, spec is storage-agnostic. Columns completely different. **Decision needed: update spec to Cloudinary-first, or update migration.**
- [ ] P1: `media_variants` schema mismatch — missing columns (file_path, file_size, quality, format).
- [ ] P2: Delete response missing `publicId` field (contract requires it).
- [ ] P2: List endpoint missing query params: `type`, `context`, `startDate`, `endDate`, `sort`.
- [ ] P2: List response missing `summary` block (byType counts, totalSize).
- [ ] P3: Missing DB tables: `media_folders`, `media_access_logs`.
- [ ] P3: `contains` helper in handler uses recursive string search — should use `strings.Contains`.
- [ ] P3: No role-based access control on endpoints (contract specifies customer/vendor/admin/service roles).

**DEVIATION (intentional — MVP):**
- Video endpoints (upload, thumbnail) — deferred
- Search, statistics, optimized URLs, webhook endpoints — deferred
- gRPC service — deferred
- Event publishing (media.uploaded/deleted) — deferred
- `versions` block in get-media response not populated (only single thumbnail)
- Owner field flat (ownerType/ownerId) vs contract nested (owner.type/owner.id)

---

## Remaining Work

### Priority 1 — Must Fix

- [x] product-service: enrich event payload for ES indexing (description, stock, images, tags)
- [x] vendor-service: add publishVendorEvent in UpdateStatus()
- [ ] media-service: decide DB schema direction → **DECIDED: Cloudinary-first** (current impl is correct)
- [ ] media-service: fix media_variants schema (add missing columns)
- [x] transaction-service: replace ShippingClientStub → HTTP call to shipping-service

### Priority 2 — Should Fix

- [x] product-service: add repository/service interfaces
- [x] vendor-service: add repository interfaces
- [x] product-service: implement reviews endpoints (contract 26-28)
- [ ] product-service: add auth middleware on protected routes
- [x] vendor-service: fix port mismatch (8083 vs contract 8084) — contract updated
- [x] media-service: add publicId in delete response
- [x] media-service: add missing list query params + summary block
- [x] shipping-service: align calculate request/response shapes with contract
- [x] Clean up .env.example files (remove Cloudinary, add MEDIA_SERVICE_URL, RABBITMQ_URL)
- [x] Fix stale error messages referencing Cloudinary

### Priority 3 — Nice to Have

- [ ] shipping-service: add missing migration columns
- [ ] shipping-service: add service/repository layers
- [ ] media-service: add media_folders + media_access_logs tables
- [ ] media-service: add role-based access control
- [ ] media-service: fix contains helper → strings.Contains

### Deferred Services/Endpoints

- [ ] media-service: video upload, search, statistics, optimized URLs, webhook, gRPC, events
- [ ] shipping-service: full shipment lifecycle (needs courier API account)
- [ ] promotion-service: /internal/coupons/usage-aggregate

### Phase 5 — Infra & Quality

- [ ] Prometheus + Grafana (ADR-014)
- [ ] Loki log aggregation
- [ ] golangci-lint CI/CD (ADR-016)
- [ ] k6 load tests (ADR-015)
- [ ] Kubernetes manifests (ADR-005)

### Notes

- media-service DB schema: Cloudinary-first decided — update spec doc to match implementation
- product-service: auth middleware still missing on protected routes
- media_variants schema needs columns: file_path, file_size, quality, format
