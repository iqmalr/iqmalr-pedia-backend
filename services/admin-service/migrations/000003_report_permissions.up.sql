-- 000003_report_permissions
-- Adds reports.view and reports.financial permissions for M6 task 07.
--
-- Role assignment:
--   super_admin (00000000-0000-0000-0000-000000000001): has "*" wildcard — no change needed.
--   admin       (00000000-0000-0000-0000-000000000002): gets both reports.view and reports.financial.
--   finance     (00000000-0000-0000-0000-000000000004): gets both reports.view and reports.financial.
--   moderator   (00000000-0000-0000-0000-000000000003): no reports access.
--   support     (00000000-0000-0000-0000-000000000005): no reports access.

UPDATE admin_roles
SET permissions = permissions || '["reports.view","reports.financial"]'::jsonb
WHERE id = '00000000-0000-0000-0000-000000000002';  -- admin

UPDATE admin_roles
SET permissions = permissions || '["reports.view","reports.financial"]'::jsonb
WHERE id = '00000000-0000-0000-0000-000000000004';  -- finance
