# IqmalrPedia - Transaction Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `transaction_db` |
| Service | Transaction Service |
| Port | 5437 |
| Purpose | Cart, orders, payments, transactions, withdrawals |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `carts` | Shopping cart header |
| `cart_items` | Items dalam keranjang belanja |
| `orders` | Order header dengan semua informasi pesanan |
| `order_items` | Detail item dalam setiap order |
| `order_status_history` | History perubahan status order |
| `payments` | Data pembayaran order |
| `payment_methods` | Metode pembayaran yang tersedia |
| `transactions` | Transaksi keuangan vendor (saldo, earning) |
| `withdrawals` | Penarikan dana vendor |
| `coupons` | Master data kupon diskon |
| `coupon_usages` | Log penggunaan kupon oleh user |

---

## 📊 Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────────────────────────────────────┐
│                                   transaction_db ERD                                              │
├─────────────────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                                  │
│  ┌────────────────────┐         ┌────────────────────┐         ┌────────────────────────────┐  │
│  │       carts        │───1:N───│    cart_items      │         │      payment_methods       │  │
│  ├────────────────────┤         ├────────────────────┤         ├────────────────────────────┤  │
│  │ PK id              │         │ PK id              │         │ PK id                      │  │
│  │ FK user_id         │         │ FK cart_id         │         │    code                    │  │
│  │ FK coupon_id       │         │ FK product_id      │         │    name                    │  │
│  │    session_id      │         │ FK variant_id      │         │    provider                │  │
│  │    subtotal        │         │ FK vendor_id       │         │    type                    │  │
│  │    discount_amount │         │    quantity        │         │    fee_percentage          │  │
│  │    total_amount    │         │    price           │         │    min_amount              │  │
│  │    currency        │         │    discount_price  │         │    max_amount              │  │
│  │    notes           │         │    subtotal        │         │    is_active               │  │
│  │    expires_at      │         │    notes           │         │    icon_url                │  │
│  │    created_at      │         │    created_at      │         │    created_at              │  │
│  │    updated_at      │         └────────────────────┘         └────────────────────────────┘  │
│  └────────────────────┘                                                                         │
│           │                                                                                      │
│           │ 1:1 (convert)                                                                        │
│           ▼                                                                                      │
│  ┌───────────────────────────────────────────────────────────────────────────────────────────┐  │
│  │                                       orders                                              │  │
│  ├───────────────────────────────────────────────────────────────────────────────────────────┤  │
│  │ PK  id                    UUID                                                            │  │
│  │ FK  user_id               UUID (ref auth_db.users)                                        │  │
│  │     order_number          VARCHAR(20) UNIQUE                                              │  │
│  │     status                ENUM (pending, confirmed, processing, shipped, delivered, etc.)  │  │
│  │     payment_status        ENUM (pending, paid, failed, refunded, partial)                 │  │
│  │     fulfillment_status    ENUM (unfulfilled, partial, fulfilled)                          │  │
│  │     shipping_address      JSONB                                                           │  │
│  │     billing_address       JSONB                                                           │  │
│  │     subtotal              DECIMAL(15,2)                                                   │  │
│  │     discount_amount       DECIMAL(15,2)                                                   │  │
│  │     shipping_cost         DECIMAL(15,2)                                                   │  │
│  │     tax_amount            DECIMAL(15,2)                                                   │  │
│  │     total_amount          DECIMAL(15,2)                                                   │  │
│  │ FK  coupon_id             UUID                                                            │  │
│  │     coupon_code           VARCHAR(50)                                                     │  │
│  │     notes                 TEXT                                                            │  │
│  │     internal_notes        TEXT                                                            │  │
│  │     confirmed_at          TIMESTAMPTZ                                                     │  │
│  │     shipped_at            TIMESTAMPTZ                                                     │  │
│  │     delivered_at          TIMESTAMPTZ                                                     │  │
│  │     cancelled_at          TIMESTAMPTZ                                                     │  │
│  │     cancellation_reason   TEXT                                                            │  │
│  │     created_at            TIMESTAMPTZ                                                     │  │
│  │     updated_at            TIMESTAMPTZ                                                     │  │
│  │     deleted_at            TIMESTAMPTZ                                                     │  │
│  └───────────────────────────────────┬───────────────────────────────────────────────────────┘  │
│                                      │                                                           │
│          ┌───────────────────────────┼───────────────────────────┐                              │
│          │ 1:N                       │ 1:N                       │ 1:N                          │
│          ▼                           ▼                           ▼                              │
│  ┌────────────────────┐    ┌─────────────────────────┐    ┌────────────────────┐             │
│  │    order_items     │    │ order_status_history    │    │     payments       │             │
│  ├────────────────────┤    ├─────────────────────────┤    ├────────────────────┤             │
│  │ PK id              │    │ PK id                   │    │ PK id              │             │
│  │ FK order_id        │    │ FK order_id             │    │ FK order_id        │             │
│  │ FK product_id      │    │ FK payment_id           │    │ FK payment_method  │             │
│  │ FK variant_id      │    │    status_from          │    │    payment_number  │             │
│  │ FK vendor_id       │    │    status_to            │    │    amount          │             │
│  │    product_name    │    │    payment_status_from  │    │    currency        │             │
│  │    variant_name    │    │    payment_status_to    │    │    status          │             │
│  │    quantity        │    │    reason               │    │    provider        │             │
│  │    price           │    │    notes                │    │    provider_ref    │             │
│  │    discount_price  │    │    created_by           │    │    paid_at         │             │
│  │    subtotal        │    │    created_at           │    │    expired_at      │             │
│  │    weight          │    └─────────────────────────┘    │    callback_data   │             │
│  │    is_digital      │                                   │    metadata        │             │
│  │    download_url    │    ┌─────────────────────────┐    │    created_at      │             │
│  │    fulfilled_qty   │    │       coupons           │    │    updated_at      │             │
│  │    fulfilled_at    │    ├─────────────────────────┤    └────────────────────┘             │
│  │    created_at      │    │ PK id                   │                                      │
│  └────────────────────┘    │    code                 │                                      │
│                            │    name                 │                                      │
│                            │    description          │                                      │
│                            │    type                 │                                      │
│                            │    value                │                                      │
│                            │    min_order_amount     │                                      │
│                            │    max_discount         │                                      │
│                            │    usage_limit          │                                      │
│                            │    used_count           │                                      │
│                            │    valid_from           │                                      │
│                            │    valid_until          │                                      │
│                            │    is_active            │                                      │
│                            │    created_at           │                                      │
│                            └───────────┬─────────────┘                                      │
│                                        │                                                    │
│                                        │ 1:N                                                │
│                                        ▼                                                    │
│                            ┌─────────────────────────┐                                      │
│                            │    coupon_usages        │                                      │
│                            ├─────────────────────────┤                                      │
│                            │ PK id                   │                                      │
│                            │ FK coupon_id            │                                      │
│                            │ FK order_id             │                                      │
│                            │ FK user_id              │                                      │
│                            │    discount_amount      │                                      │
│                            │    created_at           │                                      │
│                            └─────────────────────────┘                                      │
│                                                                                               │
│  ┌─────────────────────────────────────────────────────────────────────────────────────────┐  │
│  │                                    transactions                                          │  │
│  ├─────────────────────────────────────────────────────────────────────────────────────────┤  │
│  │ PK  id                  UUID                                                             │  │
│  │ FK  vendor_id           UUID (ref vendor_db.vendor_stores)                              │  │
│  │ FK  order_id            UUID                                                             │  │
│  │ FK  order_item_id       UUID                                                             │  │
│  │     transaction_type    ENUM (earning, withdrawal, refund, adjustment)                   │  │
│  │     amount              DECIMAL(15,2)                                                    │  │
│  │     balance_before      DECIMAL(15,2)                                                    │  │
│  │     balance_after       DECIMAL(15,2)                                                    │  │
│  │     status              ENUM (pending, completed, failed, cancelled)                     │  │
│  │     description         TEXT                                                             │  │
│  │     metadata            JSONB                                                            │  │
│  │     created_at          TIMESTAMPTZ                                                      │  │
│  └─────────────────────────────────────────────────────────────────────────────────────────┘  │
│                                                                                               │
│  ┌─────────────────────────────────────────────────────────────────────────────────────────┐  │
│  │                                    withdrawals                                           │  │
│  ├─────────────────────────────────────────────────────────────────────────────────────────┤  │
│  │ PK  id                  UUID                                                             │  │
│  │ FK  vendor_id           UUID (ref vendor_db.vendor_stores)                              │  │
│  │ FK  bank_account_id     UUID (ref vendor_db.vendor_bank_accounts)                       │  │
│  │     withdrawal_number   VARCHAR(20) UNIQUE                                               │  │
│  │     amount              DECIMAL(15,2)                                                    │  │
│  │     fee                 DECIMAL(15,2)                                                    │  │
│  │     net_amount          DECIMAL(15,2)                                                    │  │
│  │     status              ENUM (pending, processing, completed, failed, cancelled)         │  │
│  │     bank_name           VARCHAR(100)                                                     │  │
│  │     bank_code           VARCHAR(10)                                                      │  │
│  │     account_number      VARCHAR(50)                                                      │  │
│  │     account_holder      VARCHAR(255)                                                     │  │
│  │     processed_at        TIMESTAMPTZ                                                      │  │
│  │     completed_at        TIMESTAMPTZ                                                      │  │
│  │     failure_reason      TEXT                                                             │  │
│  │     notes               TEXT                                                             │  │
│  │     created_at          TIMESTAMPTZ                                                      │  │
│  │     updated_at          TIMESTAMPTZ                                                      │  │
│  └─────────────────────────────────────────────────────────────────────────────────────────┘  │
│                                                                                               │
└───────────────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. carts

Shopping cart header untuk menyimpan keranjang belanja user.

