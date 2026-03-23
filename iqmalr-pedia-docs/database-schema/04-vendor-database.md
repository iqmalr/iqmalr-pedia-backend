# IqmalrPedia - Vendor Service Database Schema

## 📋 Database Information

| Property | Value |
|----------|-------|
| Database Name | `vendor_db` |
| Service | Vendor Service |
| Port | 5432 |
| Purpose | Vendor stores, team management, bank accounts, settings |

---

## 🗂️ Tables Overview

| Table | Description |
|-------|-------------|
| `vendor_stores` | Vendor store information |
| `vendor_users` | Vendor team members (owner, admin, staff) |
| `vendor_settings` | Vendor store settings/preferences |
| `vendor_bank_accounts` | Vendor bank accounts for withdrawal |
| `vendor_invitations` | Pending team invitations |
| `vendor_documents` | Legal/business documents |

---

## 📊 Entity Relationship Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                            vendor_db ERD                                 │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                         vendor_stores                             │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │     owner_id        UUID (ref auth_db.users)                      │   │
│  │     name            VARCHAR(255)                                  │   │
│  │     slug            VARCHAR(255) UNIQUE                           │   │
│  │     description     TEXT                                          │   │
│  │     logo_url        VARCHAR(500)                                  │   │
│  │     banner_url      VARCHAR(500)                                  │   │
│  │     contact_email   VARCHAR(255)                                  │   │
│  │     contact_phone   VARCHAR(20)                                   │   │
│  │     business_type   ENUM (individual, company)                    │   │
│  │     tax_id          VARCHAR(50)                                   │   │
│  │     status          ENUM (pending, active, suspended, rejected)   │   │
│  │     address_line1   VARCHAR(500)                                  │   │
│  │     city            VARCHAR(100)                                  │   │
│  │     state           VARCHAR(100)                                  │   │
│  │     postal_code     VARCHAR(10)                                   │   │
│  │     country         VARCHAR(100)                                  │   │
│  │     latitude        DECIMAL(10,8)                                 │   │
│  │     longitude       DECIMAL(11,8)                                 │   │
│  │     total_products  INTEGER                                       │   │
│  │     total_sales     DECIMAL(15,2)                                 │   │
│  │     rating_avg      DECIMAL(3,2)                                  │   │
│  │     total_reviews   INTEGER                                       │   │
│  │     verified_at     TIMESTAMPTZ                                   │   │
│  │     approved_at     TIMESTAMPTZ                                   │   │
│  │     approved_by     UUID                                          │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  │     updated_at      TIMESTAMPTZ                                   │   │
│  │     deleted_at      TIMESTAMPTZ                                   │   │
│  └───────────────────────┬──────────────────────────────────────────┘   │
│                          │                                               │
│          ┌───────────────┼───────────────┬───────────────┐              │
│          │ 1:N           │ 1:N           │ 1:N           │              │
│          ▼               ▼               ▼               ▼              │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────────┐   │
│  │ vendor_users│ │  vendor_    │ │  vendor_    │ │  vendor_        │   │
│  │             │ │  settings   │ │  bank_      │ │  invitations    │   │
│  ├─────────────┤ ├─────────────┤ │  accounts   │ ├─────────────────┤   │
│  │ PK id       │ │ PK id       │ ├─────────────┤ │ PK id           │   │
│  │ FKvendor_id │ │ FKvendor_id │ │ PK id       │ │ FK vendor_id    │   │
│  │ FK user_id  │ │ setting_key │ │ FKvendor_id │ │ FK invited_by   │   │
│  │ role        │ │setting_value│ │ bank_name   │ │ email           │   │
│  │ permissions │ │ created_at  │ │ account_num │ │ role            │   │
│  │ is_active   │ │ updated_at  │ │ account_hol │ │ token           │   │
│  │ invited_at  │ └─────────────┘ │ is_primary  │ │ expires_at      │   │
│  │ joined_at   │                 │ is_verified │ │ status          │   │
│  │ created_at  │                 │ created_at  │ │ created_at      │   │
│  └─────────────┘                 └─────────────┘ └─────────────────┘   │
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                       vendor_documents                            │   │
│  ├──────────────────────────────────────────────────────────────────┤   │
│  │ PK  id              UUID                                          │   │
│  │ FK  vendor_id       UUID                                          │   │
│  │     document_type   VARCHAR(50)                                   │   │
│  │     document_name   VARCHAR(255)                                  │   │
│  │     document_url    VARCHAR(500)                                  │   │
│  │     status          ENUM (pending, verified, rejected)            │   │
│  │     verified_at     TIMESTAMPTZ                                   │   │
│  │     verified_by     UUID                                          │   │
│  │     notes           TEXT                                          │   │
│  │     created_at      TIMESTAMPTZ                                   │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📝 Table Definitions

