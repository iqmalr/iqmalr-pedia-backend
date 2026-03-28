-- Permissions untuk undangan tim (sesuai body API invite)
ALTER TABLE vendor_invitations
    ADD COLUMN IF NOT EXISTS permissions JSONB NOT NULL DEFAULT '{}';
