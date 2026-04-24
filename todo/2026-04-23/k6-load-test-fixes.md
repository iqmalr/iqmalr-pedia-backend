# K6 Load Test Fixes & Expansion

**Date:** 2026-04-23
**Priority:** P2 — load tests broken and incomplete
**Scope:** `tests/k6/`

---

## 1. Bugs (must fix)

### 1.1 Wrong test credentials
- All tests hardcode `testuser@example.com` / `Password123!`
- Seed data uses `customer.001@example.com` / `password123`
- Fix: update defaults in all test files + config.js

### 1.2 Auth response parsing
- `auth-login.js` checks `body.data.access_token`
- API returns `body.data.tokens.access_token`
- Same bug in `checkout-flow.js` and `shipping-calculate.js` setup()

### 1.3 Checkout flow missing required fields
- `cart/items` POST missing: `vendor_id`, `price`, `product_name`
- Will fail with 400 on every run

### 1.4 run.sh env vars not forwarded
- `BASE_URL` exported but `TEST_EMAIL`/`TEST_PASSWORD` not passed via `k6 run --env`

---

## 2. Improvements

### 2.1 Test mode selection in run.sh
- 3 modes defined (smoke/load/stress) but no way to select
- Add `MODE` env var or `--mode` flag to run.sh

### 2.2 Checkout flow incomplete
- Stops at "view cart", never calls `/api/v1/checkout`
- Add actual checkout + payment verification steps

---

## 3. Missing test coverage

| Endpoint group | Priority | Notes |
|---|---|---|
| User profile CRUD | P2 | GET/PUT /api/v1/users/me |
| Vendor CRUD | P2 | Create store, update, list products |
| Orders list | P2 | GET /api/v1/orders (auth required) |
| Reviews | P3 | POST review on product |
| Promotions/vouchers | P3 | List promotions, apply voucher |
| Notifications | P3 | GET /api/v1/notifications |
| Admin endpoints | P3 | Dashboard stats, user management |
| Category browse | P3 | GET /api/v1/categories (public) |
| Product detail | P2 | GET /api/v1/products/:id |

---

## 4. Checklist

- [x] Fix test credentials (all files)
- [x] Fix token parsing (auth-login, checkout-flow, shipping-calculate)
- [x] Fix checkout cart payload (add vendor_id, price, product_name)
- [x] Fix run.sh env forwarding
- [x] Add test mode selection to run.sh
- [x] Complete checkout flow (actual checkout + verify)
- [x] Add product-detail test
- [x] Add user-profile test
- [x] Add vendor-crud test
- [x] Add orders-list test
- [x] Add reviews test
- [x] Add promotions test
- [x] Add category-browse test
- [x] Add notifications test
- [x] Add admin test
