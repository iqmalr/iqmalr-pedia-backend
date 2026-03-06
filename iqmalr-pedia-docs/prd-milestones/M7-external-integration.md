# PRD Milestone M7: External Integration

## Document Information

| Attribute | Value |
|-----------|-------|
| Milestone | M7 - External Integration |
| Timeline | Week 17-18 (14 days) |
| Dependencies | M1-M6 |
| Status | Planning |
| Owner | Product Manager |
| Last Updated | 2024-01-15 |

---

## 1. Executive Summary

Milestone M7 berfokus pada integrasi dengan layanan eksternal untuk melengkapi fitur platform. Integrasi utama mencakup Midtrans untuk pembayaran (diperdalam dari M4), RajaOngkir untuk shipping (diperdalam dari M5), dan layanan pendukung seperti analytics, error monitoring, dan customer support tools. Milestone ini juga mencakup persiapan untuk integrasi tambahan di masa depan.

Keberhasilan integrasi eksternal sangat penting untuk operasional platform. Pembayaran yang reliable, tracking yang akurat, dan monitoring yang komprehensif akan memastikan platform dapat berjalan dengan lancar dan memberikan pengalaman terbaik bagi pengguna.

---

## 2. Goals & Objectives

### 2.1 Primary Goals

| Goal | Description | Success Criteria |
|------|-------------|------------------|
| G1 | Complete Midtrans integration | All payment methods functional in production |
| G2 | Complete RajaOngkir integration | All couriers working with real API |
| G3 | Analytics & monitoring setup | Full observability |
| G4 | Support tools integration | Customer support workflow ready |

### 2.2 Technical Objectives

| Objective | Target |
|-----------|--------|
| Payment success rate | > 99% |
| API integration uptime | 99.9% |
| Webhook processing time | < 1 second |
| Error detection time | < 1 minute |
| Support ticket response | < 15 minutes |

---

## 3. Scope

### 3.1 In Scope

#### Payment Integration (Midtrans - Production)
- Production environment setup
- All payment methods:
  - Bank Transfer (VA) - BCA, Mandiri, BNI, BRI, Permata
  - Credit/Debit Card (Visa, Mastercard)
  - E-wallet - GoPay, OVO, Dana, ShopeePay, LinkAja
  - QRIS
  - Installment - Kredivo, Akulaku
- Payment notification webhooks
- Refund processing
- Settlement reconciliation
- Fraud detection configuration

#### Shipping Integration (RajaOngkir - Production)
- Production API subscription
- All courier integrations:
  - JNE
  - J&T Express
  - SiCepat
  - POS Indonesia
  - AnterAja
  - Ninja Express
  - ID Express
- Real-time tracking updates
- Shipping label generation
- Pickup scheduling APIs

#### Analytics & Monitoring
- Google Analytics 4 integration
- Google Tag Manager
- Sentry error tracking
- Datadog/New Relic APM
- Log aggregation (ELK/Loki)
- Uptime monitoring
- Alert configuration

#### Customer Support Integration
- Live chat widget (Crisp/Tawk.to/Intercom)
- Help center/knowledge base
- Ticket system integration
- WhatsApp Business API (optional)

#### Email & Communication
- SendGrid production setup
- Email templates
- SMS gateway (Twilio/Vonage)
- Push notification (Firebase)

### 3.2 Out of Scope (Deferred)

- International payment (future)
- International shipping (future)
- AI chatbot (M8)
- Marketing automation tools (future)
- Social media integrations (future)

---

## 4. User Stories

### 4.1 Payment Integration

**US-001: Production Payment Setup**

| Attribute | Value |
|-----------|-------|
| As a | Operations team |
| I want to | Configure production payment gateway |
| So that | Customers can pay with real money |

**Acceptance Criteria:**
```
GIVEN Midtrans production credentials
WHEN I configure payment service
THEN:
  - Production API keys are stored securely
  - All payment methods are enabled
  - Webhook URLs are configured
  - Settlement account is verified
  - SSL certificates are valid
  - Test transactions pass validation
```

**US-002: Bank Transfer Payment**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Pay via bank transfer |
| So that | I can use my bank account |

**Acceptance Criteria:**
```
GIVEN I choose bank transfer at checkout
WHEN I select my bank (BCA/Mandiri/BNI/BRI/Permata)
THEN:
  - Unique VA number is generated
  - VA is valid for 24 hours
  - I receive payment instructions via email/SMS
  - I can copy VA number easily
  - Payment status updates automatically when paid
```

