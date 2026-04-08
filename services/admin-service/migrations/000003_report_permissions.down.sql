-- 000003_report_permissions (down)
-- Removes reports.view and reports.financial from admin and finance roles.
-- Uses JSONB array subtraction to remove each element individually.

UPDATE admin_roles
SET permissions = (
    SELECT jsonb_agg(elem)
    FROM jsonb_array_elements(permissions) AS elem
    WHERE elem::text NOT IN ('"reports.view"', '"reports.financial"')
)
WHERE id IN (
    '00000000-0000-0000-0000-000000000002',  -- admin
    '00000000-0000-0000-0000-000000000004'   -- finance
);
