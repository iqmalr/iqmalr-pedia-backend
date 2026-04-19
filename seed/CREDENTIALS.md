# Seeder Credentials

All seeded accounts use the same password: `password123`

## How to Run

```bash
# 1. Start services
docker compose up -d --build

# 2. Run Go seeder
cd seed/cmd/seeder && go run . -fixtures ../../fixtures

# Or via run.sh
bash run.sh seed

# Start from specific step (e.g., skip users)
cd seed/cmd/seeder && go run . -fixtures ../../fixtures -start 4

# With more concurrent workers (default 10)
cd seed/cmd/seeder && go run . -fixtures ../../fixtures -workers 20
```

## Steps

| Step | Description | Data |
|------|-------------|------|
| 1 | Categories | 72 (4 levels) |
| 2 | Users | 2,943 (1 admin + 2,700 customer + 242 vendor) |
| 3 | Vendors | 242 stores |
| 4 | Products | ~1,700 products |
| 5 | Variants | ~5,200 variants |
| 6 | Promotions | 3 coupons + 2 banners |
| 7 | Vendor Vouchers | ~168 vouchers |
| 8 | Transactions | ~3,530 orders |
| 9 | Reviews | ~3,010 reviews |

## Generate Fixture Data

```bash
# Regenerate vendors.json from product fixtures
bash seed/scripts/extract-vendors.sh

# Regenerate product-variant reference files (for AI prompts)
bash seed/scripts/generate-reference.sh

# Regenerate transactions from product+variant data
go run seed/scripts/generate-transactions.go

# Regenerate reviews from product+transaction data
go run seed/scripts/generate-reviews.go
```

## Accounts

| Role | Email Pattern | Count |
|------|---------------|-------|
| Admin | admin@iqmalrpedia.com | 1 |
| Customer | customer{1-2700}@example.com | 2,700 |
| Vendor | vendor.{slug}@example.com | 242 |

Password: `password123`
