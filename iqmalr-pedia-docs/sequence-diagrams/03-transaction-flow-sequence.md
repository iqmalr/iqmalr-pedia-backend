# Sequence Diagram: Transaction Flow

## 1. Shopping Cart Management Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant PS as Product Service
    participant RDS as Redis Cache
    participant DB as Transaction Database

    rect rgb(240, 255, 240)
        Note over C,DB: Add Item to Cart
        C->>AG: POST /api/v1/cart/items
        Note over C,AG: {productId, variantId, quantity}
        
        AG->>TS: Forward Request
        
        TS->>PS: Validate Product (gRPC)
        Note over TS,PS: Check: exists, active, in-stock
        PS-->>TS: {valid: true, price, stock, vendorId}
        
        alt Invalid Product
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Product unavailable
        else Out of Stock
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Insufficient stock
        else Product Available
            TS->>TS: Get or Create Cart
            Note over TS: Guest: sessionId, User: userId
            
            TS->>RDS: GET cart:{identifier}
            RDS-->>TS: Existing Cart or null
            
            alt Cart Exists
                TS->>TS: Check if item already in cart
                alt Item Exists
                    TS->>TS: Update Quantity
                else New Item
                    TS->>TS: Add New Item
                end
            else No Cart
                TS->>TS: Create New Cart
            end
            
            TS->>TS: Validate Cart Rules
            Note over TS: Check vendor restrictions, max quantity
            
            TS->>RDS: SET cart:{identifier} {cartData}
            Note over TS,RDS: TTL = 7 days
            
            TS->>TS: Calculate Totals
            
            TS-->>AG: 200 OK
            Note over TS,AG: {cartId, items: [...], totals}
            AG-->>C: Cart Updated
        end
    end
    
    rect rgb(255, 250, 240)
        Note over C,DB: Get Cart
        C->>AG: GET /api/v1/cart
        AG->>TS: Forward Request
        
        TS->>RDS: GET cart:{identifier}
        
        alt Cart Empty
            RDS-->>TS: null or empty
            TS-->>AG: 200 OK
            Note over TS,AG: {items: [], totals: {}}
        else Cart Has Items
            RDS-->>TS: Cart Data
            
            TS->>PS: Validate Cart Items (gRPC)
            Note over TS,PS: Check prices, stock, availability
            PS-->>TS: Validation Results
            
            loop For invalid items
                TS->>TS: Remove/Update invalid items
            end
            
            TS->>TS: Recalculate Totals
            TS->>RDS: SET cart:{identifier} {updatedCart}
            
            TS-->>AG: 200 OK
            AG-->>C: Cart with Validated Items
        end
    end
```

## 2. Checkout Initiation Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant PS as Product Service
    participant US as User Service
    participant SS as Shipping Service
    participant PRS as Promotion Service
    participant RDS as Redis Cache
    participant DB as Transaction Database

    C->>AG: POST /api/v1/checkout
    Note over C,AG: {shippingAddressId, billingAddressId}
    
    AG->>TS: Forward Request
    
    TS->>RDS: GET cart:{userId}
    RDS-->>TS: Cart Data
    
    alt Cart Empty
        TS-->>AG: 400 Bad Request
        AG-->>C: Error: Cart is empty
    else Cart Has Items
        TS->>US: Get Addresses (gRPC)
        US-->>TS: {shippingAddress, billingAddress}
        
        alt Address Invalid
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Invalid address
        else Valid Address
            TS->>PS: Reserve Stock (gRPC)
            Note over TS,PS: Reserve items for 15 minutes
            
            alt Stock Reservation Failed
                PS-->>TS: Error: Stock unavailable
                TS-->>AG: 409 Conflict
                Note over TS,AG: {unavailableItems: [...]}
                AG-->>C: Error: Some items out of stock
            else Stock Reserved
                PS-->>TS: Reservation ID
                
                TS->>TS: Group Items by Vendor
                Note over TS: Each vendor = separate order
                
                TS->>SS: Calculate Shipping Cost (gRPC)
                Note over TS,SS: {items, originAddress, destinationAddress}
                SS-->>TS: {shippingOptions, costs}
                
                TS->>TS: Calculate Subtotal, Tax, Fees
                
                TS->>DB: INSERT INTO checkout_sessions (user_id, cart_snapshot, shipping_address, expires_at)
                DB-->>TS: checkoutSessionId
                
                TS->>RDS: SET checkout:{sessionId} {sessionData}
                Note over TS,RDS: TTL = 15 minutes
                
                TS-->>AG: 200 OK
                Note over TS,AG: {checkoutSessionId, orderSummary, shippingOptions, expiresAt}
                AG-->>C: Checkout Session Created
            end
        end
    end
```

