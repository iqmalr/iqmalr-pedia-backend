# PRD Milestone M4: Transaction Core

## Document Information

| Attribute | Value |
|-----------|-------|
| Milestone | M4 - Transaction Core |
| Timeline | Week 9-12 (28 days) |
| Dependencies | M1, M2, M3 |
| Status | Planning |
| Owner | Product Manager |
| Last Updated | 2024-01-15 |

---

## 1. Executive Summary

Milestone M4 adalah fase kritis yang mencakup seluruh inti transaksi e-commerce: shopping cart, checkout, pembayaran, dan manajemen pesanan. Ini adalah milestone terpanjang (4 minggu) karena kompleksitas dan kekritisan fitur yang dikembangkan. Kesalahan dalam sistem transaksi dapat berdampak langsung pada pendapatan dan kepercayaan user.

Milestone ini mengintegrasikan Transaction Service dengan Payment Gateway (Midtrans), Shipping Service untuk kalkulasi ongkos kirim, dan Promotion Service untuk diskon. Arsitektur event-driven memastikan konsistensi data antar service dan memungkinkan flow yang reliable meskipun ada kegagalan partial.

---

## 2. Goals & Objectives

### 2.1 Primary Goals

| Goal | Description | Success Criteria |
|------|-------------|------------------|
| G1 | Shopping cart system | Persistent cart with stock reservation |
| G2 | Checkout flow | Multi-step checkout with validation |
| G3 | Payment integration | Midtrans integration (all payment methods) |
| G4 | Order management | Complete order lifecycle management |

### 2.2 Technical Objectives

| Objective | Target |
|-----------|--------|
| Checkout completion rate | > 60% |
| Payment success rate | > 95% |
| Order creation latency | < 500ms |
| Cart persistence | 7 days for guest, unlimited for user |
| Payment callback latency | < 3 seconds |

---

## 3. Scope

### 3.1 In Scope

#### Shopping Cart
- Add/remove/update items
- Cart persistence (guest & logged-in)
- Cart validation (stock, price changes)
- Cart abandonment recovery
- Guest cart → user cart merge on login

#### Checkout
- Multi-step checkout flow
- Shipping address selection
- Shipping method selection & cost calculation
- Payment method selection
- Order summary review
- Promo code application
- Stock reservation during checkout

#### Payment (Midtrans Integration)
- Bank transfer (VA)
- Credit/debit card
- E-wallet (GoPay, OVO, Dana, ShopeePay)
- QRIS
- Installment (Kredivo, Akulaku)
- Payment status handling
- Payment retry

#### Order Management
- Order creation & confirmation
- Order status tracking
- Order history
- Order details
- Order cancellation
- Invoice generation
- Email notifications

#### Vendor Order Management
- New order notification
- Order acceptance/processing
- Shipping label generation
- Order fulfillment

### 3.2 Out of Scope (Deferred)

- Refund processing (M5)
- Dispute management (M5)
- Multi-vendor split payment (M7)
- Subscription/recurring payment (M7)
- Advanced fraud detection (M7)

---

## 4. User Stories

### 4.1 Shopping Cart

**US-001: Add to Cart**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Add products to my cart |
| So that | I can collect items to purchase together |

**Acceptance Criteria:**
```
GIVEN I am on product detail page
WHEN I select product variant (if applicable)
AND I click "Add to Cart"
THEN the item is added to my cart
AND I see confirmation toast
AND cart icon shows updated item count
AND if guest, cart is stored in session/localStorage

GIVEN I try to add out-of-stock item
WHEN I click "Add to Cart"
THEN I see "Item out of stock" message
AND "Notify when available" option is offered

GIVEN I add item already in cart
WHEN I add it again
THEN quantity is incremented (up to max allowed)
AND I see updated quantity
```

**US-002: View & Manage Cart**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | View and modify my cart |
| So that | I can adjust quantities before checkout |