```sql
-- Create enum for cart status
CREATE TYPE cart_status AS ENUM ('active', 'abandoned', 'converted', 'expired');

-- Create carts table
CREATE TABLE carts (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- User reference (nullable untuk guest cart)
    user_id UUID,  -- Reference ke auth_db.users.id
    
    -- Session ID untuk guest user
    session_id VARCHAR(255),  -- Session identifier untuk guest cart
    
    -- Coupon applied
    coupon_id UUID,  -- Reference ke coupons.id
    
    -- Amounts
    subtotal DECIMAL(15, 2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    shipping_cost DECIMAL(15, 2) NOT NULL DEFAULT 0,
    tax_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    
    -- Currency
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    
    -- Status
    status cart_status NOT NULL DEFAULT 'active',
    
    -- Additional info
    notes TEXT,
    
    -- Expiration (untuk cleanup cart lama)
    expires_at TIMESTAMPTZ,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_carts_amounts CHECK (
        subtotal >= 0 AND 
        discount_amount >= 0 AND 
        shipping_cost >= 0 AND 
        tax_amount >= 0 AND 
        total_amount >= 0
    ),
    CONSTRAINT chk_carts_user_or_session CHECK (
        user_id IS NOT NULL OR session_id IS NOT NULL
    )
);

-- Comments
COMMENT ON TABLE carts IS 'Shopping cart header untuk menyimpan keranjang belanja user';
COMMENT ON COLUMN carts.user_id IS 'Reference ke auth_db.users.id (nullable untuk guest cart)';
COMMENT ON COLUMN carts.session_id IS 'Session identifier untuk guest user cart';
COMMENT ON COLUMN carts.coupon_id IS 'Applied coupon reference';
COMMENT ON COLUMN carts.status IS 'Cart status: active, abandoned, converted, expired';
COMMENT ON COLUMN carts.expires_at IS 'Cart expiration time for cleanup';

-- Indexes
CREATE INDEX idx_carts_user_id ON carts(user_id) WHERE status = 'active';
CREATE INDEX idx_carts_session_id ON carts(session_id) WHERE status = 'active' AND user_id IS NULL;
CREATE INDEX idx_carts_status ON carts(status);
CREATE INDEX idx_carts_expires_at ON carts(expires_at) WHERE status = 'active';
CREATE INDEX idx_carts_created_at ON carts(created_at DESC);

-- Unique constraint: One active cart per user
CREATE UNIQUE INDEX uq_carts_user_active ON carts(user_id) WHERE status = 'active' AND user_id IS NOT NULL;
```

### 2. cart_items

Item dalam keranjang belanja.

```sql
CREATE TABLE cart_items (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key
    cart_id UUID NOT NULL,
    
    -- Product references (no FK constraint, cross-service reference)
    product_id UUID NOT NULL,    -- Reference ke product_db.products.id
    variant_id UUID,             -- Reference ke product_db.product_variants.id
    vendor_id UUID NOT NULL,     -- Reference ke vendor_db.vendor_stores.id
    
    -- Product info snapshot (untuk display tanpa lookup ke product service)
    product_name VARCHAR(255) NOT NULL,
    product_slug VARCHAR(255),
    variant_name VARCHAR(255),
    product_image VARCHAR(500),
    
    -- Quantity & Pricing
    quantity INTEGER NOT NULL DEFAULT 1,
    price DECIMAL(15, 2) NOT NULL,           -- Original price
    discount_price DECIMAL(15, 2),            -- Discounted price if any
    subtotal DECIMAL(15, 2) NOT NULL,         -- quantity * (discount_price OR price)
    
    -- Weight for shipping calculation
    weight DECIMAL(8, 2),  -- in grams
    
    -- Status
    is_available BOOLEAN NOT NULL DEFAULT TRUE,  -- Product still available?
    is_digital BOOLEAN NOT NULL DEFAULT FALSE,   -- Digital product?
    
    -- Additional info
    notes TEXT,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_cart_items_quantity CHECK (quantity > 0),
    CONSTRAINT chk_cart_items_price CHECK (price > 0),
    CONSTRAINT chk_cart_items_subtotal CHECK (subtotal >= 0),
    CONSTRAINT chk_cart_items_weight CHECK (weight IS NULL OR weight >= 0),
    CONSTRAINT uq_cart_items_product_variant UNIQUE (cart_id, product_id, variant_id)
);

-- Comments
COMMENT ON TABLE cart_items IS 'Item dalam keranjang belanja';
COMMENT ON COLUMN cart_items.product_id IS 'Reference ke product_db.products.id';
COMMENT ON COLUMN cart_items.variant_id IS 'Reference ke product_db.product_variants.id (optional)';
COMMENT ON COLUMN cart_items.vendor_id IS 'Reference ke vendor_db.vendor_stores.id';
COMMENT ON COLUMN cart_items.is_available IS 'Flag if product is still available for purchase';
COMMENT ON COLUMN cart_items.is_digital IS 'Flag for digital products (no shipping needed)';

-- Indexes
CREATE INDEX idx_cart_items_cart_id ON cart_items(cart_id);
CREATE INDEX idx_cart_items_product_id ON cart_items(product_id);
CREATE INDEX idx_cart_items_vendor_id ON cart_items(vendor_id);
```

### 3. orders

Order header dengan semua informasi pesanan.

```sql
-- Create enums for order
CREATE TYPE order_status AS ENUM (
    'pending',        -- Menunggu pembayaran
    'confirmed',      -- Pembayaran dikonfirmasi
    'processing',     -- Sedang diproses vendor
    'shipped',        -- Dalam pengiriman
    'delivered',      -- Sudah sampai
    'completed',      -- Transaksi selesai
    'cancelled',      -- Dibatalkan
    'refunded',       -- Direfund
    'failed'          -- Gagal
);

CREATE TYPE payment_status AS ENUM (
    'pending',        -- Menunggu pembayaran
    'paid',           -- Sudah dibayar
    'partial',        -- Partial payment
    'failed',         -- Pembayaran gagal
    'refunded',       -- Full refund
    'partial_refunded' -- Partial refund
);

CREATE TYPE fulfillment_status AS ENUM (
    'unfulfilled',    -- Belum diproses
    'partial',        -- Sebagian diproses
    'fulfilled'       -- Semua item sudah dikirim
);

-- Create orders table
CREATE TABLE orders (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- User reference (no FK constraint)
    user_id UUID NOT NULL,  -- Reference ke auth_db.users.id
    
    -- Order identification
    order_number VARCHAR(20) NOT NULL UNIQUE,  -- Human-readable order number (e.g., ORD-20250118-0001)
    
    -- Status
    status order_status NOT NULL DEFAULT 'pending',
    payment_status payment_status NOT NULL DEFAULT 'pending',
    fulfillment_status fulfillment_status NOT NULL DEFAULT 'unfulfilled',
    
    -- Shipping Address (snapshot)
    shipping_address JSONB NOT NULL,
    -- Example: {
    --   "recipient_name": "John Doe",
    --   "phone": "+6281234567890",
    --   "address_line1": "Jl. Sudirman No. 123",
    --   "address_line2": "Apt 5A",
    --   "city": "Jakarta Selatan",
    --   "state": "DKI Jakarta",
    --   "postal_code": "12345",
    --   "country": "Indonesia",
    --   "latitude": -6.2088,
    --   "longitude": 106.8456
    -- }
    
    -- Billing Address (snapshot)
    billing_address JSONB,
    
    -- Shipping info
    shipping_method VARCHAR(100),
    shipping_provider VARCHAR(100),
    shipping_service VARCHAR(100),
    tracking_number VARCHAR(100),
    tracking_url VARCHAR(500),
    estimated_delivery DATE,
    
    -- Amounts
    subtotal DECIMAL(15, 2) NOT NULL,
    discount_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    shipping_cost DECIMAL(15, 2) NOT NULL DEFAULT 0,
    tax_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    service_fee DECIMAL(15, 2) NOT NULL DEFAULT 0,
    total_amount DECIMAL(15, 2) NOT NULL,
    
    -- Currency
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    
    -- Coupon applied
    coupon_id UUID,
    coupon_code VARCHAR(50),
    
    -- Notes
    notes TEXT,              -- Customer notes
    internal_notes TEXT,     -- Internal notes (admin/vendor)
    
    -- Timestamps for status changes
    confirmed_at TIMESTAMPTZ,
    processed_at TIMESTAMPTZ,
    shipped_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    refunded_at TIMESTAMPTZ,
    
    -- Cancellation info
    cancelled_by UUID,           -- User who cancelled
    cancellation_reason TEXT,
    
    -- Source info
    source VARCHAR(50) NOT NULL DEFAULT 'web',  -- web, mobile, api
    ip_address VARCHAR(45),
    user_agent TEXT,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_orders_amounts CHECK (
        subtotal >= 0 AND 
        discount_amount >= 0 AND 
        shipping_cost >= 0 AND 
        tax_amount >= 0 AND 
        service_fee >= 0 AND 
        total_amount >= 0
    ),
    CONSTRAINT chk_orders_order_number CHECK (order_number ~ '^ORD-\d{8}-\d{4}$')
);

-- Comments
COMMENT ON TABLE orders IS 'Order header dengan semua informasi pesanan';
COMMENT ON COLUMN orders.order_number IS 'Human-readable order number format: ORD-YYYYMMDD-XXXX';
COMMENT ON COLUMN orders.user_id IS 'Reference ke auth_db.users.id';
COMMENT ON COLUMN orders.shipping_address IS 'Snapshot of shipping address at order time';
COMMENT ON COLUMN orders.billing_address IS 'Snapshot of billing address at order time (optional)';
COMMENT ON COLUMN orders.coupon_id IS 'Applied coupon reference';
COMMENT ON COLUMN orders.coupon_code IS 'Coupon code used (for historical record)';
COMMENT ON COLUMN orders.status IS 'Order status: pending, confirmed, processing, shipped, delivered, completed, cancelled, refunded, failed';
COMMENT ON COLUMN orders.payment_status IS 'Payment status: pending, paid, partial, failed, refunded, partial_refunded';
COMMENT ON COLUMN orders.fulfillment_status IS 'Fulfillment status: unfulfilled, partial, fulfilled';
COMMENT ON COLUMN orders.source IS 'Order source: web, mobile, api';

-- Indexes
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_order_number ON orders(order_number);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_payment_status ON orders(payment_status);
CREATE INDEX idx_orders_fulfillment_status ON orders(fulfillment_status);
CREATE INDEX idx_orders_created_at ON orders(created_at DESC);
CREATE INDEX idx_orders_user_status ON orders(user_id, status);
CREATE INDEX idx_orders_user_created ON orders(user_id, created_at DESC);
CREATE INDEX idx_orders_coupon_id ON orders(coupon_id) WHERE coupon_id IS NOT NULL;

-- Partial indexes for status queries
CREATE INDEX idx_orders_pending ON orders(created_at) WHERE status = 'pending';
CREATE INDEX idx_orders_confirmed ON orders(confirmed_at) WHERE status = 'confirmed';
CREATE INDEX idx_orders_processing ON orders(created_at) WHERE status = 'processing';
CREATE INDEX idx_orders_shipped ON orders(shipped_at) WHERE status = 'shipped';
```