## 3. Apply Promotion/Discount Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant PRS as Promotion Service
    participant RDS as Redis Cache
    participant DB as Transaction Database

    C->>AG: POST /api/v1/checkout/{sessionId}/apply-promo
    Note over C,AG: {promoCode}
    
    AG->>TS: Forward Request
    
    TS->>RDS: GET checkout:{sessionId}
    RDS-->>TS: Checkout Session
    
    alt Session Expired
        TS-->>AG: 410 Gone
        AG-->>C: Error: Checkout session expired
    else Session Valid
        TS->>PRS: Validate Promo Code (gRPC)
        Note over TS,PRS: {code, userId, cartItems, subtotal}
        
        PRS->>DB: SELECT * FROM promotions WHERE code = ? AND status = ACTIVE
        DB-->>PRS: Promotion Record
        
        alt Invalid Code
            PRS-->>TS: {valid: false, reason: "Invalid code"}
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Invalid promo code
        else Code Expired
            PRS-->>TS: {valid: false, reason: "Expired"}
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Promo code expired
        else Usage Limit Reached
            PRS-->>TS: {valid: false, reason: "Limit reached"}
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Promo code usage limit reached
        else Minimum Not Met
            PRS-->>TS: {valid: false, reason: "Minimum purchase not met"}
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Minimum purchase requirement not met
        else Valid Promo
            PRS->>PRS: Calculate Discount
            Note over PRS: Percentage or fixed amount
            
            PRS->>DB: SELECT * FROM promotion_usages WHERE promotion_id = ? AND user_id = ?
            
            alt Already Used (for single-use)
                PRS-->>TS: {valid: false, reason: "Already used"}
                TS-->>AG: 400 Bad Request
                AG-->>C: Error: You have already used this code
            else Can Use
                PRS-->>TS: {valid: true, discount: 50000, type: percentage, description}
                
                TS->>TS: Apply Discount to Order
                TS->>TS: Recalculate Totals
                
                TS->>RDS: SET checkout:{sessionId} {updatedSession}
                
                TS-->>AG: 200 OK
                Note over TS,AG: {discount, newTotal, promoApplied}
                AG-->>C: Promo Applied Successfully
            end
        end
    end
