# Refactor Shipping-Service → RajaOngkir Integration

**Status:** In Progress
**Priority:** P1 — replaces hardcoded rates with real courier data
**Blocked by:** Nothing (API key available)

---

## Overview

Replace shipping-service placeholder (hardcoded JNE/SiCepat/J&T rates) with real RajaOngkir API integration.

**API Key:** `NIFs5jCC9c8dfb6f19460346Nc4wvf35` (Shipping Cost API)
**Base URL:** `https://rajaongkir.com/api` (check docs for exact endpoints)

---

## Tasks

### 1. RajaOngkir HTTP Client
- [x] Create `internal/client/rajaongkir.go`
- [x] Implement: `GetProvinces()`, `GetCities(provinceId)`, `GetAllCities()`, `GetCost(origin, destination, weight, courier)`
- [x] Config: `RAJAONGKIR_API_KEY`, `RAJAONGKIR_BASE_URL`
- [ ] Rate limiting / retry logic (deferred — cache mitigates for now)
- [x] Response mapping to internal domain structs

### 2. Refactor CalculateShipping
- [x] Replace mock calculation in `internal/service/shipping_service.go`
- [x] Call RajaOngkir `/cost` endpoint with origin city, destination city, weight, courier
- [x] Support multiple couriers: jne, pos, tiki (starter tier — sicepat/jnt require pro tier)
- [x] Map RajaOngkir response → `dto.CalculateShippingResponse` (both flat + nested format)
- [x] Cache results in Redis (same origin+dest+weight = same result for 1h)
- [x] Graceful fallback to mock data when RajaOngkir is down

### 3. Seed Province/City Data
- [x] Migration 000004: create `shipping_provinces` and `shipping_cities` tables
- [x] Fetch all provinces + cities from RajaOngkir at startup (`SyncLocations`)
- [x] Skip sync if data already exists (idempotent)

### 4. Refactor ValidateAddress
- [x] Replace echo-back stub with actual city/province lookup from local DB
- [x] Return matched `city_id`, `province_id` for use in cost calculation

### 5. Update ListCouriers
- [x] Keep DB-seeded providers (unchanged — already DB-backed)
- [ ] Enrich with RajaOngkir service availability (deferred — DB methods sufficient)

### 6. Config & Environment
- [x] Add to `config/config.go`: `RajaOngkirConfig { APIKey, BaseURL }` + `RedisConfig`
- [x] Add to `.env` and `.env.example`
- [ ] Add to `docker-compose.yml`: `RAJAONGKIR_API_KEY` env var for shipping-service
- [x] Add `rajaongkir.md` to `.gitignore` ✅ (done previously)

### 7. Update Transaction-Service Client
- [ ] Update `ShippingHTTPClient` request format if calculate endpoint shape changes
- [ ] Pass origin city_id from vendor address, destination from checkout address
- Note: **not needed yet** — shipping-service handles flat format with auto city lookup + fallback to Jakarta origin

---

## RajaOngkir API Reference

### GET /province
Returns list of all provinces.

### GET /city?province={id}
Returns list of cities in a province.

### POST /cost
```json
{
  "origin": "city_id",
  "destination": "city_id", 
  "weight": 1000,
  "courier": "jne"
}
```
Returns available services with costs and ETDs.

---

## Notes
- RajaOngkir free tier: 100 requests/day — consider caching aggressively
- Paid tier: unlimited requests — check plan
- Fallback: if RajaOngkir is down, return cached rates or hardcoded fallback
- Payment API key (`8SgTnvBP...`) is separate — for QRISLY integration (future task)