### 4. order_items

Detail item dalam setiap order.

```sql
-- Create enum for item status
CREATE TYPE order_item_status AS ENUM (
    'pending',        -- Menunggu proses
    'confirmed',      -- Dikonfirmasi vendor
    'processing',     -- Sedang diproses
    'shipped',        -- Dalam pengiriman
    'delivered',      -- Sudah sampai
    'cancelled',      -- Dibatalkan
    'refunded',       -- Direfund
    'returned'        -- Dikembalikan
);

CREATE TABLE order_items (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Key
    order_id UUID NOT NULL,
    
    -- Product references (no FK constraint, cross-service reference)
    product_id UUID NOT NULL,    -- Reference ke product_db.products.id
    variant_id UUID,             -- Reference ke product_db.product_variants.id
    vendor_id UUID NOT NULL,     -- Reference ke vendor_db.vendor_stores.id
    
    -- Product snapshot (untuk historical record)
    product_name VARCHAR(255) NOT NULL,
    product_slug VARCHAR(255),
    variant_name VARCHAR(255),
    product_image VARCHAR(500),
    sku VARCHAR(100),
    
    -- Quantity & Pricing
    quantity INTEGER NOT NULL,
    price DECIMAL(15, 2) NOT NULL,           -- Price per unit at order time
    discount_price DECIMAL(15, 2),            -- Discounted price if any
    subtotal DECIMAL(15, 2) NOT NULL,         -- quantity * (discount_price OR price)
    
    -- Weight for shipping
    weight DECIMAL(8, 2),  -- Weight per unit in grams
    total_weight DECIMAL(10, 2),  -- Total weight (quantity * weight)
    
    -- Status
    status order_item_status NOT NULL DEFAULT 'pending',
    
    -- Digital product
    is_digital BOOLEAN NOT NULL DEFAULT FALSE,
    download_url VARCHAR(500),
    download_expiry TIMESTAMPTZ,
    download_count INTEGER NOT NULL DEFAULT 0,
    max_downloads INTEGER DEFAULT 5,
    
    -- Fulfillment tracking
    fulfilled_quantity INTEGER NOT NULL DEFAULT 0,
    fulfilled_at TIMESTAMPTZ,
    
    -- Shipping tracking (for partial shipment)
    tracking_number VARCHAR(100),
    tracking_url VARCHAR(500),
    shipped_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    
    -- Vendor earnings
    vendor_amount DECIMAL(15, 2),  -- Amount to be credited to vendor
    
    -- Refund info
    refund_quantity INTEGER NOT NULL DEFAULT 0,
    refund_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_order_items_quantity CHECK (quantity > 0),
    CONSTRAINT chk_order_items_price CHECK (price > 0),
    CONSTRAINT chk_order_items_subtotal CHECK (subtotal >= 0),
    CONSTRAINT chk_order_items_fulfilled CHECK (fulfilled_quantity >= 0 AND fulfilled_quantity <= quantity),
    CONSTRAINT chk_order_items_refund CHECK (refund_quantity >= 0 AND refund_quantity <= quantity)
);

-- Comments
COMMENT ON TABLE order_items IS 'Detail item dalam setiap order';
COMMENT ON COLUMN order_items.order_id IS 'Reference ke orders.id';
COMMENT ON COLUMN order_items.product_id IS 'Reference ke product_db.products.id';
COMMENT ON COLUMN order_items.variant_id IS 'Reference ke product_db.product_variants.id (optional)';
COMMENT ON COLUMN order_items.vendor_id IS 'Reference ke vendor_db.vendor_stores.id';
COMMENT ON COLUMN order_items.sku IS 'Stock Keeping Unit for inventory tracking';
COMMENT ON COLUMN order_items.is_digital IS 'Flag for digital products';
COMMENT ON COLUMN order_items.vendor_amount IS 'Amount to be credited to vendor after fees deduction';
COMMENT ON COLUMN order_items.fulfilled_quantity IS 'Number of items fulfilled/shipped';

-- Indexes
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);
CREATE INDEX idx_order_items_variant_id ON order_items(variant_id);
CREATE INDEX idx_order_items_vendor_id ON order_items(vendor_id);
CREATE INDEX idx_order_items_status ON order_items(status);
CREATE INDEX idx_order_items_vendor_status ON order_items(vendor_id, status);
```

### 5. order_status_history

History perubahan status order.

```sql
CREATE TABLE order_status_history (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Keys
    order_id UUID NOT NULL,
    order_item_id UUID,  -- Optional, for item-level status change
    
    -- Status change
    status_from order_status,
    status_to order_status NOT NULL,
    
    -- Payment status change
    payment_status_from payment_status,
    payment_status_to payment_status,
    
    -- Fulfillment status change
    fulfillment_status_from fulfillment_status,
    fulfillment_status_to fulfillment_status,
    
    -- Item status change (if applicable)
    item_status_from order_item_status,
    item_status_to order_item_status,
    
    -- Change metadata
    reason TEXT,
    notes TEXT,
    
    -- Actor
    changed_by UUID,          -- User who made the change
    changed_by_type VARCHAR(50) NOT NULL DEFAULT 'system',  -- system, customer, vendor, admin
    changed_by_name VARCHAR(255),  -- Name for display
    
    -- Additional data
    metadata JSONB DEFAULT '{}',
    
    -- Timestamp
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Comments
COMMENT ON TABLE order_status_history IS 'History perubahan status order';
COMMENT ON COLUMN order_status_history.order_id IS 'Reference ke orders.id';
COMMENT ON COLUMN order_status_history.order_item_id IS 'Reference ke order_items.id (optional for item-level changes)';
COMMENT ON COLUMN order_status_history.status_from IS 'Previous order status';
COMMENT ON COLUMN order_status_history.status_to IS 'New order status';
COMMENT ON COLUMN order_status_history.changed_by IS 'UUID of user who made the change';
COMMENT ON COLUMN order_status_history.changed_by_type IS 'Type of actor: system, customer, vendor, admin';
COMMENT ON COLUMN order_status_history.metadata IS 'Additional data about the status change';

-- Indexes
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);
CREATE INDEX idx_order_status_history_order_item_id ON order_status_history(order_item_id) WHERE order_item_id IS NOT NULL;
CREATE INDEX idx_order_status_history_created_at ON order_status_history(created_at DESC);
CREATE INDEX idx_order_status_history_status_to ON order_status_history(status_to);
```

### 6. payments

Data pembayaran order.

```sql
-- Create enum for payment status
CREATE TYPE payment_type AS ENUM (
    'payment',        -- Pembayaran order
    'refund',         -- Refund
    'partial_refund', -- Partial refund
    'chargeback'      -- Chargeback
);

CREATE TABLE payments (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Foreign Keys
    order_id UUID NOT NULL,
    
    -- Payment identification
    payment_number VARCHAR(30) NOT NULL UNIQUE,  -- Human-readable payment number
    reference_number VARCHAR(100),               -- External reference from payment gateway
    
    -- Payment method
    payment_method_id UUID NOT NULL,  -- Reference ke payment_methods.id
    payment_method_code VARCHAR(50) NOT NULL,  -- Code snapshot (va, qris, etc.)
    payment_method_name VARCHAR(100) NOT NULL,  -- Name snapshot
    
    -- Payment provider
    provider VARCHAR(50) NOT NULL,  -- midtrans, xendit, doku, manual
    provider_payment_id VARCHAR(255),  -- ID from payment provider
    provider_response JSONB,  -- Full response from provider
    
    -- Amount
    type payment_type NOT NULL DEFAULT 'payment',
    amount DECIMAL(15, 2) NOT NULL,
    fee DECIMAL(15, 2) NOT NULL DEFAULT 0,
    net_amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    
    -- Status
    status payment_status NOT NULL DEFAULT 'pending',
    
    -- Payment details (based on method)
    payment_details JSONB DEFAULT '{}',
    -- Example for VA:
    -- {
    --   "va_number": "8810123456789012",
    --   "bank": "BCA",
    --   "expiration_time": "2025-01-19T00:00:00Z"
    -- }
    -- Example for QRIS:
    -- {
    --   "qr_string": "000201010211265...",
    --   "qr_url": "https://api.xendit.co/qris/xxx",
    --   "expiration_time": "2025-01-18T12:00:00Z"
    -- }
    
    -- Timestamps
    paid_at TIMESTAMPTZ,
    expired_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    refunded_at TIMESTAMPTZ,
    
    -- Verification
    verified_at TIMESTAMPTZ,
    verified_by UUID,
    
    -- Notes
    notes TEXT,
    failure_reason TEXT,
    failure_code VARCHAR(50),
    
    -- Callback data
    callback_received_at TIMESTAMPTZ,
    callback_data JSONB,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_payments_amount CHECK (amount > 0),
    CONSTRAINT chk_payments_net_amount CHECK (net_amount >= 0),
    CONSTRAINT chk_payments_payment_number CHECK (payment_number ~ '^PAY-\d{8}-\d{4}$')
);

-- Comments
COMMENT ON TABLE payments IS 'Data pembayaran order';
COMMENT ON COLUMN payments.payment_number IS 'Human-readable payment number format: PAY-YYYYMMDD-XXXX';
COMMENT ON COLUMN payments.reference_number IS 'External reference from payment gateway';
COMMENT ON COLUMN payments.order_id IS 'Reference ke orders.id';
COMMENT ON COLUMN payments.payment_method_id IS 'Reference ke payment_methods.id';
COMMENT ON COLUMN payments.provider IS 'Payment gateway provider: midtrans, xendit, doku, manual';
COMMENT ON COLUMN payments.type IS 'Payment type: payment, refund, partial_refund, chargeback';
COMMENT ON COLUMN payments.payment_details IS 'JSON details specific to payment method (VA number, QR string, etc.)';
COMMENT ON COLUMN payments.provider_response IS 'Full response from payment provider for debugging';
COMMENT ON COLUMN payments.callback_data IS 'Callback/webhook data from payment provider';

-- Indexes
CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_payment_number ON payments(payment_number);
CREATE INDEX idx_payments_reference_number ON payments(reference_number) WHERE reference_number IS NOT NULL;
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_provider ON payments(provider);
CREATE INDEX idx_payments_paid_at ON payments(paid_at DESC) WHERE paid_at IS NOT NULL;
CREATE INDEX idx_payments_expired_at ON payments(expired_at) WHERE status = 'pending';
CREATE INDEX idx_payments_provider_payment_id ON payments(provider_payment_id) WHERE provider_payment_id IS NOT NULL;
```

