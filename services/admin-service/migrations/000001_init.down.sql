-- Drop in reverse dependency order.

-- Triggers first (depend on tables + function)
DROP TRIGGER IF EXISTS trg_admin_users_updated_at ON admin_users;
DROP TRIGGER IF EXISTS trg_admin_roles_updated_at ON admin_roles;

-- Trigger function
DROP FUNCTION IF EXISTS fn_set_updated_at;

-- Tables (child before parent to respect FK constraints)
DROP TABLE IF EXISTS admin_audit_logs;
DROP TABLE IF EXISTS admin_users;
DROP TABLE IF EXISTS admin_roles;