### 1. vendor_stores

Main vendor store information.

```sql
-- Create enum types
CREATE TYPE vendor_status AS ENUM ('pending', 'active', 'suspended', 'rejected');
CREATE TYPE business_type AS ENUM ('individual', 'company');

-- Create vendor_stores table
CREATE TABLE vendor_stores (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Owner (reference ke auth_db.users.id)
    owner_id UUID NOT NULL UNIQUE,  -- One user can only own one store
    
    -- Store Info
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    
    -- Media
    logo_url VARCHAR(500),
    banner_url VARCHAR(500),
    
    -- Contact
    contact_email VARCHAR(255) NOT NULL,
    contact_phone VARCHAR(20),
    
    -- Business Info
    business_type business_type NOT NULL DEFAULT 'individual',
    tax_id VARCHAR(50),  -- NPWP untuk Indonesia
    
    -- Status
    status vendor_status NOT NULL DEFAULT 'pending',
    
    -- Address
    address_line1 VARCHAR(500),
    address_line2 VARCHAR(500),
    city VARCHAR(100),
    state VARCHAR(100),  -- Province
    postal_code VARCHAR(10),
    country VARCHAR(100) NOT NULL DEFAULT 'Indonesia',
    
    -- Geolocation
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    
    -- Statistics (updated via events)
    total_products INTEGER NOT NULL DEFAULT 0,
    total_sales DECIMAL(15, 2) NOT NULL DEFAULT 0,
    rating_avg DECIMAL(3, 2) NOT NULL DEFAULT 0,
    total_reviews INTEGER NOT NULL DEFAULT 0,
    
    -- Verification
    verified_at TIMESTAMPTZ,  -- Business verification
    verified_by UUID,         -- Admin who verified
    
    -- Approval
    approved_at TIMESTAMPTZ,  -- Store approval
    approved_by UUID,         -- Admin who approved
    rejection_reason TEXT,    -- Reason if rejected
    
    -- Social Media
    website VARCHAR(500),
    instagram VARCHAR(100),
    facebook VARCHAR(100),
    twitter VARCHAR(100),
    tiktok VARCHAR(100),
    
    -- SEO
    meta_title VARCHAR(60),
    meta_description VARCHAR(160),
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- Constraints
    CONSTRAINT chk_vendor_stores_name CHECK (LENGTH(name) >= 3),
    CONSTRAINT chk_vendor_stores_slug CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'),
    CONSTRAINT chk_vendor_stores_rating CHECK (rating_avg >= 0 AND rating_avg <= 5)
);

-- Comments
COMMENT ON TABLE vendor_stores IS 'Vendor store information';
COMMENT ON COLUMN vendor_stores.owner_id IS 'Reference ke auth_db.users.id (unique, one store per user)';
COMMENT ON COLUMN vendor_stores.slug IS 'URL-friendly store identifier';
COMMENT ON COLUMN vendor_stores.status IS 'Store status: pending, active, suspended, rejected';
COMMENT ON COLUMN vendor_stores.tax_id IS 'NPWP for Indonesia businesses';

-- Indexes
CREATE INDEX idx_vendor_stores_owner_id ON vendor_stores(owner_id);
CREATE INDEX idx_vendor_stores_slug ON vendor_stores(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_stores_status ON vendor_stores(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_stores_name ON vendor_stores USING gin(name gin_trgm_ops);  -- For search
CREATE INDEX idx_vendor_stores_rating ON vendor_stores(rating_avg DESC) WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_vendor_stores_created_at ON vendor_stores(created_at DESC);
```

