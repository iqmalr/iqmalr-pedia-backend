# PRD Milestone M5: Shipping & Promotion

## Document Information

| Attribute | Value |
|-----------|-------|
| Milestone | M5 - Shipping & Promotion |
| Timeline | Week 13-14 (14 days) |
| Dependencies | M4 (Transaction Core) |
| Status | Planning |
| Owner | Product Manager |
| Last Updated | 2024-01-15 |

---

## 1. Executive Summary

Milestone M5 melengkapi fitur transaksi dengan mengintegrasikan Shipping Service secara penuh dengan RajaOngkir untuk kalkulasi ongkir real-time, serta membangun Promotion Service yang komprehensif untuk mendukung berbagai strategi marketing. Kombinasi kalkulasi shipping yang akurat dan sistem promosi yang fleksibel akan meningkatkan conversion rate dan customer satisfaction.

Shipping Service akan diintegrasikan dengan RajaOngkir API untuk mendapatkan ongkos kirim dari berbagai kurir secara real-time. Promotion Service akan mendukung berbagai jenis promosi termasuk flash sale, voucher, dan loyalty points yang terintegrasi dengan sistem transaksi yang sudah dibangun di M4.

---

## 2. Goals & Objectives

### 2.1 Primary Goals

| Goal | Description | Success Criteria |
|------|-------------|------------------|
| G1 | Full RajaOngkir integration | All couriers available, real-time rates |
| G2 | Shipment tracking system | End-to-end tracking working |
| G3 | Promotion system | Multiple promo types functional |
| G4 | Flash sale capability | High-traffic flash sales working |

### 2.2 Technical Objectives

| Objective | Target |
|-----------|--------|
| Shipping calculation latency | < 1 second |
| Promo validation latency | < 200ms |
| Flash sale concurrent users | 10,000+ |
| Shipment tracking accuracy | 99% |
| Promotion redemption success | > 99% |

---

## 3. Scope

### 3.1 In Scope

#### Shipping Service (Full Implementation)
- RajaOngkir API integration
- Multi-courier support (JNE, J&T, SiCepat, POS, AnterAja, etc.)
- Real-time shipping cost calculation
- Package dimension-based pricing
- Insurance calculation
- COD support
- Shipment creation & label generation
- Pickup scheduling
- Real-time tracking updates
- Webhook handling from couriers
- Shipping zone management
- Vendor shipping settings

#### Promotion Service (Full Implementation)
- Percentage discount promotions
- Fixed amount discounts
- Free shipping promotions
- Buy X Get Y promotions
- Promo codes & vouchers
- Flash sales with stock reservation
- Loyalty points system
- Customer segments targeting
- Usage limits & restrictions
- Promotion stacking rules
- Promotion analytics

#### Customer-Facing Features
- Shipping cost calculator on product page
- Multiple shipping options at checkout
- Real-time shipment tracking
- Promo code application
- Flash sale countdown & stock display
- Loyalty points balance & redemption

#### Vendor-Facing Features
- Shipping settings configuration
- Free shipping thresholds
- Courier preferences
- Flash sale creation
- Promotion management

### 3.2 Out of Scope (Deferred)

- International shipping (M7)
- Same-day delivery partnerships (M7)
- Advanced fraud detection for promotions (M7)
- AI-powered promotion recommendations (M8)
- Multi-warehouse shipping (future)

---

## 4. User Stories

### 4.1 Shipping - Customer

**US-001: Shipping Cost Calculator**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See shipping costs before checkout |
| So that | I can estimate total cost upfront |

**Acceptance Criteria:**
```
GIVEN I am on product detail page
WHEN I enter my location (city/district)
THEN I see shipping options with:
  - Courier name and service type
  - Shipping cost
  - Estimated delivery time
  - Insurance option

GIVEN I change my location
WHEN I select different city
THEN shipping options recalculate
AND I see updated costs and ETAs
```

**US-002: Choose Shipping Method**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Select my preferred shipping method |
| So that | I can balance speed and cost |

**Acceptance Criteria:**
```
GIVEN I am at checkout shipping step
WHEN I view shipping options
THEN I see all available couriers:
  - JNE (REG, YES, OKE)
  - J&T (EZ)
  - SiCepat (REG, BEST)
  - POS Indonesia
  - AnterAja
  - Others as configured

GIVEN I select a shipping method
WHEN I make my choice
THEN shipping cost is added to total
AND I can proceed to payment
```