### 7. payment_methods

Metode pembayaran yang tersedia.

```sql
-- Create enum for payment method type
CREATE TYPE payment_method_type AS ENUM (
    'bank_transfer',   -- Transfer bank (VA)
    'e_wallet',        -- E-wallet (OVO, GoPay, DANA)
    'qris',            -- QRIS
    'credit_card',     -- Kartu kredit
    'debit_card',      -- Kartu debit
    'virtual_account', -- Virtual account
    'store_payment',   -- Pembayaran di toko (Alfamart, Indomaret)
    'paylater',        -- Paylater (Kredivo, Akulaku)
    'cod',             -- Cash on delivery
    'manual'           -- Manual transfer (konfirmasi manual)
);

CREATE TABLE payment_methods (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Identification
    code VARCHAR(50) NOT NULL UNIQUE,  -- bca_va, mandiri_va, ovo, gopay, qris, etc.
    name VARCHAR(100) NOT NULL,        -- BCA Virtual Account, OVO, QRIS, etc.
    
    -- Type
    type payment_method_type NOT NULL,
    
    -- Provider
    provider VARCHAR(50) NOT NULL,  -- midtrans, xendit, doku, internal
    
    -- Fee structure
    fee_type VARCHAR(20) NOT NULL DEFAULT 'percentage',  -- percentage, fixed, mixed
    fee_percentage DECIMAL(5, 2) NOT NULL DEFAULT 0,     -- 1.5 means 1.5%
    fee_fixed DECIMAL(15, 2) NOT NULL DEFAULT 0,         -- Fixed fee amount
    
    -- Amount limits
    min_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    max_amount DECIMAL(15, 2),  -- NULL means no limit
    
    -- Configuration
    config JSONB DEFAULT '{}',
    -- Example for VA:
    -- {
    --   "bank_code": "014",
    --   "bank_name": "BCA",
    --   "va_prefix": "8810",
    --   "expiration_hours": 24
    -- }
    
    -- Display
    icon_url VARCHAR(500),
    description TEXT,
    instructions TEXT,  -- Payment instructions
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Sorting
    sort_order INTEGER NOT NULL DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_payment_methods_fee CHECK (
        (fee_type = 'percentage' AND fee_percentage >= 0) OR
        (fee_type = 'fixed' AND fee_fixed >= 0) OR
        (fee_type = 'mixed' AND fee_percentage >= 0 AND fee_fixed >= 0)
    ),
    CONSTRAINT chk_payment_methods_amount CHECK (
        min_amount >= 0 AND (max_amount IS NULL OR max_amount >= min_amount)
    )
);

-- Comments
COMMENT ON TABLE payment_methods IS 'Metode pembayaran yang tersedia';
COMMENT ON COLUMN payment_methods.code IS 'Unique code for payment method: bca_va, mandiri_va, ovo, gopay, qris';
COMMENT ON COLUMN payment_methods.type IS 'Payment method type: bank_transfer, e_wallet, qris, credit_card, etc.';
COMMENT ON COLUMN payment_methods.provider IS 'Payment gateway provider: midtrans, xendit, doku';
COMMENT ON COLUMN payment_methods.fee_type IS 'Fee calculation type: percentage, fixed, mixed';
COMMENT ON COLUMN payment_methods.config IS 'JSON configuration for payment method';
COMMENT ON COLUMN payment_methods.instructions IS 'Payment instructions shown to customer';

-- Indexes
CREATE INDEX idx_payment_methods_code ON payment_methods(code);
CREATE INDEX idx_payment_methods_type ON payment_methods(type);
CREATE INDEX idx_payment_methods_provider ON payment_methods(provider);
CREATE INDEX idx_payment_methods_active ON payment_methods(is_active, sort_order) WHERE is_active = TRUE;
```

### 8. transactions

Transaksi keuangan vendor (saldo, earning).

```sql
-- Create enum for transaction type
CREATE TYPE transaction_type AS ENUM (
    'earning',        -- Pendapatan dari order
    'withdrawal',     -- Penarikan dana
    'refund',         -- Refund ke customer
    'adjustment',     -- Penyesuaian manual
    'fee',            -- Potongan fee
    'bonus',          -- Bonus/promo
    'penalty'         -- Penalty/denda
);

-- Create enum for transaction status
CREATE TYPE transaction_status AS ENUM (
    'pending',        -- Menunggu proses
    'processing',     -- Sedang diproses
    'completed',      -- Selesai
    'failed',         -- Gagal
    'cancelled'       -- Dibatalkan
);

CREATE TABLE transactions (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Vendor reference (no FK constraint)
    vendor_id UUID NOT NULL,  -- Reference ke vendor_db.vendor_stores.id
    
    -- Source reference
    order_id UUID,            -- Reference ke orders.id
    order_item_id UUID,       -- Reference ke order_items.id
    withdrawal_id UUID,       -- Reference ke withdrawals.id
    
    -- Transaction identification
    transaction_number VARCHAR(30) NOT NULL UNIQUE,  -- Human-readable transaction number
    
    -- Type
    type transaction_type NOT NULL,
    
    -- Amount
    amount DECIMAL(15, 2) NOT NULL,  -- Positive for credit, negative for debit
    balance_before DECIMAL(15, 2) NOT NULL,
    balance_after DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    
    -- Status
    status transaction_status NOT NULL DEFAULT 'completed',
    
    -- Description
    description TEXT NOT NULL,
    
    -- Additional metadata
    metadata JSONB DEFAULT '{}',
    -- Example for earning:
    -- {
    --   "order_number": "ORD-20250118-0001",
    --   "product_name": "iPhone 15 Pro",
    --   "quantity": 1,
    --   "fee_percentage": 5,
    --   "fee_amount": 500000
    -- }
    
    -- For scheduled transactions
    scheduled_at TIMESTAMPTZ,
    processed_at TIMESTAMPTZ,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_transactions_balance CHECK (
        balance_after = balance_before + amount
    ),
    CONSTRAINT chk_transactions_number CHECK (transaction_number ~ '^TRX-\d{8}-\d{4}$')
);

-- Comments
COMMENT ON TABLE transactions IS 'Transaksi keuangan vendor (saldo, earning)';
COMMENT ON COLUMN transactions.transaction_number IS 'Human-readable transaction number format: TRX-YYYYMMDD-XXXX';
COMMENT ON COLUMN transactions.vendor_id IS 'Reference ke vendor_db.vendor_stores.id';
COMMENT ON COLUMN transactions.order_id IS 'Reference ke orders.id (for earning/refund)';
COMMENT ON COLUMN transactions.order_item_id IS 'Reference ke order_items.id (for item-level earning)';
COMMENT ON COLUMN transactions.withdrawal_id IS 'Reference ke withdrawals.id (for withdrawal)';
COMMENT ON COLUMN transactions.type IS 'Transaction type: earning, withdrawal, refund, adjustment, fee, bonus, penalty';
COMMENT ON COLUMN transactions.amount IS 'Positive for credit (earning), negative for debit (withdrawal)';
COMMENT ON COLUMN transactions.balance_before IS 'Vendor balance before this transaction';
COMMENT ON COLUMN transactions.balance_after IS 'Vendor balance after this transaction';
COMMENT ON COLUMN transactions.metadata IS 'Additional transaction details';

-- Indexes
CREATE INDEX idx_transactions_vendor_id ON transactions(vendor_id);
CREATE INDEX idx_transactions_order_id ON transactions(order_id) WHERE order_id IS NOT NULL;
CREATE INDEX idx_transactions_order_item_id ON transactions(order_item_id) WHERE order_item_id IS NOT NULL;
CREATE INDEX idx_transactions_withdrawal_id ON transactions(withdrawal_id) WHERE withdrawal_id IS NOT NULL;
CREATE INDEX idx_transactions_transaction_number ON transactions(transaction_number);
CREATE INDEX idx_transactions_type ON transactions(type);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);
CREATE INDEX idx_transactions_vendor_created ON transactions(vendor_id, created_at DESC);
CREATE INDEX idx_transactions_vendor_type ON transactions(vendor_id, type);
```

### 9. withdrawals

Penarikan dana vendor.