```

## 4. Payment Processing Flow (Midtrans Integration)

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant PS as Payment Gateway (Midtrans)
    participant PS_SVC as Product Service
    participant RDS as Redis Cache
    participant DB as Transaction Database
    participant RMQ as RabbitMQ

    rect rgb(240, 255, 240)
        Note over C,RMQ: Create Payment Transaction
        C->>AG: POST /api/v1/checkout/{sessionId}/pay
        Note over C,AG: {paymentMethod: bank_transfer|credit_card|ewallet}
        
        AG->>TS: Forward Request
        
        TS->>RDS: GET checkout:{sessionId}
        RDS-->>TS: Checkout Session
        
        alt Session Expired
            TS->>PS_SVC: Release Stock Reservation
            TS-->>AG: 410 Gone
            AG-->>C: Error: Session expired, please restart checkout
        else Session Valid
            TS->>TS: Generate Order Number
            Note over TS: Format: ORD-{timestamp}-{random}
            
            TS->>DB: BEGIN TRANSACTION
            
            loop For each vendor (create separate orders)
                TS->>DB: INSERT INTO orders (order_number, user_id, vendor_id, status, items, subtotal, shipping_cost, discount, tax, total, shipping_address)
                DB-->>TS: orderId
                
                loop For each item in vendor order
                    TS->>DB: INSERT INTO order_items (order_id, product_id, variant_id, quantity, price, total)
                end
            end
            
            TS->>DB: INSERT INTO payments (order_ids, amount, payment_method, status)
            DB-->>TS: paymentId
            
            TS->>DB: COMMIT
            
            TS->>PS: Create Transaction
            Note over TS,PS: POST /v2/charge
            Note over TS,PS: {transaction_details, item_details, customer_details}
            
            PS-->>TS: {token, redirect_url, transaction_id}
            
            TS->>DB: UPDATE payments SET gateway_transaction_id = ?, gateway_token = ?
            
            TS->>RDS: DEL checkout:{sessionId}
            Note over TS,RDS: Clear checkout session
            
            TS-->>AG: 201 Created
            Note over TS,AG: {paymentId, orderId, paymentUrl, token}
            AG-->>C: Redirect to Payment Gateway
        end
    end
    
    rect rgb(255, 250, 240)
        Note over C,RMQ: Payment Callback (Webhook)
        PS->>AG: POST /api/v1/payments/webhook/midtrans
        Note over PS,AG: Signature verified
        
        AG->>TS: Forward Request
        
        TS->>TS: Verify Signature
        Note over TS: SHA512(orderId+statusCode+grossAmount+serverKey)
        
        alt Invalid Signature
            TS-->>AG: 401 Unauthorized
            AG-->>PS: Error
        else Valid Signature
            TS->>DB: SELECT * FROM payments WHERE gateway_transaction_id = ?
            DB-->>TS: Payment Record
            
            TS->>DB: UPDATE payments SET status = ?, paid_at = ?, gateway_response = ? WHERE id = ?
            
            alt Payment Success
                TS->>DB: UPDATE orders SET status = PAID, paid_at = NOW() WHERE id IN (?)
                
                TS->>PS_SVC: Confirm Stock Reservation (gRPC)
                Note over TS,PS_SVC: Convert reserved stock to sold
                
                TS->>RMQ: Publish Event: order.paid
                Note over TS,RMQ: {orderIds, userId, paymentId}
                
                Note over RMQ: Trigger: Send invoice, notify vendor, create shipping
                
            else Payment Failed
                TS->>DB: UPDATE orders SET status = PAYMENT_FAILED WHERE id IN (?)
                
                TS->>PS_SVC: Release Stock Reservation (gRPC)
                
                TS->>RMQ: Publish Event: payment.failed
                Note over TS,RMQ: {orderIds, reason}
                
            else Payment Pending
                TS->>DB: UPDATE orders SET status = PENDING_PAYMENT WHERE id IN (?)
                
                Note over TS: Wait for further updates
            end
            
            TS-->>AG: 200 OK
            AG-->>PS: Acknowledged
        end
    end
```