**US-003: E-Wallet Payment**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Pay with my e-wallet |
| So that | I can pay instantly |

**Acceptance Criteria:**
```
GIVEN I choose e-wallet payment
WHEN I select provider (GoPay/OVO/Dana/ShopeePay)
THEN:
  - QR code is displayed for scanning
  - Deep link to app is available
  - Payment timeout is shown (15 min)
  - Success/failure notification received
  - Redirect back to platform with status
```

**US-004: Credit Card Payment**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Pay with credit card |
| So that | I can pay with my card |

**Acceptance Criteria:**
```
GIVEN I choose credit card payment
WHEN I enter card details
THEN:
  - Card number is validated (LUHN)
  - 3DS authentication is triggered
  - OTP is sent to my phone
  - Transaction is processed securely
  - I receive payment confirmation
```

**US-005: Payment Webhook Handling**

| Attribute | Value |
|-----------|-------|
| As a | System |
| I want to | Process payment notifications |
| So that | Order status updates correctly |

**Acceptance Criteria:**
```
GIVEN payment webhook is received from Midtrans
WHEN system processes the notification
THEN:
  - Signature is verified
  - Order is identified correctly
  - Payment status is updated
  - Stock is confirmed (if success)
  - Notifications are sent
  - Response is sent within 5 seconds
```

**US-006: Refund Processing**

| Attribute | Value |
|-----------|-------|
| As a | Admin |
| I want to | Process refunds |
| So that | Customers get their money back |

**Acceptance Criteria:**
```
GIVEN order needs refund
WHEN I process refund
THEN:
  - Refund amount is calculated
  - Refund is sent to Midtrans API
  - Original payment method is used
  - Refund status is tracked
  - Customer is notified
  - Refund appears in settlement report
```

### 4.2 Shipping Integration

**US-007: Production Shipping Setup**

| Attribute | Value |
|-----------|-------|
| As a | Operations team |
| I want to | Configure production shipping API |
| So that | Real shipping rates are calculated |

**Acceptance Criteria:**
```
GIVEN RajaOngkir production subscription
WHEN I configure shipping service
THEN:
  - API key is configured
  - Rate limits are known
  - All couriers are available
  - Caching is configured
  - Fallback rates are defined
```

**US-008: Real-time Shipping Calculation**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | See accurate shipping costs |
| So that | I know exact total to pay |

**Acceptance Criteria:**
```
GIVEN I am at checkout
WHEN I enter shipping address
THEN:
  - Shipping options are fetched from API
  - All available couriers shown
  - Costs are accurate to current rates
  - Estimated delivery is shown
  - Insurance options available
```

**US-009: Shipment Tracking Updates**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Get tracking updates |
| So that | I know my package status |

**Acceptance Criteria:**
```
GIVEN my order is shipped
WHEN tracking status changes
THEN:
  - I receive notification
  - Tracking page updates
  - Status timeline is accurate
  - Delivery estimate updates if needed
```

### 4.3 Analytics & Monitoring

**US-010: Google Analytics Setup**

| Attribute | Value |
|-----------|-------|
| As a | Marketing team |
| I want to | Track user behavior |
| So that | I can optimize conversion |

**Acceptance Criteria:**
```
GIVEN GA4 is configured
WHEN users interact with platform
THEN:
  - Page views are tracked
  - Events are tracked:
    - View product
    - Add to cart
    - Begin checkout
    - Purchase
  - E-commerce data is complete
  - User ID tracking enabled
  - Conversion goals configured
```

**US-011: Error Monitoring Setup**

| Attribute | Value |
|-----------|-------|
| As a | Development team |
| I want to | Track errors in production |
| So that | I can fix issues quickly |

**Acceptance Criteria:**
```
GIVEN Sentry is configured
WHEN error occurs in production
THEN:
  - Error is captured with context
  - Stack trace is available
  - User context is included
  - Notification is sent to team
  - Error is grouped correctly
  - Resolution is tracked
```

**US-012: APM Setup**

| Attribute | Value |
|-----------|-------|
| As a | DevOps team |
| I want to | Monitor application performance |
| So that | I can optimize response times |