```sql
-- Create enum for withdrawal status
CREATE TYPE withdrawal_status AS ENUM (
    'pending',        -- Menunggu verifikasi
    'approved',       -- Disetujui, menunggu proses
    'processing',     -- Sedang diproses transfer
    'completed',      -- Selesai, dana dikirim
    'failed',         -- Gagal transfer
    'cancelled',      -- Dibatalkan
    'rejected'        -- Ditolak
);

CREATE TABLE withdrawals (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Vendor reference (no FK constraint)
    vendor_id UUID NOT NULL,  -- Reference ke vendor_db.vendor_stores.id
    
    -- Bank account reference (no FK constraint)
    bank_account_id UUID,     -- Reference ke vendor_db.vendor_bank_accounts.id
    
    -- Withdrawal identification
    withdrawal_number VARCHAR(20) NOT NULL UNIQUE,  -- Human-readable withdrawal number
    
    -- Amount
    requested_amount DECIMAL(15, 2) NOT NULL,  -- Amount requested by vendor
    fee DECIMAL(15, 2) NOT NULL DEFAULT 0,     -- Withdrawal fee
    net_amount DECIMAL(15, 2) NOT NULL,        -- Amount transferred
    
    -- Currency
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    
    -- Status
    status withdrawal_status NOT NULL DEFAULT 'pending',
    
    -- Bank info snapshot (for historical record)
    bank_name VARCHAR(100) NOT NULL,
    bank_code VARCHAR(10),
    account_number VARCHAR(50) NOT NULL,
    account_holder VARCHAR(255) NOT NULL,
    
    -- Processing info
    transfer_reference VARCHAR(255),  -- Reference from bank transfer
    transfer_receipt VARCHAR(500),    -- Receipt URL/image
    
    -- Approval
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    
    -- Processing
    processed_by UUID,
    processed_at TIMESTAMPTZ,
    
    -- Completion
    completed_at TIMESTAMPTZ,
    
    -- Failure info
    failed_at TIMESTAMPTZ,
    failure_reason TEXT,
    failure_code VARCHAR(50),
    
    -- Rejection info
    rejected_by UUID,
    rejected_at TIMESTAMPTZ,
    rejection_reason TEXT,
    
    -- Notes
    notes TEXT,
    internal_notes TEXT,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_withdrawals_amount CHECK (requested_amount > 0 AND net_amount >= 0),
    CONSTRAINT chk_withdrawals_fee CHECK (fee >= 0),
    CONSTRAINT chk_withdrawals_number CHECK (withdrawal_number ~ '^WDR-\d{8}-\d{4}$')
);

-- Comments
COMMENT ON TABLE withdrawals IS 'Penarikan dana vendor';
COMMENT ON COLUMN withdrawals.withdrawal_number IS 'Human-readable withdrawal number format: WDR-YYYYMMDD-XXXX';
COMMENT ON COLUMN withdrawals.vendor_id IS 'Reference ke vendor_db.vendor_stores.id';
COMMENT ON COLUMN withdrawals.bank_account_id IS 'Reference ke vendor_db.vendor_bank_accounts.id';
COMMENT ON COLUMN withdrawals.requested_amount IS 'Amount requested by vendor for withdrawal';
COMMENT ON COLUMN withdrawals.fee IS 'Withdrawal processing fee';
COMMENT ON COLUMN withdrawals.net_amount IS 'Net amount transferred (requested - fee)';
COMMENT ON COLUMN withdrawals.status IS 'Withdrawal status: pending, approved, processing, completed, failed, cancelled, rejected';
COMMENT ON COLUMN withdrawals.bank_name IS 'Bank name snapshot at withdrawal time';
COMMENT ON COLUMN withdrawals.account_number IS 'Account number snapshot at withdrawal time';

-- Indexes
CREATE INDEX idx_withdrawals_vendor_id ON withdrawals(vendor_id);
CREATE INDEX idx_withdrawals_withdrawal_number ON withdrawals(withdrawal_number);
CREATE INDEX idx_withdrawals_bank_account_id ON withdrawals(bank_account_id) WHERE bank_account_id IS NOT NULL;
CREATE INDEX idx_withdrawals_status ON withdrawals(status);
CREATE INDEX idx_withdrawals_created_at ON withdrawals(created_at DESC);
CREATE INDEX idx_withdrawals_vendor_status ON withdrawals(vendor_id, status);
CREATE INDEX idx_withdrawals_pending ON withdrawals(created_at) WHERE status = 'pending';
```

### 10. coupons

Master data kupon diskon.

```sql
-- Create enum for coupon type
CREATE TYPE coupon_type AS ENUM (
    'percentage',     -- Diskon persentase
    'fixed',          -- Diskon nominal tetap
    'shipping',       -- Gratis ongkir
    'bogo'            -- Buy one get one
);

-- Create enum for coupon applicability
CREATE TYPE coupon_applicability AS ENUM (
    'all',            -- Semua produk
    'specific_products', -- Produk tertentu
    'specific_categories', -- Kategori tertentu
    'specific_vendors',   -- Vendor tertentu
    'first_purchase'      -- Pembelian pertama
);

CREATE TABLE coupons (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Identification
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Type
    type coupon_type NOT NULL,
    
    -- Value
    value DECIMAL(15, 2) NOT NULL,  -- Percentage (e.g., 10 for 10%) or fixed amount
    
    -- Limits
    min_order_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
    max_discount DECIMAL(15, 2),     -- Maximum discount for percentage type
    min_quantity INTEGER NOT NULL DEFAULT 1,  -- Minimum quantity
    
    -- Applicability
    applicability coupon_applicability NOT NULL DEFAULT 'all',
    applicable_ids UUID[],  -- Array of product/category/vendor IDs
    
    -- Usage limits
    usage_limit INTEGER,        -- Total usage limit (NULL = unlimited)
    usage_per_user INTEGER NOT NULL DEFAULT 1,  -- Limit per user
    used_count INTEGER NOT NULL DEFAULT 0,      -- Current usage count
    
    -- Validity period
    valid_from TIMESTAMPTZ NOT NULL,
    valid_until TIMESTAMPTZ NOT NULL,
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Creator
    created_by UUID,  -- Admin who created
    vendor_id UUID,   -- If vendor-specific coupon
    
    -- Additional config
    config JSONB DEFAULT '{}',
    -- {
    --   "exclude_sale_items": true,
    --   "stackable": false,
    --   "first_purchase_only": false,
    --   "new_users_only": false
    -- }
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_coupons_code CHECK (code ~ '^[A-Z0-9_-]+$'),
    CONSTRAINT chk_coupons_value CHECK (
        (type = 'percentage' AND value > 0 AND value <= 100) OR
        (type IN ('fixed', 'shipping') AND value >= 0) OR
        (type = 'bogo')
    ),
    CONSTRAINT chk_coupons_validity CHECK (valid_until > valid_from)
);

-- Comments
COMMENT ON TABLE coupons IS 'Master data kupon diskon';
COMMENT ON COLUMN coupons.code IS 'Unique coupon code (uppercase letters, numbers, underscore, dash)';
COMMENT ON COLUMN coupons.type IS 'Coupon type: percentage, fixed, shipping, bogo';
COMMENT ON COLUMN coupons.value IS 'Discount value: percentage (1-100) or fixed amount in IDR';
COMMENT ON COLUMN coupons.max_discount IS 'Maximum discount amount for percentage type';
COMMENT ON COLUMN coupons.applicability IS 'Coupon applicability: all, specific_products, specific_categories, specific_vendors, first_purchase';
COMMENT ON COLUMN coupons.applicable_ids IS 'Array of applicable product/category/vendor IDs';
COMMENT ON COLUMN coupons.usage_limit IS 'Total usage limit (NULL = unlimited)';
COMMENT ON COLUMN coupons.usage_per_user IS 'Usage limit per user';
COMMENT ON COLUMN coupons.vendor_id IS 'Vendor ID for vendor-specific coupons';

-- Indexes
CREATE INDEX idx_coupons_code ON coupons(code) WHERE deleted_at IS NULL;
CREATE INDEX idx_coupons_type ON coupons(type);
CREATE INDEX idx_coupons_applicability ON coupons(applicability);
CREATE INDEX idx_coupons_validity ON coupons(valid_from, valid_until) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE INDEX idx_coupons_vendor_id ON coupons(vendor_id) WHERE vendor_id IS NOT NULL;
CREATE INDEX idx_coupons_active ON coupons(is_active) WHERE is_active = TRUE AND deleted_at IS NULL;
CREATE UNIQUE INDEX uq_coupons_code ON coupons(code) WHERE deleted_at IS NULL;
```

### 11. coupon_usages

Log penggunaan kupon oleh user.

```sql
CREATE TABLE coupon_usages (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Coupon reference
    coupon_id UUID NOT NULL,
    
    -- Order reference
    order_id UUID NOT NULL,
    
    -- User reference (no FK constraint)
    user_id UUID NOT NULL,  -- Reference ke auth_db.users.id
    
    -- Discount applied
    discount_amount DECIMAL(15, 2) NOT NULL,
    discount_type coupon_type NOT NULL,
    discount_value DECIMAL(15, 2) NOT NULL,
    
    -- Order amount for reference
    order_amount DECIMAL(15, 2) NOT NULL,
    
    -- Status
    is_valid BOOLEAN NOT NULL DEFAULT TRUE,
    invalidated_at TIMESTAMPTZ,
    invalidation_reason TEXT,
    
    -- Timestamp
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_coupon_usages_order UNIQUE (order_id, coupon_id)
);

-- Comments
COMMENT ON TABLE coupon_usages IS 'Log penggunaan kupon oleh user';
COMMENT ON COLUMN coupon_usages.coupon_id IS 'Reference ke coupons.id';
COMMENT ON COLUMN coupon_usages.order_id IS 'Reference ke orders.id';
COMMENT ON COLUMN coupon_usages.user_id IS 'Reference ke auth_db.users.id';
COMMENT ON COLUMN coupon_usages.discount_amount IS 'Actual discount amount applied to order';
COMMENT ON COLUMN coupon_usages.discount_type IS 'Type of discount applied';
COMMENT ON COLUMN coupon_usages.discount_value IS 'Original coupon value';
COMMENT ON COLUMN coupon_usages.is_valid IS 'Whether this usage is still valid (false if order cancelled)';

-- Indexes
CREATE INDEX idx_coupon_usages_coupon_id ON coupon_usages(coupon_id);
CREATE INDEX idx_coupon_usages_order_id ON coupon_usages(order_id);
CREATE INDEX idx_coupon_usages_user_id ON coupon_usages(user_id);
CREATE INDEX idx_coupon_usages_created_at ON coupon_usages(created_at DESC);
CREATE INDEX idx_coupon_usages_coupon_user ON coupon_usages(coupon_id, user_id);
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
CREATE TRIGGER trigger_carts_updated_at
    BEFORE UPDATE ON carts
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_cart_items_updated_at
    BEFORE UPDATE ON cart_items
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_orders_updated_at
    BEFORE UPDATE ON orders
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_order_items_updated_at
    BEFORE UPDATE ON order_items
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_payments_updated_at
    BEFORE UPDATE ON payments
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_payment_methods_updated_at
    BEFORE UPDATE ON payment_methods
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_transactions_updated_at
    BEFORE UPDATE ON transactions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_withdrawals_updated_at
    BEFORE UPDATE ON withdrawals
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_coupons_updated_at
    BEFORE UPDATE ON coupons
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Order Number Generation

```sql
-- Function to generate sequential order number
CREATE OR REPLACE FUNCTION generate_order_number()
RETURNS VARCHAR(20) AS $$
DECLARE
    v_date VARCHAR(8) := TO_CHAR(NOW(), 'YYYYMMDD');
    v_sequence INTEGER;
    v_order_number VARCHAR(20);