## 5. Order Status Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant SS as Shipping Service
    participant NS as Notification Service
    participant DB as Transaction Database
    participant RDS as Redis Cache
    participant RMQ as RabbitMQ

    state Payment-Pending as PP
    state Paid as PA
    state Processing as PR
    state Shipped as SH
    state Delivered as DE
    state Completed as CO
    state Cancelled as CA
    
    rect rgb(240, 255, 240)
        Note over C,RMQ: Vendor Confirms Order
        C->>AG: PUT /api/v1/orders/{orderId}/process
        Note over C,AG: Vendor action
        
        AG->>TS: Forward Request
        TS->>DB: SELECT * FROM orders WHERE id = ?
        DB-->>TS: Order (status: PAID)
        
        TS->>DB: UPDATE orders SET status = PROCESSING, processed_at = NOW() WHERE id = ?
        
        TS->>SS: Create Shipment (gRPC)
        Note over TS,SS: {orderId, vendorId, shippingAddress, items}
        SS-->>TS: {trackingNumber, estimatedDelivery}
        
        TS->>DB: UPDATE orders SET tracking_number = ? WHERE id = ?
        
        TS->>RMQ: Publish Event: order.processing
        Note over TS,RMQ: {orderId, vendorId}
        
        RMQ->>NS: Notify Customer
        
        TS-->>AG: 200 OK
        AG-->>C: Order Status Updated
    end
    
    rect rgb(255, 250, 240)
        Note over C,RMQ: Order Shipped
        C->>AG: PUT /api/v1/orders/{orderId}/ship
        Note over C,AG: Vendor action with tracking info
        
        AG->>TS: Forward Request
        
        TS->>DB: UPDATE orders SET status = SHIPPED, shipped_at = NOW(), tracking_number = ? WHERE id = ?
        
        TS->>SS: Update Shipment Status (gRPC)
        
        TS->>RMQ: Publish Event: order.shipped
        Note over TS,RMQ: {orderId, trackingNumber, estimatedDelivery}
        
        RMQ->>NS: Send Shipping Notification
        
        TS-->>AG: 200 OK
        AG-->>C: Order Shipped
    end
    
    rect rgb(255, 248, 240)
        Note over C,RMQ: Order Delivered
        SS->>TS: Shipment Delivered (gRPC callback)
        Note over SS,TS: {trackingNumber, deliveredAt}
        
        TS->>DB: UPDATE orders SET status = DELIVERED, delivered_at = NOW() WHERE tracking_number = ?
        
        TS->>RMQ: Publish Event: order.delivered
        Note over TS,RMQ: {orderId, deliveredAt}
        
        RMQ->>NS: Send Delivery Notification
        Note over NS: Ask for review
        
        Note over TS: Start auto-complete timer (7 days)
    end
    
    rect rgb(240, 248, 255)
        Note over C,RMQ: Order Completed
        alt Customer Confirms
            C->>AG: PUT /api/v1/orders/{orderId}/complete
            AG->>TS: Forward Request
        else Auto-Complete Timer
            TS->>TS: 7 days passed
        end
        
        TS->>DB: UPDATE orders SET status = COMPLETED, completed_at = NOW() WHERE id = ?
        
        TS->>RMQ: Publish Event: order.completed
        Note over TS,RMQ: {orderId, userId, items}
        
        Note over RMQ: Trigger: Update vendor stats, product stats, loyalty points
        
        TS-->>AG: 200 OK
        AG-->>C: Order Completed
    end
```

## 6. Order Cancellation Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant PS as Product Service
    participant PRS as Payment Gateway
    participant DB as Transaction Database
    participant RMQ as RabbitMQ
    participant NS as Notification Service

    C->>AG: POST /api/v1/orders/{orderId}/cancel
    Note over C,AG: {reason}
    
    AG->>TS: Forward Request
    
    TS->>DB: SELECT * FROM orders WHERE id = ?
    DB-->>TS: Order Record
    
    alt Order Not Found
        TS-->>AG: 404 Not Found
        AG-->>C: Error: Order not found
    else Unauthorized
        TS-->>AG: 403 Forbidden
        AG-->>C: Error: Unauthorized
    else Cannot Cancel (Shipped/Delivered)
        TS-->>AG: 400 Bad Request
        AG-->>C: Error: Cannot cancel order in current status
    else Can Cancel
        TS->>TS: Check Cancellation Rules
        
        alt Payment Completed
            TS->>PRS: Request Refund
            Note over TS,PRS: POST /v2/{orderId}/refund
            PRS-->>TS: {refundId, status}
            
            TS->>DB: INSERT INTO refunds (order_id, amount, reason, status)
        end
        
        TS->>DB: UPDATE orders SET status = CANCELLED, cancelled_at = NOW(), cancellation_reason = ? WHERE id = ?
        
        TS->>PS: Release Stock Reservation (gRPC)
        Note over TS,PS: Return reserved items to stock
        
        alt Promotion Used
            TS->>TS: Restore Promotion Usage
        end
        
        TS->>RMQ: Publish Event: order.cancelled
        Note over TS,RMQ: {orderId, reason, refundAmount}
        
        RMQ->>NS: Send Cancellation Notification
        
        TS-->>AG: 200 OK
        Note over TS,AG: {orderId, status, refundInfo}
        AG-->>C: Order Cancelled
    end
```