### 2. vendor_users

Vendor team members dengan role-based access.

```sql
-- Create enum for vendor role
CREATE TYPE vendor_role AS ENUM ('owner', 'admin', 'staff');

-- Create vendor_users table
CREATE TABLE vendor_users (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys (no constraint, cross-service reference)
    vendor_id UUID NOT NULL,  -- Reference ke vendor_stores.id
    user_id UUID NOT NULL,    -- Reference ke auth_db.users.id
    
    -- Role & Permissions
    role vendor_role NOT NULL DEFAULT 'staff',
    permissions JSONB DEFAULT '{}',  -- Granular permissions for staff
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Invitation Tracking
    invited_by UUID,          -- User who sent invitation
    invited_at TIMESTAMPTZ,
    invitation_token VARCHAR(255),  -- Token for accepting invitation
    
    -- Join Tracking
    joined_at TIMESTAMPTZ,    -- When user accepted invitation
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_vendor_users_vendor_user UNIQUE (vendor_id, user_id)
);

-- Comments
COMMENT ON TABLE vendor_users IS 'Vendor team members dengan role-based access';
COMMENT ON COLUMN vendor_users.role IS 'Role: owner (full access), admin (manage all except owner), staff (limited access)';
COMMENT ON COLUMN vendor_users.permissions IS 'JSON object with granular permissions for staff role';
COMMENT ON COLUMN vendor_users.is_active IS 'Whether this team member is active';

-- Indexes
CREATE INDEX idx_vendor_users_vendor_id ON vendor_users(vendor_id);
CREATE INDEX idx_vendor_users_user_id ON vendor_users(user_id);
CREATE INDEX idx_vendor_users_role ON vendor_users(vendor_id, role);
CREATE INDEX idx_vendor_users_invitation_token ON vendor_users(invitation_token) WHERE invitation_token IS NOT NULL;
```

### 3. vendor_settings

Store settings dan preferences.

```sql
CREATE TABLE vendor_settings (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key (no constraint)
    vendor_id UUID NOT NULL,
    
    -- Setting
    setting_key VARCHAR(100) NOT NULL,
    setting_value JSONB NOT NULL,
    
    -- Metadata
    description TEXT,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT uq_vendor_settings_vendor_key UNIQUE (vendor_id, setting_key)
);

-- Comments
COMMENT ON TABLE vendor_settings IS 'Vendor store settings dan preferences';

-- Indexes
CREATE INDEX idx_vendor_settings_vendor_id ON vendor_settings(vendor_id);
```

### 4. vendor_bank_accounts

Rekening payout vendor. **Nomor rekening lengkap tidak disimpan**; yang disimpan adalah token dari payment / payout gateway (`payout_account_token`) plus metadata tampilan dan `last_4_digits` untuk UI.