BEGIN
    -- Get next sequence for today
    SELECT COALESCE(MAX(CAST(RIGHT(order_number, 4) AS INTEGER)), 0) + 1
    INTO v_sequence
    FROM orders
    WHERE order_number LIKE 'ORD-' || v_date || '-%';
    
    -- Format: ORD-YYYYMMDD-XXXX
    v_order_number := 'ORD-' || v_date || '-' || LPAD(v_sequence::TEXT, 4, '0');
    
    RETURN v_order_number;
END;
$$ LANGUAGE plpgsql;

-- Trigger to auto-generate order number
CREATE OR REPLACE FUNCTION set_order_number()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.order_number IS NULL OR NEW.order_number = '' THEN
        NEW.order_number := generate_order_number();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_orders_set_order_number
    BEFORE INSERT ON orders
    FOR EACH ROW
    EXECUTE FUNCTION set_order_number();
```

### 3. Payment Number Generation

```sql
-- Function to generate payment number
CREATE OR REPLACE FUNCTION generate_payment_number()
RETURNS VARCHAR(30) AS $$
DECLARE
    v_date VARCHAR(8) := TO_CHAR(NOW(), 'YYYYMMDD');
    v_sequence INTEGER;
    v_payment_number VARCHAR(30);
BEGIN
    SELECT COALESCE(MAX(CAST(RIGHT(payment_number, 4) AS INTEGER)), 0) + 1
    INTO v_sequence
    FROM payments
    WHERE payment_number LIKE 'PAY-' || v_date || '-%';
    
    v_payment_number := 'PAY-' || v_date || '-' || LPAD(v_sequence::TEXT, 4, '0');
    
    RETURN v_payment_number;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION set_payment_number()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.payment_number IS NULL OR NEW.payment_number = '' THEN
        NEW.payment_number := generate_payment_number();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_payments_set_payment_number
    BEFORE INSERT ON payments
    FOR EACH ROW
    EXECUTE FUNCTION set_payment_number();
```

### 4. Transaction Number Generation

```sql
-- Function to generate transaction number
CREATE OR REPLACE FUNCTION generate_transaction_number()
RETURNS VARCHAR(30) AS $$
DECLARE
    v_date VARCHAR(8) := TO_CHAR(NOW(), 'YYYYMMDD');
    v_sequence INTEGER;
    v_transaction_number VARCHAR(30);
BEGIN
    SELECT COALESCE(MAX(CAST(RIGHT(transaction_number, 4) AS INTEGER)), 0) + 1
    INTO v_sequence
    FROM transactions
    WHERE transaction_number LIKE 'TRX-' || v_date || '-%';
    
    v_transaction_number := 'TRX-' || v_date || '-' || LPAD(v_sequence::TEXT, 4, '0');
    
    RETURN v_transaction_number;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION set_transaction_number()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.transaction_number IS NULL OR NEW.transaction_number = '' THEN
        NEW.transaction_number := generate_transaction_number();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_transactions_set_transaction_number
    BEFORE INSERT ON transactions
    FOR EACH ROW
    EXECUTE FUNCTION set_transaction_number();
```

### 5. Withdrawal Number Generation

```sql
-- Function to generate withdrawal number
CREATE OR REPLACE FUNCTION generate_withdrawal_number()
RETURNS VARCHAR(20) AS $$
DECLARE
    v_date VARCHAR(8) := TO_CHAR(NOW(), 'YYYYMMDD');
    v_sequence INTEGER;
    v_withdrawal_number VARCHAR(20);
BEGIN
    SELECT COALESCE(MAX(CAST(RIGHT(withdrawal_number, 4) AS INTEGER)), 0) + 1
    INTO v_sequence
    FROM withdrawals
    WHERE withdrawal_number LIKE 'WDR-' || v_date || '-%';
    
    v_withdrawal_number := 'WDR-' || v_date || '-' || LPAD(v_sequence::TEXT, 4, '0');
    
    RETURN v_withdrawal_number;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION set_withdrawal_number()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.withdrawal_number IS NULL OR NEW.withdrawal_number = '' THEN
        NEW.withdrawal_number := generate_withdrawal_number();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_withdrawals_set_withdrawal_number
    BEFORE INSERT ON withdrawals
    FOR EACH ROW
    EXECUTE FUNCTION set_withdrawal_number();
```

### 6. Auto-create Order Status History

```sql
-- Trigger to auto-create status history on order status change
CREATE OR REPLACE FUNCTION create_order_status_history()
RETURNS TRIGGER AS $$
BEGIN
    -- Insert history if status changed
    IF NEW.status IS DISTINCT FROM OLD.status OR
       NEW.payment_status IS DISTINCT FROM OLD.payment_status OR
       NEW.fulfillment_status IS DISTINCT FROM OLD.fulfillment_status THEN
        
        INSERT INTO order_status_history (
            order_id,
            status_from,
            status_to,
            payment_status_from,
            payment_status_to,
            fulfillment_status_from,
            fulfillment_status_to,
            changed_by_type
        ) VALUES (
            NEW.id,
            OLD.status,
            NEW.status,
            OLD.payment_status,
            NEW.payment_status,
            OLD.fulfillment_status,
            NEW.fulfillment_status,
            'system'
        );
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_orders_status_history
    AFTER UPDATE ON orders
    FOR EACH ROW
    EXECUTE FUNCTION create_order_status_history();
```

### 7. Update Coupon Usage Count

```sql
-- Trigger to increment coupon usage count
CREATE OR REPLACE FUNCTION update_coupon_usage_count()
RETURNS TRIGGER AS $$
BEGIN
    -- Increment usage count
    UPDATE coupons
    SET used_count = used_count + 1,
        updated_at = NOW()
    WHERE id = NEW.coupon_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_coupon_usages_update_count
    AFTER INSERT ON coupon_usages
    FOR EACH ROW
    EXECUTE FUNCTION update_coupon_usage_count();

-- Trigger to decrement coupon usage count on invalidation
CREATE OR REPLACE FUNCTION decrement_coupon_usage_count()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_valid = FALSE AND OLD.is_valid = TRUE THEN
        UPDATE coupons
        SET used_count = GREATEST(used_count - 1, 0),
            updated_at = NOW()
        WHERE id = NEW.coupon_id;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_coupon_usages_decrement_count
    AFTER UPDATE ON coupon_usages
    FOR EACH ROW
    EXECUTE FUNCTION decrement_coupon_usage_count();
```

### 8. Calculate Cart Totals

```sql
-- Function to recalculate cart totals
CREATE OR REPLACE FUNCTION calculate_cart_totals(p_cart_id UUID)
RETURNS void AS $$
DECLARE
    v_subtotal DECIMAL(15, 2);
    v_discount DECIMAL(15, 2) := 0;
    v_total DECIMAL(15, 2);
    v_coupon_type coupon_type;
    v_coupon_value DECIMAL(15, 2);
    v_max_discount DECIMAL(15, 2);
BEGIN
    -- Calculate subtotal from cart items
    SELECT COALESCE(SUM(subtotal), 0)
    INTO v_subtotal
    FROM cart_items
    WHERE cart_id = p_cart_id;
    
    -- Get coupon discount if applied
    SELECT c.type, c.value, c.max_discount
    INTO v_coupon_type, v_coupon_value, v_max_discount
    FROM carts ca
    JOIN coupons c ON ca.coupon_id = c.id
    WHERE ca.id = p_cart_id;
    
    IF v_coupon_type IS NOT NULL THEN
        IF v_coupon_type = 'percentage' THEN
            v_discount := v_subtotal * v_coupon_value / 100;
            IF v_max_discount IS NOT NULL THEN
                v_discount := LEAST(v_discount, v_max_discount);
            END IF;
        ELSIF v_coupon_type = 'fixed' THEN
            v_discount := LEAST(v_coupon_value, v_subtotal);
        END IF;
    END IF;
    
    v_total := v_subtotal - v_discount;
    
    -- Update cart
    UPDATE carts
    SET subtotal = v_subtotal,
        discount_amount = v_discount,
        total_amount = v_total,
        updated_at = NOW()
    WHERE id = p_cart_id;
END;
$$ LANGUAGE plpgsql;

