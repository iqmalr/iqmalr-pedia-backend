# IqmalrPedia Infrastructure & Service Registry

## Microservices
| Service | Port | DB | Status |
|---|---|---|---|
| auth-service | 8081 | auth_db | Done |
| user-service | 8082 | user_db | Done |
| vendor-service | 8083 | vendor_db | Done |
| product-service | 8084 | product_db | Done |
| search-service | 8085 | Elasticsearch | Done |
| transaction-service | 8086 | transaction_db | Done |
| shipping-service | 8087 | shipping_db | Pending (M5) |
| promotion-service | 8088 | promotion_db | Pending (M5) |
| notification-service | 8089 | notification_db | Pending (M5) |
| media-service | 8090 | media_db | Pending |

## Milestones
M1: auth, user | M2: vendor, product, media | M3: search | M4: transaction | M5: shipping, promotion, notification | M6: admin/reporting | M7: external integrations | M8: polish & deploy

## Tech Stack
- **Language**: Go 1.22+, Gin, GORM/pgx
- **Database**: PostgreSQL (per-service, never shared)
- **Cache**: Redis
- **Search**: Elasticsearch
- **Messaging**: RabbitMQ (durable queues, manual acks, DLQ)
- **Gateway**: Kong (`infrastructure/docker/kong/kong.yml`)
- **Payment**: Stripe | **Shipping**: FedEx | **Media**: Cloudinary | **Email**: SendGrid | **SMS**: Twilio | **Push**: Firebase
- **DI**: Google Wire | **Logging**: Zap | **Auth**: JWT
- **Containers**: Docker Compose (root + `infrastructure/docker/`)
- **Deploy**: K3s on VPS, GitHub Actions → ghcr.io
- **Frontend**: 3 Next.js apps (Customer :3000, Vendor :3001, Admin :3002)

## Inter-Service Communication
- **Sync REST**: stock reservation, user/vendor validation, with timeouts + retries + circuit-breaker
- **Async RabbitMQ events**:
  - `order.created` → Notification, Product (stock), Vendor
  - `order.paid` → Notification, Product, Vendor, Shipping
  - `product.created/updated` → Search (ES indexing)
  - `user.registered` → Notification, User

## Documentation Map
- PRD: `iqmalr-pedia-docs/prd-milestones/M{n}-*.md`
- API contracts (SOURCE OF TRUTH): `iqmalr-pedia-docs/api-contracts/{nn}-{service}-api.md`
- DB schemas: `iqmalr-pedia-docs/database-schema/{nn}-{service}-database.md`
- Sequence diagrams: `iqmalr-pedia-docs/sequence-diagrams/`
- Architecture: `iqmalr-pedia-docs/00-architecture-overview.md`
- ADRs: `iqmalr-pedia-docs/01-architecture-decision-records.md`
