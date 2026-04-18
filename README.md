# IqmalrPedia

Go microservices e-commerce platform with 11 services, Kong API Gateway, and event-driven architecture.

## Architecture

```
Client → Kong Gateway (:8000) → Microservices → PostgreSQL / Redis / RabbitMQ / Elasticsearch
```

### Services

| Service | Port | Database | Description |
|---------|------|----------|-------------|
| auth | 8081 | auth_db | Registration, login, JWT, OAuth |
| user | 8082 | user_db | Profile, addresses, wishlists |
| vendor | 8083 | vendor_db | Stores, bank accounts, team |
| product | 8084 | product_db | Products, variants, reviews |
| search | 8085 | search_db + ES | Full-text search, suggestions |
| transaction | 8086 | transaction_db | Cart, checkout, orders, payments |
| shipping | 8087 | shipping_db | Shipping rates, tracking |
| promotion | 8088 | promotion_db | Coupons, flash sales, vendor vouchers |
| notification | 8089 | notification_db | Email, push, in-app notifications |
| admin | 8090 | admin_db | Admin dashboard, moderation |
| media | 3010 | media_db | Image/video upload, Cloudinary |

### Infrastructure

| Component | Port | Purpose |
|-----------|------|---------|
| Kong | 8000 | API Gateway |
| PostgreSQL | 5432 (internal) | Database |
| Redis | 6379 (internal) | Cache |
| RabbitMQ | 5672 / 15672 | Message broker / Management UI |
| Elasticsearch | 9200 (internal) | Search engine |
| Prometheus | 9090 | Metrics |
| Grafana | 3000 | Dashboards |
| Swagger UI | 8080 | API docs |

## Quick Start

See [docs/setup-guide.md](docs/setup-guide.md) for detailed instructions.

```bash
# 1. Clone
git clone <repo-url> && cd iqmalr-pedia

# 2. Start services (partial — hemat resource)
bash run.sh core          # infra + auth + user
bash run.sh catalog       # + vendor, product, search, media
bash run.sh transaction   # + transaction, shipping, promotion
bash run.sh full          # everything + monitoring

# 3. Seed data (242 vendors, 1600+ products)
bash run.sh seed

# 4. Test
curl http://localhost:8000/api/v1/products?limit=3

# 5. Stop
bash run.sh down
```

## API Access

All APIs go through Kong at `http://localhost:8000`.

```bash
# Login
curl -s -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"budi@example.com","password":"password123"}'

# Use token
curl http://localhost:8000/api/v1/products \
  -H "Authorization: Bearer <token>"
```

API docs: http://localhost:8080 (Swagger UI)

## Project Structure

```
iqmalr-pedia/
├── services/                    # 11 Go microservices
│   ├── auth-service/
│   ├── user-service/
│   ├── vendor-service/
│   ├── product-service/
│   ├── search-service/
│   ├── transaction-service/
│   ├── shipping-service/
│   ├── promotion-service/
│   ├── notification-service/
│   ├── admin-service/
│   └── media-service/
├── infrastructure/              # Docker, Kong, Prometheus, Grafana
├── iqmalr-pedia-docs/           # PRDs, API contracts, DB schemas
├── seed/                        # Data seeder (fixtures + scripts)
│   ├── run.sh                   # Main runner
│   ├── fixtures/                # JSON data files
│   └── steps/                   # Step scripts (01-07)
└── docker-compose.yml           # Full stack compose
```

## Documentation

| Doc | Path |
|-----|------|
| Setup Guide | [docs/setup-guide.md](docs/setup-guide.md) |
| API Contracts | `iqmalr-pedia-docs/api-contracts/` |
| Database Schemas | `iqmalr-pedia-docs/database-schema/` |
| PRD Milestones | `iqmalr-pedia-docs/prd-milestones/` |
| Seed Credentials | [seed/CREDENTIALS.md](seed/CREDENTIALS.md) |