**US-003: Track Shipment**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Track my shipment in real-time |
| So that | I know when to expect delivery |

**Acceptance Criteria:**
```
GIVEN my order is shipped
WHEN I access tracking page
THEN I see:
  - Current status
  - Tracking timeline with timestamps
  - Current location
  - Estimated delivery date
  - Courier contact info

GIVEN I want detailed tracking
WHEN I click "View Details"
THEN I see full tracking history
AND each checkpoint with description
```

### 4.2 Shipping - Vendor

**US-004: Configure Shipping Settings**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Configure my shipping options |
| So that | I can offer shipping that suits my business |

**Acceptance Criteria:**
```
GIVEN I am in vendor shipping settings
WHEN I configure shipping
THEN I can:
  - Enable/disable couriers
  - Set origin address
  - Configure free shipping threshold
  - Set handling time
  - Add shipping notes

GIVEN I set free shipping threshold
WHEN customer order exceeds threshold
THEN shipping shows as free
AND I absorb the shipping cost
```

**US-005: Schedule Pickup**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Schedule courier pickup |
| So that | I don't have to go to drop point |

**Acceptance Criteria:**
```
GIVEN I have orders ready to ship
WHEN I request pickup
THEN I can:
  - Select pickup date and time
  - Specify number of packages
  - Add pickup notes
  - See confirmation

GIVEN pickup is scheduled
WHEN courier arrives
THEN I hand over packages
AND I get pickup receipt
```

**US-006: Print Shipping Labels**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Print shipping labels |
| So that | Packages are properly labeled |

**Acceptance Criteria:**
```
GIVEN I have processed order
WHEN I click "Print Label"
THEN shipping label is generated with:
  - Recipient address
  - Tracking number (barcode)
  - Courier info
  - Order number
  - Package weight

GIVEN I have multiple orders
WHEN I select bulk print
THEN all labels print in order
AND I can choose label size (A6, thermal)
```

### 4.3 Promotions - Customer

**US-007: Apply Promo Code**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Apply discount code at checkout |
| So that | I can save money on my purchase |

**Acceptance Criteria:**
```
GIVEN I have items in cart
WHEN I enter promo code "HEMAT20"
THEN code is validated
AND if valid, discount is calculated
AND I see discount amount in order summary
AND new total is displayed

GIVEN promo code has restrictions
WHEN I apply it
THEN I see which items it applies to
AND I see minimum purchase requirement
AND I see expiration reminder
```

**US-008: View Available Promotions**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See available promotions |
| So that | I can take advantage of discounts |

**Acceptance Criteria:**
```
GIVEN I am on homepage or promotions page
WHEN I view promotions section
THEN I see:
  - Active promotions
  - Flash sales
  - My vouchers
  - Minimum purchase info
  - Expiration dates

GIVEN I click on a promotion
WHEN promotion detail opens
THEN I see full terms and conditions
AND applicable products
AND I can add products to cart
```

### 4.4 Flash Sales

**US-009: Browse Flash Sales**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See current flash sales |
| So that | I can get special deals |

**Acceptance Criteria:**
```
GIVEN there are active flash sales
WHEN I navigate to flash sale page
THEN I see:
  - Flash sale banner
  - Countdown timer
  - Products with:
    - Original price (crossed out)
    - Flash sale price
    - Discount percentage
    - Stock remaining (progress bar)
    - Add to cart button

GIVEN flash sale hasn't started
WHEN I view upcoming flash sale
THEN I see "Coming Soon"
AND I can set reminder
AND I see when it starts
```

**US-010: Purchase Flash Sale Item**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Buy flash sale items quickly |
| So that | I don't miss the deal |

**Acceptance Criteria:**
```
GIVEN flash sale is active
WHEN I add item to cart
THEN stock is reserved for me (10 minutes)
AND I see countdown to complete checkout

GIVEN I complete checkout in time
WHEN payment is successful
THEN flash sale price is confirmed
AND I get the item

GIVEN I don't complete in time
WHEN reservation expires
THEN item returns to stock
AND I lose the reservation
```

### 4.5 Loyalty Points

**US-011: Earn Loyalty Points**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Earn points from purchases |
| So that | I can get rewards |

**Acceptance Criteria:**
```
GIVEN I complete a purchase
WHEN order is delivered
THEN I earn points based on:
  - Purchase amount
  - My tier level multiplier
  - Any bonus promotions

GIVEN I earn points
WHEN I check my balance
THEN I see:
  - Total points
  - Points from last order
  - Tier status
  - Progress to next tier
```

