# Upcoming Tasks

**Date:** 2026-04-15

---

## 1. Update Architecture Overview Doc

**Priority:** P1 — doc harus reflect actual state
**File:** `iqmalr-pedia-docs/00-architecture-overview.md`

### Yang perlu diperbaiki:
- [x] Microservices table: tambah media-service (8090), fix admin-service port (8091), search-service punya search_db
- [x] Shipping description: "International rates, FedEx" → "Domestic shipping, RajaOngkir integration"
- [x] Go version: 1.22+ → 1.26
- [x] External Services table: hapus Stripe/FedEx/SendGrid/Twilio (belum), tambah RajaOngkir (done), Mailtrap (done), Cloudinary (done)
- [x] Project structure tree: tambah media-service, admin-service, hapus `apps/` dan `pkg/` global (tidak ada)
- [x] K8s manifest structure: update ke flat Kustomize layout (base/infra, base/services, overlays)
- [x] Resource limits: update ke actual budget (25m-150m CPU, 32Mi-128Mi per Go service)
- [x] External docs links: hapus Wire/Stripe/FedEx, tambah RajaOngkir/Prometheus/Grafana docs
- [x] Last Updated: 2026-04-15, version bump 1.1.0
- [x] Architecture diagram: tambah Media Svc, fix Admin port

---

## 2. Unit Tests (Showcase)

**Priority:** P2 — recruiter cek ada test atau tidak
**Target:** 2 services, 10-15 test functions total

### Service 1: shipping-service (baru dikerjakan)
- [ ] `internal/service/shipping_service_test.go`
  - [ ] TestCalculateShipping_NestedFormat_CallsRajaOngkir
  - [ ] TestCalculateShipping_FlatFormat_FallbackCityLookup
  - [ ] TestCalculateShipping_RajaOngkirDown_FallbackToMock
  - [ ] TestCalculateShipping_CacheHit_SkipsAPI
  - [ ] TestValidateAddress_CityFound
  - [ ] TestValidateAddress_CityNotFound
  - [ ] TestSyncLocations_SkipsIfAlreadySeeded

### Service 2: transaction-service (paling kompleks)
- [ ] `internal/service/checkout_service_test.go`
  - [ ] TestGetShippingMethods_HappyPath
  - [ ] TestGetShippingMethods_NoAddress_ReturnsError
  - [ ] TestSetShippingMethod_ValidMethod
  - [ ] TestProcessPayment_IdempotencyKey_DeduplicatesRequest
- [ ] `internal/service/order_service_test.go`
  - [ ] TestCreateOrder_HappyPath
  - [ ] TestCreateOrder_InsufficientStock_ReturnsError
  - [ ] TestCancelOrder_AlreadyShipped_ReturnsError

### Approach:
- Table-driven tests (Go convention)
- Mock interfaces (repository, external clients) — manual mocks, no gomock
- Test service layer only (business logic), skip handler/repo
- Focus on edge cases yang tunjukkan pemahaman domain

### Dependencies:
- Selesaikan task 1 (architecture doc) dulu supaya doc dan code in sync
- Baca service interfaces untuk design mock structs

---

## 3. Remaining Minor Items

### Nice to have (jika ada waktu):
- [ ] docker-compose: add init-db script untuk semua 11 databases (saat ini manual CREATE DATABASE)
- [ ] Grafana: import pre-built dashboard JSON untuk Go services (RED metrics)
- [ ] CI/CD: GitHub Actions workflow (lint → test → build → push image)
