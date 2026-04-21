-- Migration 000004: Append admin_users permissions to super_admin role.
-- NOTE: super_admin already has the global wildcard permission ["*"] which
-- technically covers admin_users.* already. These explicit entries are added
-- so that permission-listing tooling and audit trails show the intent clearly.
UPDATE admin_roles
SET permissions = permissions || '["admin_users.view","admin_users.create","admin_users.update"]'::jsonb
WHERE id = '00000000-0000-0000-0000-000000000001';