**US-012: Redeem Loyalty Points**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Use points for discount |
| So that | I can reduce my purchase cost |

**Acceptance Criteria:**
```
GIVEN I have sufficient points (minimum 100)
WHEN I am at checkout
THEN I can choose to redeem points
AND I see conversion rate (100 points = Rp 1,000)
AND I select amount to redeem

GIVEN I redeem points
WHEN I confirm redemption
THEN points are deducted
AND discount applied to total
AND I see updated total
```

### 4.6 Promotions - Vendor/Admin

**US-013: Create Promotion (Admin)**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Create platform-wide promotions |
| So that | I can run marketing campaigns |

**Acceptance Criteria:**
```
GIVEN I am in admin promotion panel
WHEN I create promotion
THEN I can set:
  - Promotion type (percentage, fixed, free shipping)
  - Discount value
  - Promo code
  - Validity period
  - Usage limits
  - Minimum purchase
  - Applicable products/categories
  - Customer segments

GIVEN promotion is created
WHEN it becomes active
THEN customers can use the promo code
AND usage is tracked
```

**US-014: Create Flash Sale (Admin)**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Create flash sale events |
| So that | I can drive traffic and sales |

**Acceptance Criteria:**
```
GIVEN I am creating flash sale
WHEN I set up the event
THEN I can:
  - Set date/time range
  - Add products with special prices
  - Set stock limits
  - Set max per user
  - Upload banner image
  - Configure countdown display

GIVEN flash sale is configured
WHEN start time arrives
THEN products show flash sale price
AND countdown begins
AND stock is tracked
```

**US-015: View Promotion Analytics**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | See promotion performance |
| So that | I can optimize future campaigns |

**Acceptance Criteria:**
```
GIVEN I am viewing promotion analytics
WHEN I select a promotion
THEN I see:
  - Total redemptions
  - Total discount given
  - Revenue generated
  - New vs existing customers
  - Top products
  - Conversion rate
```

---

## 5. Technical Specifications

### 5.1 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        API GATEWAY                               │
└─────────────────────────────┬───────────────────────────────────┘
                              │
    ┌─────────┬───────────────┼───────────────┬─────────┐
    ▼         ▼               ▼               ▼         ▼
┌───────┐ ┌───────┐    ┌──────────┐    ┌──────────┐ ┌───────┐
│Shipping│ │Promo  │    │Transaction│   │ Product  │ │ User  │
│Service │ │Service│    │ Service  │    │ Service  │ │Service│
└───┬───┘ └───┬───┘    └────┬─────┘    └────┬─────┘ └───┬───┘
    │         │             │               │           │
    │         │             │               │           │
    ▼         ▼             ▼               ▼           ▼