**Acceptance Criteria:**
```
GIVEN I have items in cart
WHEN I navigate to cart page
THEN I see:
  - List of items with images, names, variants
  - Price per item
  - Quantity controls (+/-)
  - Remove button
  - Item subtotal
  - Cart subtotal
  - "Continue Shopping" button
  - "Checkout" button

GIVEN I change item quantity
WHEN I update quantity
THEN cart recalculates totals
AND if quantity exceeds stock, I see warning
AND if quantity becomes 0, item is removed

GIVEN I remove item from cart
WHEN I click remove
THEN item is removed
AND I see confirmation with undo option (5 seconds)

GIVEN some items in cart have price changes
WHEN I view cart
THEN I see price change notification
AND new price is highlighted
```

**US-003: Cart Persistence**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Have my cart saved across sessions |
| So that | I don't lose items I've added |

**Acceptance Criteria:**
```
GIVEN I am a guest with items in cart
WHEN I close browser and return later
THEN my cart is still there (7-day cookie)
AND items are validated for availability

GIVEN I am logged in with items in cart
WHEN I log in on another device
THEN my cart syncs across devices
AND items from both sessions are merged

GIVEN I am a guest with cart items
WHEN I log in or register
THEN my guest cart merges with user cart
AND duplicate items have quantities combined
```

### 4.2 Checkout Flow

**US-004: Initiate Checkout**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Start the checkout process |
| So that | I can complete my purchase |

**Acceptance Criteria:**
```
GIVEN I have items in cart
WHEN I click "Checkout"
THEN if not logged in, I see login/register prompt
AND if logged in, I proceed to checkout step 1

GIVEN I start checkout
WHEN checkout session is created
THEN stock is reserved for 15 minutes
AND I see countdown timer
AND I see order summary

GIVEN checkout session expires
WHEN timer reaches 0
THEN stock reservation is released
AND I see message "Session expired, please try again"
AND I am returned to cart
```

**US-005: Shipping Address**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Select or enter shipping address |
| So that | My order is delivered to correct location |

**Acceptance Criteria:**
```
GIVEN I am at shipping address step
WHEN the step loads
THEN I see my saved addresses (if any)
AND I see "Add New Address" option
AND I can select default address

GIVEN I add new address
WHEN I fill address form:
  - Recipient name
  - Phone number
  - Full address
  - Province/City/District (with autocomplete)
  - Postal code
  - Address label (Home/Office/Other)
THEN address is validated
AND I can save it for future use
AND I can set it as default

GIVEN I have multiple addresses
WHEN I select one
THEN it becomes the shipping address for this order
```

**US-006: Shipping Method**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Choose shipping method |
| So that | I can balance speed and cost |

**Acceptance Criteria:**
```
GIVEN shipping address is selected
WHEN I proceed to shipping method step
THEN available shipping options are calculated:
  - Each courier's services (Regular, Express, Same Day)
  - Cost per option
  - Estimated delivery time
  - Insurance options

GIVEN I select shipping method
WHEN I make selection
THEN shipping cost is added to order total
AND order summary updates

GIVEN shipping is not available for my address
WHEN I see shipping options
THEN I see message "Shipping not available"
AND I can contact support or change address
```

**US-007: Apply Promo Code**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Apply a discount code |
| So that | I can save money on my order |

**Acceptance Criteria:**
```
GIVEN I am at order summary
WHEN I enter promo code and click "Apply"
THEN code is validated:
  - Not expired
  - Minimum purchase met
  - Applicable to items in cart
  - Not already used (for single-use codes)

GIVEN promo code is valid
WHEN it's applied
THEN discount is calculated
AND discount amount shown in summary
AND new total displayed
AND I see success message

GIVEN promo code is invalid
WHEN I try to apply
THEN I see error message explaining why
```

**US-008: Payment Method Selection**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Choose my payment method |
| So that | I can pay in my preferred way |

