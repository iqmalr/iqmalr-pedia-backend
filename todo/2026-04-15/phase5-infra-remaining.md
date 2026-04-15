# Phase 5 — Remaining Infra & Quality Tasks

**Date:** 2026-04-15
**Depends on:** Prometheus + Grafana already in docker-compose, golangci-lint config done

---

## 1. Loki Log Aggregation

**Priority:** P2 — centralized logging for all services
**Effort:** Small-Medium

### Tasks
- [x] Add Loki (v2.9.4) to docker-compose
- [x] Add Promtail with Docker SD to collect all container logs
- [x] Configure Promtail pipeline: JSON parsing (zap), level label extraction
- [x] Auto-provision Loki + Prometheus datasources in Grafana
- [ ] Create basic log dashboard (filter by service, level, time range) — do in Grafana UI

### Notes
- ADR-014 decided on Prometheus + Grafana + Loki stack
- All services already use zap structured logging (JSON in production)
- Promtail can scrape Docker container logs via `/var/lib/docker/containers`

---

## 2. k6 Load Tests

**Priority:** P3 — performance baseline
**Effort:** Medium

### Tasks
- [x] Create k6 load test scripts for critical paths:
  - [x] `tests/k6/auth-login.js` — POST /auth/login (p95 < 200ms)
  - [x] `tests/k6/product-list.js` — GET /products (p95 < 300ms)
  - [x] `tests/k6/search.js` — GET /search?q=... (p95 < 500ms)
  - [x] `tests/k6/shipping-calculate.js` — POST /shipping/calculate (p95 < 500ms)
  - [x] `tests/k6/checkout-flow.js` — multi-step smoke test (p95 < 1000ms)
  - [x] `tests/k6/config.js` — shared config (smoke/load/stress presets)
  - [x] `tests/k6/run.sh` — runner script
- [ ] Document baseline metrics after first run
- [ ] Add k6 Prometheus remote write (optional)

### Target Metrics
- Auth login: < 200ms p95
- Product list: < 300ms p95
- Search: < 500ms p95
- Shipping calculate (cached): < 100ms p95

---

## 3. Kubernetes Manifests

**Priority:** P3 — production deployment readiness
**Effort:** Large

### Tasks
- [ ] Create `infrastructure/k8s/` directory structure
- [ ] Namespace: `iqmalrpedia`
- [ ] Per-service manifests (11 services):
  - [ ] Deployment (replicas, resource limits, env from ConfigMap/Secret)
  - [ ] Service (ClusterIP)
  - [ ] HorizontalPodAutoscaler (CPU-based)
- [ ] Infrastructure manifests:
  - [ ] PostgreSQL StatefulSet (or managed DB reference)
  - [ ] Redis Deployment
  - [ ] RabbitMQ StatefulSet (or operator)
  - [ ] Elasticsearch StatefulSet
- [ ] Kong Ingress Controller (or Ingress resources)
- [ ] ConfigMap for shared env (JWT secrets, internal tokens)
- [ ] Secrets for sensitive values (DB passwords, API keys)
- [ ] Prometheus + Grafana + Loki Helm values or manifests
- [ ] Kustomize overlays: `base/`, `overlays/dev/`, `overlays/prod/`

### Notes
- ADR-005: Kubernetes on VPS (not managed K8s)
- Consider k3s for lightweight single-node deployment (porto/demo)
- Health checks already on /health and /ready per service

---

## 4. Prometheus Metrics Rollout (Remaining Services)

**Priority:** P3 — shipping-service done as reference
**Effort:** Small (copy pattern to other services)

### Tasks
- [ ] Copy `pkg/metrics/prometheus.go` to each service
- [ ] Add `promhttp.Handler()` to routes.go in each service
- [ ] Add `metrics.GinMiddleware()` to main.go in each service
- [ ] Add `github.com/prometheus/client_golang` to each go.mod
- [ ] Services to update: auth, user, vendor, product, search, transaction, promotion, notification, media, admin

### Notes
- Shipping-service is the reference implementation
- Pattern: 3 files to touch per service (routes.go, main.go, go.mod)