```sql
CREATE TABLE vendor_bank_accounts (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key (no constraint)
    vendor_id UUID NOT NULL,
    
    -- Bank Info (display)
    bank_name VARCHAR(100) NOT NULL,       -- BCA, Mandiri, BNI, etc.
    bank_code VARCHAR(10),                 -- Bank code (014, 008, etc.)
    account_holder_name VARCHAR(255) NOT NULL,
    
    -- Gateway reference (bukan nomor rekening penuh)
    payout_account_token VARCHAR(512) NOT NULL,
    last_4_digits VARCHAR(4) NOT NULL,     -- Untuk masked display (**** 1234)
    
    -- Status
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Verification
    verified_at TIMESTAMPTZ,
    verified_by UUID,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT chk_vendor_bank_accounts_last_4 CHECK (last_4_digits ~ '^[0-9]{4}$')
);

-- Comments
COMMENT ON TABLE vendor_bank_accounts IS 'Vendor payout accounts; sensitive bank data held at payment gateway';
COMMENT ON COLUMN vendor_bank_accounts.payout_account_token IS 'Opaque token from payout provider (Stripe/Xendit/etc.); never store full account number here';
COMMENT ON COLUMN vendor_bank_accounts.last_4_digits IS 'Last 4 digits for UI masking only';
COMMENT ON COLUMN vendor_bank_accounts.is_primary IS 'Primary bank account for withdrawals';
COMMENT ON COLUMN vendor_bank_accounts.is_verified IS 'Whether account ownership is verified';

-- Indexes
CREATE INDEX idx_vendor_bank_accounts_vendor_id ON vendor_bank_accounts(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_bank_accounts_is_primary ON vendor_bank_accounts(vendor_id, is_primary) WHERE deleted_at IS NULL AND is_primary = TRUE;
CREATE UNIQUE INDEX uq_vendor_bank_accounts_vendor_token ON vendor_bank_accounts (vendor_id, payout_account_token) WHERE deleted_at IS NULL;
```

### 5. vendor_invitations

Pending team invitations.

```sql
-- Create enum for invitation status
CREATE TYPE invitation_status AS ENUM ('pending', 'accepted', 'declined', 'expired', 'cancelled');

CREATE TABLE vendor_invitations (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Keys (no constraint)
    vendor_id UUID NOT NULL,
    invited_by UUID NOT NULL,  -- User who sent invitation
    
    -- Invitee (by email, will link to user after acceptance)
    email VARCHAR(255) NOT NULL,
    user_id UUID,              -- Set after user accepts
    
    -- Role
    role vendor_role NOT NULL DEFAULT 'staff',
    
    -- Token
    token VARCHAR(255) NOT NULL UNIQUE,  -- Secure token for invitation link
    
    -- Status
    status invitation_status NOT NULL DEFAULT 'pending',
    
    -- Validity
    expires_at TIMESTAMPTZ NOT NULL,
    
    -- Response tracking
    responded_at TIMESTAMPTZ,
    response_ip VARCHAR(45),
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT chk_vendor_invitations_expires CHECK (expires_at > created_at)
);

-- Comments
COMMENT ON TABLE vendor_invitations IS 'Pending team invitations';

-- Indexes
CREATE INDEX idx_vendor_invitations_vendor_id ON vendor_invitations(vendor_id);
CREATE INDEX idx_vendor_invitations_email ON vendor_invitations(email);
CREATE INDEX idx_vendor_invitations_token ON vendor_invitations(token);
CREATE INDEX idx_vendor_invitations_status ON vendor_invitations(status) WHERE status = 'pending';
CREATE INDEX idx_vendor_invitations_expires_at ON vendor_invitations(expires_at) WHERE status = 'pending';
```

### 6. vendor_documents

Legal/business documents untuk verification.

```sql
-- Create enum for document type
CREATE TYPE vendor_document_type AS ENUM (
    'ktp',              -- KTP (Identity Card)
    'npwp',             -- NPWP (Tax ID)
    'siup',             -- SIUP (Business License)
    'nib',              -- NIB (Business Identification Number)
    'akta_perusahaan',  -- Company Deed
    'sk_tdk',           -- SK TDP (Company Registration)
    'other'
);

-- Create enum for document status
CREATE TYPE document_status AS ENUM ('pending', 'verified', 'rejected');

CREATE TABLE vendor_documents (
    -- Primary Key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    
    -- Foreign Key (no constraint)
    vendor_id UUID NOT NULL,
    
    -- Document Info
    document_type vendor_document_type NOT NULL,
    document_name VARCHAR(255) NOT NULL,
    document_url VARCHAR(500) NOT NULL,
    document_number VARCHAR(100),  -- Document ID number
    
    -- Status
    status document_status NOT NULL DEFAULT 'pending',
    
    -- Verification
    verified_at TIMESTAMPTZ,
    verified_by UUID,
    rejection_reason TEXT,
    
    -- Notes
    notes TEXT,
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- Comments
COMMENT ON TABLE vendor_documents IS 'Legal/business documents untuk vendor verification';

-- Indexes
CREATE INDEX idx_vendor_documents_vendor_id ON vendor_documents(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_documents_status ON vendor_documents(vendor_id, status) WHERE deleted_at IS NULL;
```