**Acceptance Criteria:**
```
GIVEN I am at payment step
WHEN the step loads
THEN I see available payment methods:
  - Bank Transfer (BCA, Mandiri, BNI, BRI, etc.)
  - Credit/Debit Card
  - E-wallet (GoPay, OVO, Dana, ShopeePay)
  - QRIS
  - Installment (Kredivo, Akulaku)

GIVEN I select Bank Transfer
WHEN I select specific bank
THEN I see virtual account number (after payment creation)
AND I see payment instructions

GIVEN I select E-wallet
WHEN I select provider
THEN I see QR code or deep link to payment app

GIVEN I select Credit Card
WHEN I enter card details
THEN card is validated (LUHN, expiry)
AND 3DS authentication is triggered
```

**US-009: Complete Checkout**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Finalize my order |
| So that | My purchase is processed |

**Acceptance Criteria:**
```
GIVEN I have completed all checkout steps
WHEN I click "Place Order"
THEN order is created:
  - Order number generated
  - Stock confirmed and deducted
  - Payment transaction initiated
  - Confirmation email sent

GIVEN payment is via Bank Transfer
WHEN order is created
THEN I see VA number and payment instructions
AND I have payment deadline (typically 24 hours)

GIVEN payment is instant (card, e-wallet)
WHEN payment completes
THEN I see success page
AND I can view order details
```

### 4.3 Payment Handling

**US-010: Payment via Bank Transfer**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Pay via bank transfer |
| So that | I can use my bank account |

**Acceptance Criteria:**
```
GIVEN I choose bank transfer payment
WHEN I select my bank
THEN unique VA number is generated
AND I see payment instructions:
  - VA number (copy button)
  - Amount to pay
  - Payment deadline
  - How to pay via ATM/Mobile Banking

GIVEN I complete bank transfer
WHEN payment is received
THEN order status updates to "Paid"
AND I receive confirmation notification
AND vendor is notified to process order
```

**US-011: Payment via E-wallet**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Pay via e-wallet |
| So that | I can pay quickly from my phone |

**Acceptance Criteria:**
```
GIVEN I choose GoPay payment
WHEN I click "Pay with GoPay"
THEN QR code is displayed
AND deep link to GoPay app is shown
AND I have 15 minutes to complete payment

GIVEN I scan QR code or open deep link
WHEN I authorize payment in GoPay app
THEN payment is processed
AND I'm redirected back to success page
```

**US-012: Payment Failure Handling**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Retry if payment fails |
| So that | I can complete my purchase |

**Acceptance Criteria:**
```
GIVEN my payment fails
WHEN failure occurs
THEN I see error message with reason
AND I can retry with same method
AND I can choose different payment method
AND order remains in "Pending Payment" status

GIVEN payment deadline passes
WHEN time expires
THEN order is cancelled
AND stock is released
AND I receive cancellation notification
```

### 4.4 Order Management (Customer)

**US-013: View Order History**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See my past orders |
| So that | I can track purchases |

**Acceptance Criteria:**
```
GIVEN I am logged in
WHEN I navigate to "My Orders"
THEN I see list of orders:
  - Order number
  - Date
  - Total
  - Status
  - Number of items
  - Actions (View Details, Track, Reorder)

GIVEN I filter orders
WHEN I apply filter by status
THEN list shows only matching orders

GIVEN I search orders
WHEN I enter order number or product name
THEN matching orders are shown
```

**US-014: View Order Details**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See details of specific order |
| So that | I can review my purchase |

**Acceptance Criteria:**
```
GIVEN I click on an order
WHEN order detail page loads
THEN I see:
  - Order number and date
  - Order status with timeline
  - Items ordered (images, names, quantities, prices)
  - Shipping address
  - Shipping method and tracking number
  - Payment method
  - Price breakdown
  - Actions (Track Shipment, Cancel, Request Refund)
```

**US-015: Track Shipment**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Track my shipment status |
| So that | I know when to expect delivery |

