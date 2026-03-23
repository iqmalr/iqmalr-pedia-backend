CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TYPE vendor_status AS ENUM ('pending', 'active', 'suspended', 'rejected');
CREATE TYPE business_type AS ENUM ('individual', 'company');
CREATE TYPE vendor_role AS ENUM ('owner', 'admin', 'staff');
CREATE TYPE invitation_status AS ENUM ('pending', 'accepted', 'declined', 'expired', 'cancelled');
CREATE TYPE vendor_document_type AS ENUM (
    'ktp',
    'npwp',
    'siup',
    'nib',
    'akta_perusahaan',
    'sk_tdk',
    'other'
);
CREATE TYPE document_status AS ENUM ('pending', 'verified', 'rejected');

CREATE TABLE vendor_stores (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    logo_url VARCHAR(500),
    banner_url VARCHAR(500),
    contact_email VARCHAR(255) NOT NULL,
    contact_phone VARCHAR(20),
    business_type business_type NOT NULL DEFAULT 'individual',
    tax_id VARCHAR(50),
    status vendor_status NOT NULL DEFAULT 'pending',
    address_line1 VARCHAR(500),
    address_line2 VARCHAR(500),
    city VARCHAR(100),
    state VARCHAR(100),
    postal_code VARCHAR(10),
    country VARCHAR(100) NOT NULL DEFAULT 'Indonesia',
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    total_products INTEGER NOT NULL DEFAULT 0,
    total_sales DECIMAL(15, 2) NOT NULL DEFAULT 0,
    rating_avg DECIMAL(3, 2) NOT NULL DEFAULT 0,
    total_reviews INTEGER NOT NULL DEFAULT 0,
    verified_at TIMESTAMPTZ,
    verified_by UUID,
    approved_at TIMESTAMPTZ,
    approved_by UUID,
    rejection_reason TEXT,
    website VARCHAR(500),
    instagram VARCHAR(100),
    facebook VARCHAR(100),
    twitter VARCHAR(100),
    tiktok VARCHAR(100),
    meta_title VARCHAR(60),
    meta_description VARCHAR(160),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_vendor_stores_name CHECK (LENGTH(name) >= 3),
    CONSTRAINT chk_vendor_stores_slug CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'),
    CONSTRAINT chk_vendor_stores_rating CHECK (rating_avg >= 0 AND rating_avg <= 5)
);

CREATE INDEX idx_vendor_stores_owner_id ON vendor_stores(owner_id);
CREATE INDEX idx_vendor_stores_slug ON vendor_stores(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_stores_status ON vendor_stores(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_stores_name ON vendor_stores USING gin(name gin_trgm_ops);
CREATE INDEX idx_vendor_stores_rating ON vendor_stores(rating_avg DESC) WHERE status = 'active' AND deleted_at IS NULL;
CREATE INDEX idx_vendor_stores_created_at ON vendor_stores(created_at DESC);

CREATE TABLE vendor_users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    vendor_id UUID NOT NULL,
    user_id UUID NOT NULL,
    role vendor_role NOT NULL DEFAULT 'staff',
    permissions JSONB DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    invited_by UUID,
    invited_at TIMESTAMPTZ,
    invitation_token VARCHAR(255),
    joined_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_vendor_users_vendor_user UNIQUE (vendor_id, user_id)
);

CREATE INDEX idx_vendor_users_vendor_id ON vendor_users(vendor_id);
CREATE INDEX idx_vendor_users_user_id ON vendor_users(user_id);
CREATE INDEX idx_vendor_users_role ON vendor_users(vendor_id, role);
CREATE INDEX idx_vendor_users_invitation_token ON vendor_users(invitation_token) WHERE invitation_token IS NOT NULL;

CREATE TABLE vendor_settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    vendor_id UUID NOT NULL,
    setting_key VARCHAR(100) NOT NULL,
    setting_value JSONB NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_vendor_settings_vendor_key UNIQUE (vendor_id, setting_key)
);

CREATE INDEX idx_vendor_settings_vendor_id ON vendor_settings(vendor_id);

CREATE TABLE vendor_bank_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    vendor_id UUID NOT NULL,
    bank_name VARCHAR(100) NOT NULL,
    bank_code VARCHAR(10),
    account_holder_name VARCHAR(255) NOT NULL,
    payout_account_token VARCHAR(512) NOT NULL,
    last_4_digits VARCHAR(4) NOT NULL,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    verified_at TIMESTAMPTZ,
    verified_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_vendor_bank_accounts_last_4 CHECK (last_4_digits ~ '^[0-9]{4}$')
);

CREATE INDEX idx_vendor_bank_accounts_vendor_id ON vendor_bank_accounts(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_bank_accounts_is_primary ON vendor_bank_accounts(vendor_id, is_primary) WHERE deleted_at IS NULL AND is_primary = TRUE;
CREATE UNIQUE INDEX uq_vendor_bank_accounts_vendor_token ON vendor_bank_accounts (vendor_id, payout_account_token) WHERE deleted_at IS NULL;

CREATE TABLE vendor_invitations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    vendor_id UUID NOT NULL,
    invited_by UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    user_id UUID,
    role vendor_role NOT NULL DEFAULT 'staff',
    token VARCHAR(255) NOT NULL UNIQUE,
    status invitation_status NOT NULL DEFAULT 'pending',
    expires_at TIMESTAMPTZ NOT NULL,
    responded_at TIMESTAMPTZ,
    response_ip VARCHAR(45),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_vendor_invitations_expires CHECK (expires_at > created_at)
);

CREATE INDEX idx_vendor_invitations_vendor_id ON vendor_invitations(vendor_id);
CREATE INDEX idx_vendor_invitations_email ON vendor_invitations(email);
CREATE INDEX idx_vendor_invitations_token ON vendor_invitations(token);
CREATE INDEX idx_vendor_invitations_status ON vendor_invitations(status) WHERE status = 'pending';
CREATE INDEX idx_vendor_invitations_expires_at ON vendor_invitations(expires_at) WHERE status = 'pending';

CREATE TABLE vendor_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    vendor_id UUID NOT NULL,
    document_type vendor_document_type NOT NULL,
    document_name VARCHAR(255) NOT NULL,
    document_url VARCHAR(500) NOT NULL,
    document_number VARCHAR(100),
    status document_status NOT NULL DEFAULT 'pending',
    verified_at TIMESTAMPTZ,
    verified_by UUID,
    rejection_reason TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_vendor_documents_vendor_id ON vendor_documents(vendor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_vendor_documents_status ON vendor_documents(vendor_id, status) WHERE deleted_at IS NULL;

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_vendor_stores_updated_at
    BEFORE UPDATE ON vendor_stores
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER trigger_vendor_users_updated_at
    BEFORE UPDATE ON vendor_users
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER trigger_vendor_settings_updated_at
    BEFORE UPDATE ON vendor_settings
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER trigger_vendor_bank_accounts_updated_at
    BEFORE UPDATE ON vendor_bank_accounts
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER trigger_vendor_invitations_updated_at
    BEFORE UPDATE ON vendor_invitations
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();

CREATE TRIGGER trigger_vendor_documents_updated_at
    BEFORE UPDATE ON vendor_documents
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();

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
    EXECUTE PROCEDURE enforce_single_primary_bank_account();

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
    EXECUTE PROCEDURE create_vendor_owner();
