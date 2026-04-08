# Agent Memory Index

- [User Role](user_role.md) — Go backend engineer building IqmalrPedia; comfortable with service architecture decisions
- [Admin Service Bootstrap](project_admin_service.md) — Key decisions made during admin-service bootstrap (M6 task 01)
- [Internal Stats Endpoints](project_internal_stats_endpoints.md) — /internal/* stats endpoints added to 4 services for M6 admin dashboard (task 02)
- [Vendor Management Wave 1](project_vendor_management.md) — M6 task 04: verification_status column, state-machine transitions, new internal endpoints
- [Product Moderation](project_product_moderation.md) — M6 task 05: moderation_status on products, product_reports table, 4 internal endpoints, admin proxy layer
- [Order Management](project_order_management.md) — M6 task 06: disputes table (now 000003), Stripe refund, admin order/dispute endpoints, new permissions migration 000002
- [TX Service Migrate Conversion](project_tx_migrate_conversion.md) — AutoMigrate→golang-migrate, migration numbering state, FK judgment calls, table name gotcha
- [Sales & Financial Reports](project_reports_task07.md) — M6 task 07: 3 report endpoints, category filter decision, vendor tier TODO, cache/bypass rules, migration numbers
- [Vendor & Customer Reports](project_vendor_customer_reports_task08.md) — M6 task 08: vendor/customer/promotion reports, retention cohort split, stubs, fan-out pattern
- [Export & Cache Layer](project_export_cache_task09.md) — M6 task 09: CSV/XLSX export endpoint, Cache.DeleteByPrefix, vendor list caching with invalidation
- [Admin Users & RBAC](project_admin_rbac_task10.md) — M6 task 10: HasPermission domain fn, 307 tests across service/handler/middleware