## 7. Refund Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant V as Vendor App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant PS as Payment Gateway
    participant DB as Transaction Database
    participant RMQ as RabbitMQ

    rect rgb(240, 255, 240)
        Note over C,RMQ: Request Refund
        C->>AG: POST /api/v1/orders/{orderId}/refund
        Note over C,AG: {items: [{id, quantity}], reason, evidence}
        
        AG->>TS: Forward Request
        
        TS->>DB: SELECT * FROM orders WHERE id = ?
        DB-->>TS: Order (status: DELIVERED/COMPLETED)
        
        alt Refund Period Expired
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Refund period expired (7 days)
        else Within Refund Period
            TS->>DB: INSERT INTO refund_requests (order_id, user_id, items, reason, status)
            DB-->>TS: requestId
            
            TS->>RMQ: Publish Event: refund.requested
            Note over TS,RMQ: {requestId, orderId, vendorId}
            
            TS-->>AG: 201 Created
            Note over TS,AG: {requestId, status: PENDING}
            AG-->>C: Refund Request Submitted
        end
    end
    
    rect rgb(255, 250, 240)
        Note over V,RMQ: Vendor Approves/Rejects Refund
        V->>AG: PUT /api/v1/refunds/{requestId}/review
        Note over V,AG: {action: approve|reject, notes}
        
        AG->>TS: Forward Request
        
        TS->>DB: SELECT * FROM refund_requests WHERE id = ?
        DB-->>TS: Refund Request
        
        alt Action = Approve
            TS->>TS: Calculate Refund Amount
            
            TS->>PS: Process Refund
            Note over TS,PS: POST /v2/{orderId}/refund
            PS-->>TS: {refundId, status}
            
            TS->>DB: UPDATE refund_requests SET status = APPROVED, approved_at = NOW(), refund_amount = ?
            TS->>DB: INSERT INTO refunds (order_id, request_id, amount, status)
            
            TS->>DB: UPDATE order_items SET refund_status = REFUNDED WHERE id IN (?)
            
            TS->>RMQ: Publish Event: refund.approved
            Note over TS,RMQ: {requestId, refundAmount}
            
        else Action = Reject
            TS->>DB: UPDATE refund_requests SET status = REJECTED, rejected_at = NOW(), rejection_reason = ?
            
            TS->>RMQ: Publish Event: refund.rejected
            Note over TS,RMQ: {requestId, reason}
        end
        
        TS-->>AG: 200 OK
        AG-->>V: Refund Reviewed
    end
