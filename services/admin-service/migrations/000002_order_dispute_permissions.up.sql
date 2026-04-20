-- Add orders.refund, disputes.view, disputes.resolve permissions where missing.
--
-- admin role (00000000-0000-0000-0000-000000000002):
--   Already has orders.* wildcard which covers orders.refund and disputes.*.
--   Append explicit permissions for clarity; JSON array deduplication is not needed
--   since RequirePermission checks exact match OR wildcard match against each element.
--
-- finance role (00000000-0000-0000-0000-000000000004):
--   Needs orders.refund.
--
-- support role (00000000-0000-0000-0000-000000000005):
--   Already has disputes.* — no change required.
--
-- moderator role (00000000-0000-0000-0000-000000000003):
--   No change — moderators do not manage orders or disputes.

UPDATE admin_roles
SET permissions = permissions || '["orders.refund","disputes.view","disputes.resolve"]'::jsonb
WHERE id = '00000000-0000-0000-0000-000000000002';  -- admin

UPDATE admin_roles
SET permissions = permissions || '["orders.refund"]'::jsonb
WHERE id = '00000000-0000-0000-0000-000000000004';  -- finance