-- Trigger to recalculate on cart item change
CREATE OR REPLACE FUNCTION trigger_calculate_cart_totals()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        PERFORM calculate_cart_totals(NEW.cart_id);
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        PERFORM calculate_cart_totals(NEW.cart_id);
        IF NEW.cart_id IS DISTINCT FROM OLD.cart_id THEN
            PERFORM calculate_cart_totals(OLD.cart_id);
        END IF;
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        PERFORM calculate_cart_totals(OLD.cart_id);
        RETURN OLD;
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_cart_items_calculate_totals
    AFTER INSERT OR UPDATE OR DELETE ON cart_items
    FOR EACH ROW
    EXECUTE FUNCTION trigger_calculate_cart_totals();
```

### 9. Create Vendor Earning Transaction

```sql
-- Function to create vendor earning transaction
CREATE OR REPLACE FUNCTION create_vendor_earning_transaction(
    p_vendor_id UUID,
    p_order_id UUID,
    p_order_item_id UUID,
    p_amount DECIMAL(15, 2),
    p_description TEXT,
    p_metadata JSONB DEFAULT '{}'
) RETURNS UUID AS $$
DECLARE
    v_balance_before DECIMAL(15, 2);
    v_balance_after DECIMAL(15, 2);
    v_transaction_id UUID;
BEGIN
    -- Get current vendor balance (from last transaction or 0)
    SELECT COALESCE(balance_after, 0)
    INTO v_balance_before
    FROM transactions
    WHERE vendor_id = p_vendor_id
    ORDER BY created_at DESC
    LIMIT 1;
    
    IF v_balance_before IS NULL THEN
        v_balance_before := 0;
    END IF;
    
    v_balance_after := v_balance_before + p_amount;
    
    -- Create transaction
    INSERT INTO transactions (
        vendor_id,
        order_id,
        order_item_id,
        type,
        amount,
        balance_before,
        balance_after,
        description,
        metadata,
        status
    ) VALUES (
        p_vendor_id,
        p_order_id,
        p_order_item_id,
        'earning',
        p_amount,
        v_balance_before,
        v_balance_after,
        p_description,
        p_metadata,
        'completed'
    ) RETURNING id INTO v_transaction_id;
    
    RETURN v_transaction_id;
END;
$$ LANGUAGE plpgsql;
```

### 10. Cleanup Expired Carts

```sql
-- Function to expire old carts
CREATE OR REPLACE FUNCTION cleanup_expired_carts()
RETURNS INTEGER AS $$
DECLARE
    v_count INTEGER;
BEGIN
    -- Mark expired carts
    UPDATE carts
    SET status = 'expired',
        updated_at = NOW()
    WHERE status = 'active'
      AND expires_at < NOW()
      AND expires_at IS NOT NULL;
    
    GET DIAGNOSTICS v_count = ROW_COUNT;
    
    RETURN v_count;
END;
$$ LANGUAGE plpgsql;

-- Function to abandon inactive carts
CREATE OR REPLACE FUNCTION abandon_inactive_carts(p_days INTEGER DEFAULT 30)
RETURNS INTEGER AS $$
DECLARE
    v_count INTEGER;
BEGIN
    UPDATE carts
    SET status = 'abandoned',
        updated_at = NOW()
    WHERE status = 'active'
      AND updated_at < NOW() - (p_days || ' days')::INTERVAL;
    
    GET DIAGNOSTICS v_count = ROW_COUNT;
    
    RETURN v_count;
END;
$$ LANGUAGE plpgsql;
```

---

## 📊 Views

### 1. Order Summary View

```sql
CREATE VIEW v_order_summary AS
SELECT 
    o.id,
    o.order_number,
    o.user_id,
    o.status,
    o.payment_status,
    o.fulfillment_status,
    o.total_amount,
    o.currency,
    o.coupon_code,
    o.created_at,
    o.confirmed_at,
    o.shipped_at,
    o.delivered_at,
    o.cancelled_at,
    -- Item count
    (SELECT COUNT(*) FROM order_items WHERE order_id = o.id) AS item_count,
    -- Total quantity
    (SELECT SUM(quantity) FROM order_items WHERE order_id = o.id) AS total_quantity,
    -- Vendor count
    (SELECT COUNT(DISTINCT vendor_id) FROM order_items WHERE order_id = o.id) AS vendor_count,
    -- Payment info
    p.payment_number,
    p.payment_method_name,
    p.provider,
    -- Shipping info
    o.shipping_provider,
    o.tracking_number
FROM orders o
LEFT JOIN payments p ON o.id = p.order_id AND p.type = 'payment'
WHERE o.deleted_at IS NULL;
```

### 2. Vendor Order View

```sql
CREATE VIEW v_vendor_orders AS
SELECT 
    oi.id AS order_item_id,
    o.id AS order_id,
    o.order_number,
    o.user_id,
    oi.vendor_id,
    oi.product_id,
    oi.product_name,
    oi.variant_name,
    oi.quantity,
    oi.price,
    oi.discount_price,
    oi.subtotal,
    oi.vendor_amount,
    oi.status AS item_status,
    o.status AS order_status,
    o.payment_status,
    oi.fulfilled_quantity,
    oi.tracking_number,
    o.created_at,
    o.confirmed_at,
    oi.shipped_at,
    oi.delivered_at,
    -- Customer shipping info (masked)
    o.shipping_address->>'recipient_name' AS recipient_name,
    o.shipping_address->>'phone' AS recipient_phone,
    o.shipping_address->>'city' AS shipping_city
FROM order_items oi
JOIN orders o ON oi.order_id = o.id
WHERE o.deleted_at IS NULL;
```

### 3. Vendor Balance Summary View

```sql
CREATE VIEW v_vendor_balance_summary AS
SELECT 
    t.vendor_id,
    MAX(t.balance_after) AS current_balance,
    -- Total earnings
    COALESCE(SUM(CASE WHEN t.type = 'earning' AND t.status = 'completed' THEN t.amount ELSE 0 END), 0) AS total_earnings,
    -- Total withdrawals
    COALESCE(SUM(CASE WHEN t.type = 'withdrawal' AND t.status = 'completed' THEN ABS(t.amount) ELSE 0 END), 0) AS total_withdrawals,
    -- Total refunds
    COALESCE(SUM(CASE WHEN t.type = 'refund' AND t.status = 'completed' THEN ABS(t.amount) ELSE 0 END), 0) AS total_refunds,
    -- Pending withdrawals
    COALESCE(SUM(CASE WHEN t.type = 'withdrawal' AND t.status IN ('pending', 'processing') THEN ABS(t.amount) ELSE 0 END), 0) AS pending_withdrawals,
    -- Transaction count
    COUNT(*) AS total_transactions,
    MAX(t.created_at) AS last_transaction_at
FROM transactions t
GROUP BY t.vendor_id;
```

### 4. User Order History View

```sql
CREATE VIEW v_user_order_history AS
SELECT 
    o.id,
    o.order_number,
    o.user_id,
    o.status,
    o.payment_status,
    o.total_amount,
    o.currency,
    o.created_at,
    o.delivered_at,
    -- First product info
    (SELECT product_name FROM order_items WHERE order_id = o.id ORDER BY created_at LIMIT 1) AS first_product_name,
    (SELECT product_image FROM order_items WHERE order_id = o.id ORDER BY created_at LIMIT 1) AS first_product_image,
    -- Item count
    (SELECT COUNT(*) FROM order_items WHERE order_id = o.id) AS item_count,
    -- Additional items count
    GREATEST((SELECT COUNT(*) FROM order_items WHERE order_id = o.id) - 1, 0) AS additional_items_count
FROM orders o
WHERE o.deleted_at IS NULL
ORDER BY o.created_at DESC;
```

### 5. Payment Summary View

```sql
CREATE VIEW v_payment_summary AS
SELECT 
    p.id,
    p.payment_number,
    p.order_id,
    o.order_number,
    p.type,
    p.amount,
    p.fee,
    p.net_amount,
    p.currency,
    p.status,
    p.payment_method_code,
    p.payment_method_name,
    p.provider,
    p.paid_at,
    p.expired_at,
    p.created_at,
    -- VA info if applicable
    p.payment_details->>'va_number' AS va_number,
    p.payment_details->>'bank' AS va_bank,
    -- QR info if applicable
    p.payment_details->>'qr_url' AS qr_url
FROM payments p
JOIN orders o ON p.order_id = o.id
WHERE o.deleted_at IS NULL;
```

### 6. Coupon Performance View

```sql
CREATE VIEW v_coupon_performance AS
SELECT 
    c.id,
    c.code,
    c.name,
    c.type,
    c.value,
    c.usage_limit,
    c.used_count,
    c.valid_from,
    c.valid_until,
    c.is_active,
    c.vendor_id,
    -- Usage statistics
    COUNT(cu.id) AS total_usages,
    SUM(cu.discount_amount) AS total_discount_given,
    AVG(cu.discount_amount) AS avg_discount,
    SUM(cu.order_amount) AS total_order_value,
    -- Unique users
    COUNT(DISTINCT cu.user_id) AS unique_users
FROM coupons c
LEFT JOIN coupon_usages cu ON c.id = cu.coupon_id AND cu.is_valid = TRUE
WHERE c.deleted_at IS NULL
GROUP BY c.id;
```

### 7. Withdrawal Summary View

```sql
CREATE VIEW v_withdrawal_summary AS
SELECT 
    w.id,
    w.withdrawal_number,
    w.vendor_id,
    w.requested_amount,
    w.fee,
    w.net_amount,
    w.status,
    w.bank_name,
    w.account_number,
    w.account_holder,
    w.created_at,
    w.approved_at,
    w.processed_at,
    w.completed_at,
    w.failed_at,
    w.failure_reason,
    w.rejection_reason,
    -- Vendor info (would need cross-service query in real app)
    w.bank_account_id
FROM withdrawals w
ORDER BY w.created_at DESC;
```

### 8. Cart Summary View

```sql
CREATE VIEW v_cart_summary AS
SELECT 
    c.id AS cart_id,
    c.user_id,
    c.session_id,
    c.status,
    c.subtotal,
    c.discount_amount,
    c.shipping_cost,
    c.total_amount,
    c.currency,
    c.created_at,
    c.updated_at,
    c.expires_at,
    -- Coupon info
    coup.code AS coupon_code,
    coup.name AS coupon_name,
    coup.type AS coupon_type,
    -- Item count
    COUNT(ci.id) AS item_count,
    -- Total quantity
    SUM(ci.quantity) AS total_quantity,
    -- Distinct vendors
    COUNT(DISTINCT ci.vendor_id) AS vendor_count