┌──────────┐          ┌──────────┐  ┌──────────┐
│RajaOngkir│          │PostgreSQL│  │  Redis   │
│   API    │          │          │  │ (Cache)  │
└──────────┘          └──────────┘  └──────────┘
```

### 5.2 RajaOngkir Integration

```javascript
// Shipping cost calculation flow
const calculateShipping = async (origin, destination, weight) => {
  // Check cache first
  const cacheKey = `shipping:${origin}:${destination}:${weight}`;
  const cached = await redis.get(cacheKey);
  if (cached) return JSON.parse(cached);
  
  // Call RajaOngkir API
  const response = await rajaOngkirClient.post('/cost', {
    origin,
    destination,
    weight,
    courier: 'all' // jne, pos, tiki, jnt, sicepat, anteraja
  });
  
  // Cache for 1 hour
  await redis.setex(cacheKey, 3600, JSON.stringify(response.data));
  
  return response.data;
};
```

### 5.3 Promotion Engine

```javascript
// Promotion validation & calculation
const validateAndApplyPromo = async (code, cart, user) => {
  const promotion = await getPromotionByCode(code);
  
  // Validation checks
  if (!promotion) throw new Error('Invalid promo code');
  if (promotion.endDate < new Date()) throw new Error('Promo expired');
  if (promotion.usageLimit <= promotion.usedCount) throw new Error('Usage limit reached');
  if (promotion.minPurchase > cart.subtotal) throw new Error('Minimum purchase not met');
  
  // Customer segment check
  if (promotion.customerSegment === 'NEW_CUSTOMER' && !user.isNewCustomer) {
    throw new Error('Only for new customers');
  }
  
  // Calculate discount
  let discount = 0;
  if (promotion.type === 'PERCENTAGE') {
    discount = Math.min(
      cart.subtotal * (promotion.value / 100),
      promotion.maxDiscount || Infinity
    );
  } else if (promotion.type === 'FIXED_AMOUNT') {
    discount = promotion.value;
  }
  
  return { valid: true, discount, promotion };
};
```

### 5.4 API Endpoints

#### Shipping Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/shipping/calculate | Calculate shipping cost |
| POST | /api/v1/shipments | Create shipment |
| GET | /api/v1/shipments/{id} | Get shipment details |
| GET | /api/v1/shipments/track/{trackingNumber} | Track shipment |
| PUT | /api/v1/shipments/{id}/status | Update shipment status |
| POST | /api/v1/shipments/{id}/pickup | Schedule pickup |
| POST | /api/v1/shipping/webhook | Courier webhook |

#### Promotion Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/promotions | Create promotion |
| GET | /api/v1/promotions | List promotions |
| GET | /api/v1/promotions/{id} | Get promotion details |
| PUT | /api/v1/promotions/{id} | Update promotion |
| POST | /api/v1/promotions/validate | Validate promo code |
| POST | /api/v1/promotions/apply | Apply to order |
| POST | /api/v1/vouchers/batch | Generate voucher batch |
| GET | /api/v1/vouchers/my | Get user vouchers |

#### Flash Sale Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/flash-sales | Create flash sale |
| GET | /api/v1/flash-sales/active | Get active flash sales |
| POST | /api/v1/flash-sales/{id}/reserve | Reserve flash sale item |

#### Loyalty Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/loyalty/balance | Get points balance |
| POST | /api/v1/loyalty/redeem | Redeem points |
| GET | /api/v1/loyalty/history | Get points history |

---

## 6. Dependencies

### 6.1 Technical Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| RajaOngkir API | Starter/Basic/Pro | Shipping rates |
| Gin | v1.9+ | Backend framework |
| PostgreSQL | 15.x | Primary database |
| Redis | 7.x | Caching, rate limiting |
| amqp091-go | v1.9 | Background jobs (message queue) |

### 6.2 Service Dependencies

| Service | Dependency | Reason |
|---------|------------|--------|
| Shipping Service | Transaction Service | Order info |
| Shipping Service | Product Service | Weight/dimensions |
| Promotion Service | Transaction Service | Apply to orders |
| Promotion Service | User Service | Customer segments |

### 6.3 Team Dependencies

| Role | Responsibility | Availability |
|------|----------------|--------------|
| Backend Engineer (2) | Shipping & Promo Services | Full |
| Frontend Engineer (2) | UI components | Full |
| QA Engineer | Testing | Week 14 |

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| RajaOngkir API downtime | Low | High | Cache results, fallback rates |
| Flash sale traffic spike | High | High | Rate limiting, queue system |
| Promotion abuse | Medium | Medium | Usage limits, fraud detection |
| Shipping cost miscalculation | Medium | High | Validation, dimension checks |

---

## 8. Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Shipping calculation accuracy | > 99% | Error reports |
| Promotion redemption rate | > 20% | Analytics |
| Flash sale conversion rate | > 30% | Analytics |
| Loyalty program adoption | > 40% | User stats |
| Customer satisfaction (shipping) | > 4.0/5 | Reviews |

---

## 9. Timeline

### Week 13: Shipping Service
- Day 1-2: RajaOngkir integration
- Day 3: Shipment creation & tracking
- Day 4: Vendor shipping settings
- Day 5: Testing & bug fixes

### Week 14: Promotion Service
- Day 1-2: Promotion engine & validation
- Day 3: Flash sale system
- Day 4: Loyalty points
- Day 5: Integration testing

---

## 10. Acceptance Criteria

### Must Have (P0)
- [ ] RajaOngkir integration working
- [ ] Shipping cost calculation
- [ ] Shipment tracking
- [ ] Vendor shipping settings
- [ ] Promo code validation
- [ ] Flash sale creation & purchase

### Should Have (P1)
- [ ] Pickup scheduling
- [ ] Shipping labels
- [ ] Loyalty points
- [ ] Promotion analytics

### Nice to Have (P2)
- [ ] Multi-courier comparison
- [ ] Advanced targeting
- [ ] Gamification elements

---

## 11. Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Manager | | | |
| Tech Lead | | | |
| QA Lead | | | |