**Acceptance Criteria:**
```
GIVEN my order is shipped
WHEN I click "Track Shipment"
THEN I see tracking timeline:
  - Order confirmed
  - Order processed
  - Order shipped
  - In transit
  - Out for delivery
  - Delivered

GIVEN tracking data is available
WHEN I view tracking
THEN I see current location
AND estimated delivery date
AND courier contact
```

**US-016: Cancel Order**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Cancel my order |
| So that | I can change my mind before it's too late |

**Acceptance Criteria:**
```
GIVEN my order is not yet shipped
WHEN I click "Cancel Order"
THEN I see cancellation confirmation
AND I select cancellation reason
AND if paid, refund is initiated
AND order status changes to "Cancelled"

GIVEN my order is already shipped
WHEN I try to cancel
THEN I see message "Order cannot be cancelled"
AND I see option to return after delivery
```

### 4.5 Order Management (Vendor)

**US-017: Receive New Order**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Be notified of new orders |
| So that | I can process them promptly |

**Acceptance Criteria:**
```
GIVEN I am a vendor
WHEN customer places order with my products
THEN I receive notification (email + dashboard)
AND I see order in "New Orders" queue
AND order details are available
```

**US-018: Process Order**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | Process customer orders |
| So that | Orders are fulfilled |

**Acceptance Criteria:**
```
GIVEN I have new order
WHEN I accept the order
THEN status changes to "Processing"
AND I prepare items for shipment
AND I print shipping label

GIVEN I have processed order
WHEN I mark as shipped
THEN I enter tracking number
AND customer receives shipping notification
AND order status changes to "Shipped"
```

**US-019: Vendor Order Dashboard**

| Attribute | Value |
|-----------|-------|
| As a | Vendor |
| I want to | See all my orders |
| So that | I can manage fulfillment |

**Acceptance Criteria:**
```
GIVEN I am on vendor dashboard
WHEN I view orders
THEN I see order summary:
  - New orders (pending processing)
  - Processing orders
  - Shipped orders
  - Completed orders
  - Cancelled orders

GIVEN I filter orders
WHEN I apply filters (date, status, search)
THEN filtered list is shown
AND I can export to CSV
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
│ Cart/ │ │Shipping│    │Transaction│   │ Promotion│ │Payment│
│Order  │ │Service │    │ Service  │    │ Service  │ │Gateway│
└───┬───┘ └───┬───┘    └────┬─────┘    └────┬─────┘ │(Midtrans)
    │         │             │               │       └───┬───┘
    └─────────┼─────────────┼───────────────┼───────────┘
              │             │               │
              ▼             ▼               ▼
        ┌──────────┐  ┌──────────┐  ┌──────────┐
        │PostgreSQL│  │  Redis   │  │ RabbitMQ │
        │          │  │ (Cache)  │  │ (Events) │
        └──────────┘  └──────────┘  └──────────┘
```

### 5.2 Database Schema