**Acceptance Criteria:**
```
GIVEN APM is configured (Datadog/New Relic)
WHEN requests are processed
THEN:
  - Response times are tracked
  - Database queries are monitored
  - External API calls are traced
  - Error rates are visible
  - Alerts are configured for anomalies
```

### 4.4 Customer Support

**US-013: Live Chat Integration**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Chat with support |
| So that | I can get help quickly |

**Acceptance Criteria:**
```
GIVEN live chat widget is installed
WHEN I click chat button
THEN:
  - Chat window opens
  - I can type my question
  - Agent responds promptly
  - Chat history is saved
  - I receive transcript via email
```

**US-014: Help Center**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Find answers myself |
| So that | I don't need to contact support |

**Acceptance Criteria:**
```
GIVEN help center is available
WHEN I search for topic
THEN:
  - Relevant articles shown
  - Categories are organized
  - I can browse FAQ
  - Articles have helpful content
  - I can contact support if needed
```

### 4.5 Communication

**US-015: Transactional Emails**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Receive order emails |
| So that | I have confirmation of my actions |

**Acceptance Criteria:**
```
GIVEN important transaction occurs
WHEN email should be sent
THEN:
  - Email is delivered within 30 seconds
  - Email is from official domain
  - Content is accurate
  - Links work correctly
  - Email renders well on mobile
```

**US-016: SMS Notifications**

| Attribute | Value |
|-----------|-------|
| As a | Customer |
| I want to | Get SMS for important updates |
| So that | I'm informed promptly |

**Acceptance Criteria:**
```
GIVEN critical event occurs (order shipped, etc.)
WHEN SMS should be sent
THEN:
  - SMS delivered within 1 minute
  - Content is concise and clear
  - Sender ID is recognizable
  - No duplicate messages
```

---

## 5. Technical Specifications

### 5.1 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                     IqmalrPedia Platform                         │
└─────────────────────────────┬───────────────────────────────────┘
                              │
         ┌────────────────────┼────────────────────┐
         │                    │                    │
         ▼                    ▼                    ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│    Midtrans     │  │   RajaOngkir    │  │  Google/GTM     │
│  (Payment)      │  │  (Shipping)     │  │  (Analytics)    │
└─────────────────┘  └─────────────────┘  └─────────────────┘
         │                    │                    │
         │                    │                    │
         ▼                    ▼                    ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│    SendGrid     │  │    Sentry       │  │    Firebase     │
│   (Email)       │  │  (Monitoring)   │  │   (Push)        │
└─────────────────┘  └─────────────────┘  └─────────────────┘
         │
         ▼
┌─────────────────┐  ┌─────────────────┐
│    Twilio       │  │  Live Chat      │
│    (SMS)        │  │  (Support)      │
└─────────────────┘  └─────────────────┘
```

### 5.2 Midtrans Configuration

```javascript
// Midtrans client configuration
const midtransClient = new midtransClient.Snap({
  isProduction: true,
  serverKey: process.env.MIDTRANS_SERVER_KEY,
  clientKey: process.env.MIDTRANS_CLIENT_KEY
});

// Payment creation
const createTransaction = async (order) => {
  const parameter = {
    transaction_details: {
      order_id: order.orderNumber,
      gross_amount: order.total
    },
    customer_details: {
      first_name: order.customer.name,
      email: order.customer.email,
      phone: order.customer.phone
    },
    item_details: order.items.map(item => ({
      id: item.productId,
      price: item.price,
      quantity: item.quantity,
      name: item.name
    })),
    callbacks: {
      finish: `${BASE_URL}/order/${order.id}/payment-status`
    }
  };
  
  return await midtransClient.createTransaction(parameter);
};
```

### 5.3 RajaOngkir Configuration

```javascript
// RajaOngkir client
const rajaOngkirClient = axios.create({
  baseURL: 'https://api.rajaongkir.com/starter',
  headers: {
    'key': process.env.RAJAONGKIR_API_KEY
  }
});