---

## 🔧 Triggers & Functions

### 1. Auto-update updated_at

```sql
CREATE TRIGGER trigger_vendor_stores_updated_at
    BEFORE UPDATE ON vendor_stores
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_vendor_users_updated_at
    BEFORE UPDATE ON vendor_users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_vendor_settings_updated_at
    BEFORE UPDATE ON vendor_settings
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_vendor_bank_accounts_updated_at
    BEFORE UPDATE ON vendor_bank_accounts
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_vendor_invitations_updated_at
    BEFORE UPDATE ON vendor_invitations
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trigger_vendor_documents_updated_at
    BEFORE UPDATE ON vendor_documents
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 2. Enforce Single Primary Bank Account

```sql
CREATE OR REPLACE FUNCTION enforce_single_primary_bank_account()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_primary = TRUE THEN
        UPDATE vendor_bank_accounts
        SET is_primary = FALSE
        WHERE vendor_id = NEW.vendor_id 
          AND id != NEW.id
          AND deleted_at IS NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_single_primary_bank_account
    BEFORE INSERT OR UPDATE ON vendor_bank_accounts
    FOR EACH ROW
    EXECUTE FUNCTION enforce_single_primary_bank_account();
```

### 3. Auto-create owner entry on vendor creation

```sql
CREATE OR REPLACE FUNCTION create_vendor_owner()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO vendor_users (vendor_id, user_id, role, is_active, joined_at)
    VALUES (NEW.id, NEW.owner_id, 'owner', TRUE, NOW());
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_create_vendor_owner
    AFTER INSERT ON vendor_stores
    FOR EACH ROW
    EXECUTE FUNCTION create_vendor_owner();
```

### 4. Expire old invitations

```sql
CREATE OR REPLACE FUNCTION expire_old_invitations()
RETURNS void AS $$
BEGIN
    UPDATE vendor_invitations
    SET status = 'expired',
        updated_at = NOW()
    WHERE status = 'pending'
      AND expires_at < NOW();
END;
$$ LANGUAGE plpgsql;
```

---

## 📊 Views

### 1. Vendor Team Members View

```sql
CREATE VIEW v_vendor_team AS
SELECT 
    vu.id,
    vu.vendor_id,
    vs.name AS vendor_name,
    vu.user_id,
    vu.role,
    vu.permissions,
    vu.is_active,
    vu.invited_by,
    vu.invited_at,
    vu.joined_at,
    vu.created_at
FROM vendor_users vu
JOIN vendor_stores vs ON vu.vendor_id = vs.id
WHERE vs.deleted_at IS NULL
ORDER BY 
    CASE vu.role 
        WHEN 'owner' THEN 1 
        WHEN 'admin' THEN 2 
        WHEN 'staff' THEN 3 
    END,
    vu.created_at;