FROM carts c
LEFT JOIN cart_items ci ON c.id = ci.cart_id
LEFT JOIN coupons coup ON c.coupon_id = coup.id
GROUP BY c.id, coup.code, coup.name, coup.type;
```

---

## 📈 Index Analysis

### Query Patterns & Index Recommendations

| Query Pattern | Recommended Index | Reason |
|--------------|-------------------|--------|
| Get user's orders | `idx_orders_user_created` | Composite for user + time sort |
| Get order by number | `idx_orders_order_number` | Unique lookup |
| Get pending orders | `idx_orders_pending` | Partial index for status |
| Get vendor's order items | `idx_order_items_vendor_status` | Composite for vendor dashboard |
| Get pending payments | `idx_payments_expired_at` | Partial index for expiring payments |
| Get vendor transactions | `idx_transactions_vendor_created` | Balance & history queries |
| Get pending withdrawals | `idx_withdrawals_pending` | Admin dashboard |
| Validate coupon | `idx_coupons_code` | Fast code lookup |
| Check coupon usage | `idx_coupon_usages_coupon_user` | Usage limit check |
| Get user's cart | `idx_carts_user_active` | One cart per user |
| Calculate cart totals | `idx_cart_items_cart_id` | Aggregate query |

### Performance Considerations

```sql
-- For high-traffic order queries, consider:
CREATE INDEX CONCURRENTLY idx_orders_user_status_created 
ON orders(user_id, status, created_at DESC) 
WHERE deleted_at IS NULL;

-- For payment gateway callbacks:
CREATE INDEX CONCURRENTLY idx_payments_provider_payment_id 
ON payments(provider_payment_id) 
WHERE provider_payment_id IS NOT NULL;

-- For vendor dashboard:
CREATE INDEX CONCURRENTLY idx_order_items_vendor_created 
ON order_items(vendor_id, created_at DESC);

-- For transaction reports:
CREATE INDEX CONCURRENTLY idx_transactions_vendor_type_date 
ON transactions(vendor_id, type, created_at);
```

---

## 🧪 Sample Data

```sql
-- Insert payment methods
INSERT INTO payment_methods (code, name, type, provider, fee_type, fee_percentage, min_amount, max_amount, icon_url, sort_order) VALUES
('bca_va', 'BCA Virtual Account', 'virtual_account', 'midtrans', 'fixed', 0, 4000, 50000000, 'https://static.example.com/bank/bca.png', 1),
('mandiri_va', 'Mandiri Virtual Account', 'virtual_account', 'midtrans', 'fixed', 0, 4000, 50000000, 'https://static.example.com/bank/mandiri.png', 2),
('bni_va', 'BNI Virtual Account', 'virtual_account', 'midtrans', 'fixed', 0, 4000, 50000000, 'https://static.example.com/bank/bni.png', 3),
('gopay', 'GoPay', 'e_wallet', 'midtrans', 'percentage', 2, 0, 10000000, 'https://static.example.com/ewallet/gopay.png', 10),
('ovo', 'OVO', 'e_wallet', 'xendit', 'percentage', 1.5, 0, 10000000, 'https://static.example.com/ewallet/ovo.png', 11),
('dana', 'DANA', 'e_wallet', 'xendit', 'percentage', 1.5, 0, 10000000, 'https://static.example.com/ewallet/dana.png', 12),
('qris', 'QRIS', 'qris', 'xendit', 'percentage', 0.7, 0, 5000000, 'https://static.example.com/qris.png', 20),
('credit_card', 'Kartu Kredit', 'credit_card', 'midtrans', 'percentage', 2.9, 0, 50000000, 'https://static.example.com/card/visa.png', 30);

-- Insert coupon
INSERT INTO coupons (code, name, description, type, value, min_order_amount, max_discount, usage_limit, usage_per_user, valid_from, valid_until, created_by) VALUES
('WELCOME10', 'Diskon Selamat Datang', 'Diskon 10% untuk pembelian pertama', 'percentage', 10, 100000, 50000, 1000, 1, '2025-01-01 00:00:00+07', '2025-12-31 23:59:59+07', 'admin-uuid'),
('HEMAT50K', 'Hemat 50 Ribu', 'Potongan Rp 50.000 untuk minimal belanja Rp 300.000', 'fixed', 50000, 300000, NULL, 500, 1, '2025-01-01 00:00:00+07', '2025-03-31 23:59:59+07', 'admin-uuid'),
('GRATISONGKIR', 'Gratis Ongkir', 'Gratis ongkos kirim hingga Rp 20.000', 'shipping', 20000, 50000, 20000, NULL, 2, '2025-01-01 00:00:00+07', '2025-12-31 23:59:59+07', 'admin-uuid');

-- Insert cart for user
INSERT INTO carts (id, user_id, subtotal, total_amount, status) VALUES
('cart-uuid-1', 'user-uuid-1', 0, 0, 'active');

-- Insert cart item
INSERT INTO cart_items (cart_id, product_id, variant_id, vendor_id, product_name, variant_name, quantity, price, subtotal) VALUES
('cart-uuid-1', 'product-uuid-1', 'variant-uuid-1', 'vendor-uuid-1', 'iPhone 15 Pro 256GB', 'Natural Titanium', 1, 18999000, 18999000);

-- Insert order (order_number auto-generated)
INSERT INTO orders (
    id, user_id, status, payment_status,
    shipping_address, subtotal, shipping_cost, total_amount
) VALUES (
    uuid_generate_v4(),
    'user-uuid-1',
    'pending',
    'pending',
    '{"recipient_name": "John Doe", "phone": "+6281234567890", "address_line1": "Jl. Sudirman No. 123", "city": "Jakarta Selatan", "state": "DKI Jakarta", "postal_code": "12345", "country": "Indonesia"}',
    18999000,
    0,
    18999000
);

-- Insert order item
INSERT INTO order_items (order_id, product_id, variant_id, vendor_id, product_name, variant_name, quantity, price, subtotal, vendor_amount) VALUES
('order-uuid-1', 'product-uuid-1', 'variant-uuid-1', 'vendor-uuid-1', 'iPhone 15 Pro 256GB', 'Natural Titanium', 1, 18999000, 18999000, 18000000);

-- Insert payment
INSERT INTO payments (order_id, payment_method_id, payment_method_code, payment_method_name, provider, amount, net_amount, status, payment_details) VALUES
('order-uuid-1', 'payment-method-uuid-bca', 'bca_va', 'BCA Virtual Account', 'midtrans', 18999000, 18999000, 'pending', '{"va_number": "8810123456789012", "bank": "BCA", "expiration_time": "2025-01-19T00:00:00Z"}');

-- Insert coupon usage
INSERT INTO coupon_usages (coupon_id, order_id, user_id, discount_amount, discount_type, discount_value, order_amount) VALUES
('coupon-uuid-welcome10', 'order-uuid-1', 'user-uuid-1', 1899900, 'percentage', 10, 18999000);

-- Insert transaction for vendor earning
INSERT INTO transactions (
    vendor_id, order_id, order_item_id, type, amount, balance_before, balance_after, description, metadata
) VALUES (
    'vendor-uuid-1', 'order-uuid-1', 'order-item-uuid-1', 'earning', 18000000, 50000000, 68000000, 'Penjualan: iPhone 15 Pro 256GB', '{"order_number": "ORD-20250118-0001", "product_name": "iPhone 15 Pro 256GB", "fee_percentage": 5, "fee_amount": 949950}'
);

-- Insert withdrawal request
INSERT INTO withdrawals (
    vendor_id, bank_account_id, requested_amount, fee, net_amount, status,
    bank_name, bank_code, account_number, account_holder
) VALUES (
    'vendor-uuid-1', 'bank-account-uuid-1', 10000000, 5000, 9995000, 'pending',
    'Bank Central Asia', '014', '1234567890', 'PT Toko Elektronik Jaya'
);
```

---

## 🔗 Integration with Other Services

### Event Publishing (Outbox Pattern)

Transaction Service mempublish events berikut ke RabbitMQ:

```yaml
# Order Events
order.created:
  routing_key: order.created
  queue: order.events
  data:
    order_id: UUID
    order_number: string
    user_id: UUID
    total_amount: decimal
    items: array

order.confirmed:
  routing_key: order.confirmed
  data:
    order_id: UUID
    order_number: string
    payment_id: UUID

order.shipped:
  routing_key: order.shipped
  data:
    order_id: UUID
    tracking_number: string
    shipping_provider: string

order.delivered:
  routing_key: order.delivered
  data:
    order_id: UUID
    delivered_at: timestamp

order.cancelled:
  routing_key: order.cancelled
  data:
    order_id: UUID
    reason: string

# Payment Events
payment.pending:
  routing_key: payment.pending
  data:
    payment_id: UUID
    order_id: UUID
    amount: decimal
    expires_at: timestamp

payment.completed:
  routing_key: payment.completed
  data:
    payment_id: UUID
    order_id: UUID
    amount: decimal
    paid_at: timestamp

# Transaction Events
transaction.created:
  routing_key: transaction.created
  data:
    transaction_id: UUID
    vendor_id: UUID
    type: string
    amount: decimal
```

### Event Consumption

Transaction Service consume events berikut:

```yaml
# From Product Service
product.stock_updated:
  handler: Update cart item availability
  
# From User Service
user.address_updated:
  handler: Update default shipping address cache
```

---

**Document Version:** 1.0.0  
**Last Updated:** 2025-01-18  
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [02-auth-database.md](./02-auth-database.md)
- [03-user-database.md](./03-user-database.md)
- [04-vendor-database.md](./04-vendor-database.md)
- [05-product-database.md](./05-product-database.md)