// Shipping calculation with caching
const calculateShipping = async (origin, destination, weight) => {
  const cacheKey = `shipping:${origin}:${destination}:${weight}`;
  const cached = await redis.get(cacheKey);
  
  if (cached) return JSON.parse(cached);
  
  const response = await rajaOngkirClient.post('/cost', {
    origin,
    destination,
    weight,
    courier: 'jne:jnt:sicepat:pos:anteraja'
  });
  
  await redis.setex(cacheKey, 3600, JSON.stringify(response.data));
  return response.data;
};
```

### 5.4 Webhook Handling

```javascript
// Midtrans webhook handler
router.post('/webhooks/midtrans', async (req, res) => {
  try {
    // Verify signature
    const signatureKey = crypto.createHash('sha512')
      .update(orderId + statusCode + grossAmount + serverKey)
      .digest('hex');
    
    if (signatureKey !== req.body.signature_key) {
      return res.status(401).send('Invalid signature');
    }
    
    // Process notification
    const { order_id, transaction_status, payment_type } = req.body;
    
    await paymentService.handleNotification({
      orderId: order_id,
      status: transaction_status,
      paymentType: payment_type
    });
    
    res.status(200).send('OK');
  } catch (error) {
    console.error('Webhook error:', error);
    res.status(500).send('Error');
  }
});
```

### 5.5 Integration Checklist

```markdown
## Midtrans Production Checklist
- [ ] Production account approved
- [ ] API keys obtained
- [ ] Server key stored securely (env var)
- [ ] Client key configured in frontend
- [ ] Webhook URL configured in dashboard
- [ ] SSL certificate valid
- [ ] Settlement account verified
- [ ] Payment methods enabled
- [ ] Test transactions completed
- [ ] Refund tested

## RajaOngkir Production Checklist
- [ ] Production subscription active
- [ ] API key configured
- [ ] Rate limits documented
- [ ] Caching implemented
- [ ] Fallback rates defined
- [ ] All couriers tested

## Monitoring Checklist
- [ ] Sentry project created
- [ ] DSN configured
- [ ] Environment set
- [ ] Alerts configured
- [ ] Team members invited
- [ ] Slack integration enabled

## Analytics Checklist
- [ ] GA4 property created
- [ ] Measurement ID configured
- [ ] GTM container setup
- [ ] E-commerce tracking enabled
- [ ] Goals configured
- [ ] UTM parameters working
```

---

## 6. Dependencies

### 6.1 External Services

| Service | Purpose | Plan |
|---------|---------|------|
| Midtrans | Payment gateway | Pro plan |
| RajaOngkir | Shipping rates | Pro plan |
| SendGrid | Email | Essentials |
| Twilio | SMS | Pay-as-you-go |
| Sentry | Error tracking | Team plan |
| Google Analytics | Analytics | Free |
| Firebase | Push notifications | Blaze plan |

### 6.2 Team Dependencies

| Role | Responsibility | Availability |
|------|----------------|--------------|
| Backend Engineer (2) | Integration implementation | Full |
| DevOps Engineer | Monitoring setup | 75% |
| Frontend Engineer | Widget integration | 50% |
| QA Engineer | Integration testing | Week 18 |

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| API downtime | Low | High | Retry logic, fallback mechanisms |
| Rate limit exceeded | Medium | Medium | Caching, queue system |
| Webhook failures | Medium | High | Retry queue, manual sync |
| Security breach | Low | Critical | Secure key storage, rotation policy |

---

## 8. Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Payment success rate | > 99% | Midtrans dashboard |
| Webhook processing time | < 1 second | Monitoring |
| Email deliverability | > 98% | SendGrid metrics |
| Error detection time | < 1 minute | Sentry alerts |

---

## 9. Timeline

### Week 17: Payment Integration
- Day 1-2: Midtrans production setup
- Day 3: E-wallet & card integration
- Day 4: Webhook handling, refunds
- Day 5: Testing & validation

### Week 18: Shipping & Support Integration
- Day 1-2: RajaOngkir production setup
- Day 3: Analytics & monitoring setup
- Day 4: Customer support tools
- Day 5: Integration testing

---

## 10. Acceptance Criteria

### Must Have (P0)
- [ ] Midtrans production ready (VA, E-wallet, Card)
- [ ] Payment webhooks working
- [ ] RajaOngkir production API working
- [ ] Error monitoring (Sentry)
- [ ] Email notifications working
- [ ] Google Analytics configured

### Should Have (P1)
- [ ] Refund processing
- [ ] APM monitoring
- [ ] Live chat integration
- [ ] SMS notifications

### Nice to Have (P2)
- [ ] Advanced fraud detection
- [ ] WhatsApp integration
- [ ] Marketing automation

---

## 11. Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Manager | | | |
| Tech Lead | | | |
| Operations Lead | | | |