```

## 8. Order Query Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant DB as Transaction Database
    participant RDS as Redis Cache

    rect rgb(240, 255, 240)
        Note over C,RDS: Get Order List
        C->>AG: GET /api/v1/orders?page=1&status=active
        Note over C,AG: Optional filters: status, dateRange
        
        AG->>TS: Forward Request
        
        TS->>TS: Validate Filters
        TS->>DB: SELECT * FROM orders WHERE user_id = ? AND status IN (?) ORDER BY created_at DESC LIMIT ? OFFSET ?
        DB-->>TS: Orders
        
        TS->>DB: SELECT COUNT(*) FROM orders WHERE user_id = ? AND status IN (?)
        DB-->>TS: Total Count
        
        TS-->>AG: 200 OK
        Note over TS,AG: {orders: [...], pagination: {...}}
        AG-->>C: Order List
    end
    
    rect rgb(255, 250, 240)
        Note over C,RDS: Get Order Detail
        C->>AG: GET /api/v1/orders/{orderId}
        
        AG->>TS: Forward Request
        
        TS->>RDS: GET order:{orderId}
        
        alt Cache Hit
            RDS-->>TS: Cached Order
            TS-->>AG: 200 OK (from cache)
            AG-->>C: Order Detail
        else Cache Miss
            RDS-->>TS: null
            
            TS->>DB: SELECT o.*, v.name as vendor_name FROM orders o JOIN vendors v ON o.vendor_id = v.id WHERE o.id = ?
            DB-->>TS: Order
            
            TS->>DB: SELECT oi.*, p.name, p.slug, pi.url as image FROM order_items oi JOIN products p ON oi.product_id = p.id LEFT JOIN product_images pi ON p.id = pi.product_id AND pi.position = 0 WHERE oi.order_id = ?
            DB-->>TS: Order Items
            
            TS->>DB: SELECT * FROM shipments WHERE order_id = ?
            DB-->>TS: Shipment Info
            
            TS->>DB: SELECT * FROM payments WHERE order_id = ?
            DB-->>TS: Payment Info
            
            TS->>TS: Assemble Order Detail
            TS->>RDS: SETEX order:{orderId} 300 {orderData}
            Note over TS,RDS: Cache for 5 minutes
            
            TS-->>AG: 200 OK
            AG-->>C: Order Detail
        end
    end
```

## 9. Invoice Generation Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant DB as Transaction Database
    participant MS as Media Service

    C->>AG: GET /api/v1/orders/{orderId}/invoice
    Note over C,AG: Accept: application/pdf
    
    AG->>TS: Forward Request
    
    TS->>DB: SELECT o.*, u.name, u.email FROM orders o JOIN users u ON o.user_id = u.id WHERE o.id = ?
    DB-->>TS: Order with User
    
    TS->>DB: SELECT oi.*, p.name, p.sku FROM order_items oi JOIN products p ON oi.product_id = p.id WHERE oi.order_id = ?
    DB-->>TS: Order Items
    
    TS->>DB: SELECT * FROM payments WHERE order_id = ?
    DB-->>TS: Payment Info
    
    TS->>TS: Generate Invoice Number
    Note over TS: Format: INV-{year}-{month}-{sequence}
    
    TS->>MS: Generate PDF (gRPC)
    Note over TS,MS: {template: invoice, data: {order, items, payment}}
    MS-->>TS: {pdfUrl, pdfBase64}
    
    TS->>DB: INSERT INTO invoices (order_id, invoice_number, pdf_url, generated_at)
    
    TS-->>AG: 200 OK
    Note over TS,AG: Content-Type: application/pdf
    AG-->>C: Invoice PDF
