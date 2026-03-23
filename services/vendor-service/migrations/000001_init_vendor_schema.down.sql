DROP TRIGGER IF EXISTS trigger_create_vendor_owner ON vendor_stores;
DROP FUNCTION IF EXISTS create_vendor_owner();

DROP TRIGGER IF EXISTS trigger_single_primary_bank_account ON vendor_bank_accounts;
DROP FUNCTION IF EXISTS enforce_single_primary_bank_account();

DROP TRIGGER IF EXISTS trigger_vendor_documents_updated_at ON vendor_documents;
DROP TRIGGER IF EXISTS trigger_vendor_invitations_updated_at ON vendor_invitations;
DROP TRIGGER IF EXISTS trigger_vendor_bank_accounts_updated_at ON vendor_bank_accounts;
DROP TRIGGER IF EXISTS trigger_vendor_settings_updated_at ON vendor_settings;
DROP TRIGGER IF EXISTS trigger_vendor_users_updated_at ON vendor_users;
DROP TRIGGER IF EXISTS trigger_vendor_stores_updated_at ON vendor_stores;

DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS vendor_documents;
DROP TABLE IF EXISTS vendor_invitations;
DROP TABLE IF EXISTS vendor_bank_accounts;
DROP TABLE IF EXISTS vendor_settings;
DROP TABLE IF EXISTS vendor_users;
DROP TABLE IF EXISTS vendor_stores;

DROP TYPE IF EXISTS document_status;
DROP TYPE IF EXISTS vendor_document_type;
DROP TYPE IF EXISTS invitation_status;
DROP TYPE IF EXISTS vendor_role;
DROP TYPE IF EXISTS business_type;
DROP TYPE IF EXISTS vendor_status;
