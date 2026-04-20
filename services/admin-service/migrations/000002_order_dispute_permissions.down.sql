-- Reverse: remove orders.refund, disputes.view, disputes.resolve from admin role
-- and orders.refund from finance role.

UPDATE admin_roles
SET permissions = (
    SELECT jsonb_agg(elem)
    FROM jsonb_array_elements(permissions) AS elem
    WHERE elem::text NOT IN ('"orders.refund"', '"disputes.view"', '"disputes.resolve"')
)
WHERE id = '00000000-0000-0000-0000-000000000002';  -- admin

UPDATE admin_roles
SET permissions = (
    SELECT jsonb_agg(elem)
    FROM jsonb_array_elements(permissions) AS elem
    WHERE elem::text NOT IN ('"orders.refund"')
)
WHERE id = '00000000-0000-0000-0000-000000000004';  -- finance