```

## 10. Dispute Flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Customer App
    participant V as Vendor App
    participant A as Admin App
    participant AG as API Gateway
    participant TS as Transaction Service
    participant DB as Transaction Database
    participant RMQ as RabbitMQ
    participant NS as Notification Service

    rect rgb(240, 255, 240)
        Note over C,NS: Create Dispute
        C->>AG: POST /api/v1/orders/{orderId}/dispute
        Note over C,AG: {type, reason, description, evidence: [images]}
        
        AG->>TS: Forward Request
        
        TS->>DB: SELECT * FROM orders WHERE id = ?
        DB-->>TS: Order
        
        alt Dispute Period Expired
            TS-->>AG: 400 Bad Request
            AG-->>C: Error: Dispute period expired
        else Within Period
            TS->>DB: INSERT INTO disputes (order_id, user_id, type, reason, description, status)
            DB-->>TS: disputeId
            
            loop For each evidence
                TS->>DB: INSERT INTO dispute_evidence (dispute_id, url, type)
            end
            
            TS->>DB: UPDATE orders SET status = DISPUTED WHERE id = ?
            
            TS->>RMQ: Publish Event: dispute.created
            Note over TS,RMQ: {disputeId, orderId, type}
            
            RMQ->>NS: Notify Vendor & Admin
            
            TS-->>AG: 201 Created
            AG-->>C: Dispute Created
        end
    end
    
    rect rgb(255, 250, 240)
        Note over C,NS: Admin Resolves Dispute
        A->>AG: PUT /api/v1/admin/disputes/{disputeId}/resolve
        Note over A,AG: {resolution, action: refund|partial_refund|reject, notes}
        
        AG->>TS: Forward Request
        
        TS->>DB: SELECT * FROM disputes WHERE id = ?
        DB-->>TS: Dispute
        
        alt Action = Refund
            TS->>TS: Process Full Refund
            TS->>DB: UPDATE orders SET status = REFUNDED WHERE id = ?
        else Action = Partial Refund
            TS->>TS: Process Partial Refund
            TS->>DB: UPDATE orders SET status = PARTIALLY_REFUNDED WHERE id = ?
        else Action = Reject
            TS->>DB: UPDATE orders SET status = COMPLETED WHERE id = ?
        end
        
        TS->>DB: UPDATE disputes SET status = RESOLVED, resolution = ?, resolved_at = NOW(), resolved_by = ? WHERE id = ?
        
        TS->>RMQ: Publish Event: dispute.resolved
        Note over TS,RMQ: {disputeId, resolution}
        
        RMQ->>NS: Notify Customer & Vendor
        
        TS-->>AG: 200 OK
        AG-->>A: Dispute Resolved
    end
```

## Order Status State Machine

```
┌─────────────────┐
│  PENDING_PAYMENT │ ──────(timeout)──────► CANCELLED
└────────┬────────┘
         │
    (payment success)
         │
         ▼
┌─────────────────┐
│      PAID       │ ──────(cancel)───────► CANCELLED + REFUND
└────────┬────────┘
         │
   (vendor confirms)
         │
         ▼
┌─────────────────┐
│   PROCESSING    │ ──────(cancel)───────► CANCELLED + REFUND
└────────┬────────┘
         │
    (handover to courier)
         │
         ▼
┌─────────────────┐
│     SHIPPED     │
└────────┬────────┘
         │
    (delivered)
         │
         ▼
┌─────────────────┐
│    DELIVERED    │ ──────(dispute)──────► DISPUTED
└────────┬────────┘
         │
  (confirm or 7 days)
         │
         ▼
┌─────────────────┐
│    COMPLETED    │
└─────────────────┘
```

## Error Handling Summary

| Error Code | Description | Action |
|------------|-------------|--------|
| 400 | Invalid order data | Display validation errors |
| 402 | Payment failed | Redirect to payment retry |
| 403 | Unauthorized access | Redirect to login |
| 404 | Order not found | Show 404 page |
| 409 | Stock conflict | Show available quantity |
| 410 | Checkout expired | Restart checkout |
| 422 | Invalid status transition | Show current status |

## Performance Considerations

### Database Indexing
- Index on `orders(user_id, status, created_at)`
- Index on `orders(vendor_id, status)`
- Index on `order_items(order_id)`
- Index on `payments(order_id, status)`

### Caching Strategy
| Data | Cache Key | TTL | Invalidation |
|------|-----------|-----|--------------|
| Order Detail | order:{id} | 5 min | On status change |
| Order List | orders:user:{id}:{page} | 1 min | On new order |
| Cart | cart:{identifier} | 7 days | On modification |

### Background Jobs
- Auto-complete orders after 7 days
- Payment status polling
- Invoice generation
- Stock reservation cleanup
- Order analytics aggregation