```sql
-- Cart table
CREATE TABLE carts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    session_id VARCHAR(255),
    items JSONB NOT NULL DEFAULT '[]',
    subtotal DECIMAL(15,2) DEFAULT 0,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Orders table
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number VARCHAR(50) UNIQUE NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    
    -- Items snapshot
    items JSONB NOT NULL,
    
    -- Pricing
    subtotal DECIMAL(15,2) NOT NULL,
    shipping_cost DECIMAL(15,2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(15,2) DEFAULT 0,
    tax_amount DECIMAL(15,2) DEFAULT 0,
    total DECIMAL(15,2) NOT NULL,
    
    -- Addresses
    shipping_address JSONB NOT NULL,
    billing_address JSONB,
    
    -- Shipping
    shipping_method VARCHAR(100),
    tracking_number VARCHAR(100),
    
    -- Promo
    promo_code VARCHAR(50),
    promotion_id UUID,
    
    -- Timestamps
    paid_at TIMESTAMP,
    processed_at TIMESTAMP,
    shipped_at TIMESTAMP,
    delivered_at TIMESTAMP,
    cancelled_at TIMESTAMP,
    cancellation_reason TEXT,
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Order items table
CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    variant_id UUID,
    product_name VARCHAR(255) NOT NULL,
    variant_name VARCHAR(255),
    sku VARCHAR(100),
    quantity INTEGER NOT NULL,
    price DECIMAL(15,2) NOT NULL,
    total DECIMAL(15,2) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Payments table
CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id),
    payment_number VARCHAR(50) UNIQUE,
    amount DECIMAL(15,2) NOT NULL,
    method VARCHAR(50) NOT NULL,
    provider VARCHAR(50) NOT NULL,
    
    -- Provider details
    gateway_transaction_id VARCHAR(255),
    gateway_token VARCHAR(255),
    va_number VARCHAR(50),
    
    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    paid_at TIMESTAMP,
    expired_at TIMESTAMP,
    
    -- Response
    gateway_response JSONB,
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Checkout sessions table
CREATE TABLE checkout_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    session_id VARCHAR(255),
    cart_id UUID NOT NULL,
    cart_snapshot JSONB NOT NULL,
    shipping_address JSONB,
    shipping_method VARCHAR(100),
    shipping_cost DECIMAL(15,2),
    promo_code VARCHAR(50),
    discount_amount DECIMAL(15,2),
    status VARCHAR(50) DEFAULT 'active',
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Stock reservations table
CREATE TABLE stock_reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    checkout_session_id UUID NOT NULL REFERENCES checkout_sessions(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    variant_id UUID,
    quantity INTEGER NOT NULL,
    released BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL
);
```

### 5.3 Order Status Flow

```
┌─────────────────┐
│ PENDING_PAYMENT │ ────(timeout)────► CANCELLED
└────────┬────────┘
         │ (payment received)
         ▼
┌─────────────────┐
│      PAID       │ ────(cancel+refund)────► CANCELLED
└────────┬────────┘
         │ (vendor confirms)
         ▼
┌─────────────────┐
│   PROCESSING    │ ────(cancel+refund)────► CANCELLED
└────────┬────────┘
         │ (shipped)
         ▼
┌─────────────────┐
│     SHIPPED     │
└────────┬────────┘
         │ (delivered)
         ▼
┌─────────────────┐
│    DELIVERED    │ ────(dispute)────► DISPUTED
└────────┬────────┘
         │ (7 days or customer confirm)
         ▼
┌─────────────────┐
│    COMPLETED    │
└─────────────────┘
```

### 5.4 API Endpoints

#### Cart Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/cart | Get current cart |
| POST | /api/v1/cart/items | Add item to cart |
| PUT | /api/v1/cart/items/{id} | Update item quantity |
| DELETE | /api/v1/cart/items/{id} | Remove item |
| DELETE | /api/v1/cart | Clear cart |

#### Checkout Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/checkout | Create checkout session |
| GET | /api/v1/checkout/{id} | Get checkout session |
| PUT | /api/v1/checkout/{id}/address | Set shipping address |
| GET | /api/v1/checkout/{id}/shipping-methods | Get available shipping |
| PUT | /api/v1/checkout/{id}/shipping | Set shipping method |
| POST | /api/v1/checkout/{id}/apply-promo | Apply promo code |
| DELETE | /api/v1/checkout/{id}/promo | Remove promo |
| POST | /api/v1/checkout/{id}/pay | Process payment |

#### Order Endpoints (Customer)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/orders | List orders |
| GET | /api/v1/orders/{id} | Get order detail |
| POST | /api/v1/orders/{id}/cancel | Cancel order |
| GET | /api/v1/orders/{id}/track | Track shipment |
| GET | /api/v1/orders/{id}/invoice | Download invoice |

#### Order Endpoints (Vendor)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/vendor/orders | List vendor orders |
| GET | /api/v1/vendor/orders/{id} | Get order detail |
| PUT | /api/v1/vendor/orders/{id}/process | Mark as processing |
| PUT | /api/v1/vendor/orders/{id}/ship | Mark as shipped |
| PUT | /api/v1/vendor/orders/{id}/deliver | Mark as delivered |