```

### 2. Vendor Summary View

```sql
CREATE VIEW v_vendor_summary AS
SELECT 
    vs.id,
    vs.owner_id,
    vs.name,
    vs.slug,
    vs.logo_url,
    vs.status,
    vs.rating_avg,
    vs.total_reviews,
    vs.total_products,
    vs.total_sales,
    vs.verified_at IS NOT NULL AS is_verified,
    vs.approved_at IS NOT NULL AS is_approved,
    -- Team count
    (SELECT COUNT(*) FROM vendor_users WHERE vendor_id = vs.id AND is_active = TRUE) AS team_count,
    -- Bank account count
    (SELECT COUNT(*) FROM vendor_bank_accounts WHERE vendor_id = vs.id AND deleted_at IS NULL) AS bank_account_count,
    -- Pending documents
    (SELECT COUNT(*) FROM vendor_documents WHERE vendor_id = vs.id AND status = 'pending' AND deleted_at IS NULL) AS pending_documents,
    vs.created_at
FROM vendor_stores vs
WHERE vs.deleted_at IS NULL;
```

---

## 📈 Predefined Settings

```sql
-- Default vendor settings template
INSERT INTO vendor_settings (vendor_id, setting_key, setting_value, description) VALUES
-- Notification settings
('vendor-uuid', 'notification.order_new', '"email,push"', 'Notification for new orders'),
('vendor-uuid', 'notification.order_cancelled', '"email,push"', 'Notification for cancelled orders'),
('vendor-uuid', 'notification.product_low_stock', '"email"', 'Notification for low stock products'),
('vendor-uuid', 'notification.payment_received', '"email,push"', 'Notification for payment received'),
('vendor-uuid', 'notification.review_new', '"email"', 'Notification for new reviews'),

-- Order settings
('vendor-uuid', 'order.auto_confirm', '"true"', 'Auto confirm order after payment'),
('vendor-uuid', 'order.auto_confirm_days', '"1"', 'Days to auto confirm order'),
('vendor-uuid', 'order.processing_days', '"3"', 'Default processing days'),

-- Shipping settings
('vendor-uuid', 'shipping.free_threshold', '"500000"', 'Free shipping threshold (IDR)'),
('vendor-uuid', 'shipping.default_method', '"reguler"', 'Default shipping method'),

-- Payment settings
('vendor-uuid', 'payment.cod_enabled', '"false"', 'Enable Cash on Delivery'),

-- Display settings
('vendor-uuid', 'display.show_stock', '"true"', 'Show stock count on product page'),
('vendor-uuid', 'display.show_sold_count', '"true"', 'Show sold count on product page');
```

---

## 🧪 Sample Data

```sql
-- Insert vendor store
INSERT INTO vendor_stores (
    id, owner_id, name, slug, description, contact_email, contact_phone,
    business_type, status, address_line1, city, state, postal_code
) VALUES (
    uuid_generate_v7(),
    'user-uuid-from-auth',
    'Toko Elektronik Jaya',
    'toko-elektronik-jaya',
    'Menyediakan berbagai produk elektronik berkualitas dengan harga terjangkau',
    'contact@tokoelektronikjaya.com',
    '+6281234567890',
    'company',
    'active',
    'Jl. Mangga Dua Raya No. 123',
    'Jakarta Utara',
    'DKI Jakarta',
    '14230'
);

-- Insert vendor user (owner auto-created by trigger)
-- Insert additional team member
INSERT INTO vendor_users (vendor_id, user_id, role, is_active, invited_by, invited_at, joined_at)
VALUES (
    'vendor-uuid',
    'staff-user-uuid',
    'staff',
    TRUE,
    'owner-user-uuid',
    NOW(),
    NOW()
);

-- Insert bank account (token contoh—nilai asli dari gateway)
INSERT INTO vendor_bank_accounts (
    vendor_id, bank_name, bank_code, account_holder_name,
    payout_account_token, last_4_digits, is_primary, is_verified
)
VALUES (
    'vendor-uuid',
    'Bank Central Asia',
    '014',
    'PT Toko Elektronik Jaya',
    'ba_1ExampleGatewayToken',
    '7890',
    TRUE,
    TRUE
);
```

---

**Document Version:** 1.1.0
**Last Updated:** 2025-03-23
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [02-auth-database.md](./02-auth-database.md)
- [03-user-database.md](./03-user-database.md)
