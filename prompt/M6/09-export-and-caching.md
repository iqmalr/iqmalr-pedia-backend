# Task 09 — Export & Cache Layer

## Export endpoint
`GET /api/v1/admin/reports/export?type=sales&format=csv&from=&to=&...`

- `type`: sales | orders | financial | vendors | customers | promotions
- `format`: csv | xlsx
- Permission: matches the source report permission
- Streams response (Content-Disposition: attachment)

## Implementation
- CSV: stdlib `encoding/csv` streamed to `gin.Context.Writer`
- XLSX: `github.com/xuri/excelize/v2`
- For datasets > 10k rows: write to temp file then stream, do NOT buffer in memory
- All exports audit-logged with row count and filters

## Cache layer (shared)
Add `internal/cache/` package in admin-service:
```go
type Cache interface {
    Get(ctx, key string, dest any) (bool, error)
    Set(ctx, key string, val any, ttl time.Duration) error
    Delete(ctx, key string) error
}
```
Redis-backed implementation. Used by dashboard (task 02) and reports (task 07/08).

## Cache keys convention
- `admin:dashboard:v1` (TTL 60s)
- `admin:report:<type>:<hash>` (TTL 3600s)
- `admin:vendor:list:<hash>` (TTL 300s)

## Acceptance
- 50k-row CSV export streams without OOM
- xlsx export opens in Excel without warnings
- Cache hit rate measurable via Redis INFO stats
- Audit log shows export action with `rows_exported` field