#### Payment Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/payments/webhook/midtrans | Midtrans callback |
| GET | /api/v1/payments/{id} | Get payment detail |
| POST | /api/v1/payments/{id}/retry | Retry payment |

---

## 6. Dependencies

### 6.1 Technical Dependencies

| Dependency | Version | Purpose |
|------------|---------|---------|
| Midtrans API | v2 | Payment gateway |
| Gin | v1.9+ | Backend framework |
| PostgreSQL | 15.x | Primary database |
| Redis | 7.x | Cart cache, sessions |
| RabbitMQ | 3.12 | Event messaging |
| amqp091-go | v1.9 | Background jobs (message queue) |

### 6.2 Service Dependencies

| Service | Dependency | Reason |
|---------|------------|--------|
| Transaction Service | Product Service | Stock management |
| Transaction Service | User Service | Address, profile |
| Transaction Service | Shipping Service | Shipping calculation |
| Transaction Service | Promotion Service | Discount calculation |
| Transaction Service | Notification Service | Order notifications |
| Transaction Service | Vendor Service | Vendor notifications |

### 6.3 Team Dependencies

| Role | Responsibility | Availability |
|------|----------------|--------------|
| Backend Engineer (3) | Transaction, Payment | Full |
| Frontend Engineer (2) | Cart, Checkout UI | Full |
| DevOps Engineer | Midtrans setup | 25% |
| QA Engineer | Testing | Week 11-12 |

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Payment gateway integration issues | Medium | Critical | Sandbox testing, fallback options |
| Stock overselling | Medium | High | Reservation system, database locks |
| Order data inconsistency | Medium | Critical | Event sourcing, idempotency |
| Checkout abandonment | High | High | Recovery emails, save progress |
| Payment callback delays | Medium | Medium | Polling mechanism, manual sync |

---

## 8. Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Checkout completion rate | > 60% | Analytics funnel |
| Payment success rate | > 95% | Payment logs |
| Cart abandonment rate | < 70% | Analytics |
| Order fulfillment time | < 48 hours | Vendor metrics |
| Payment processing time | < 3 seconds | Performance monitoring |

---

## 9. Timeline

### Week 9: Cart & Checkout Foundation
- Day 1-2: Cart service, add/remove/update
- Day 3-4: Checkout session, stock reservation
- Day 5: Address management integration

### Week 10: Payment Integration
- Day 1-2: Midtrans sandbox setup, VA payment
- Day 3: E-wallet integration
- Day 4-5: Payment webhook, status handling

### Week 11: Order Management
- Day 1-2: Order creation, status flow
- Day 3: Order listing, details
- Day 4-5: Vendor order management

### Week 12: Testing & Polish
- Day 1-2: Integration testing
- Day 3: End-to-end testing
- Day 4: Bug fixes, optimization
- Day 5: Deployment prep

---

## 10. Acceptance Criteria

### Must Have (P0)
- [ ] Cart add/remove/update working
- [ ] Cart persistence for guests and users
- [ ] Multi-step checkout flow
- [ ] Shipping address selection
- [ ] Shipping method selection
- [ ] Midtrans Bank Transfer (VA)
- [ ] Midtrans E-wallet (GoPay, OVO)
- [ ] Order creation after payment
- [ ] Order listing and details
- [ ] Vendor order notifications

### Should Have (P1)
- [ ] Promo code application
- [ ] Order cancellation
- [ ] Shipment tracking
- [ ] Invoice generation
- [ ] Cart abandonment emails

### Nice to Have (P2)
- [ ] Credit card payment
- [ ] Installment payment
- [ ] Order reordering
- [ ] Advanced shipping options

---

## 11. Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Manager | | | |
| Tech Lead | | | |
| QA Lead | | | |
| Finance Lead | | | |
