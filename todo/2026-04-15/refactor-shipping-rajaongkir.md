# Refactor Shipping-Service → RajaOngkir Integration

**Status:** Planned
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
- [ ] Create `internal/client/rajaongkir_client.go`
- [ ] Implement: `GetProvinces()`, `GetCities(provinceId)`, `GetCost(origin, destination, weight, courier)`
- [ ] Config: `RAJAONGKIR_API_KEY`, `RAJAONGKIR_BASE_URL`
- [ ] Rate limiting / retry logic
- [ ] Response mapping to internal domain structs

### 2. Refactor CalculateShipping
- [ ] Replace mock calculation in `internal/service/shipping_service.go`
- [ ] Call RajaOngkir `/cost` endpoint with origin city, destination city, weight, courier
- [ ] Support multiple couriers: jne, sicepat, jnt, pos, tiki
- [ ] Map RajaOngkir response → `dto.CalculateShippingResponse` (both flat + nested format)
- [ ] Cache results in Redis (same origin+dest+weight+courier = same result for ~1h)

### 3. Seed Province/City Data
- [ ] Migration: create `shipping_provinces` and `shipping_cities` tables
- [ ] Fetch all provinces + cities from RajaOngkir at startup or via admin endpoint
- [ ] Cache locally to avoid hitting API for every address lookup

### 4. Refactor ValidateAddress
- [ ] Replace echo-back stub with actual city/province lookup from local DB
- [ ] Return matched `city_id`, `province_id` for use in cost calculation

### 5. Update ListCouriers
- [ ] Keep DB-seeded providers but enrich with RajaOngkir service availability
- [ ] Add supported service types per courier from RajaOngkir response

### 6. Config & Environment
- [ ] Add to `config/config.go`: `RajaOngkirConfig { APIKey, BaseURL }`
- [ ] Add to `.env`: `RAJAONGKIR_API_KEY=NIFs5jCC9c8dfb6f19460346Nc4wvf35`
- [ ] Add to `docker-compose.yml`: `RAJAONGKIR_API_KEY` env var for shipping-service
- [ ] Add `rajaongkir.md` to `.gitignore` ✅ (done)

### 7. Update Transaction-Service Client
- [ ] Update `ShippingHTTPClient` request format if calculate endpoint shape changes
- [ ] Pass origin city_id from vendor address, destination from checkout address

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
