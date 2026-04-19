#!/usr/bin/env bash
# Quick test: 1 user → 1 vendor → 1 product → 1 variant
set +e
BASE_URL="${BASE_URL:-http://localhost:8000}"

echo "=== Test Seed: 1 product flow ==="
echo ""

# 1. Register
echo "[1] Register user..."
resp=$(curl -s --max-time 15 -X POST "${BASE_URL}/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"email":"vendor.test-one@example.com","password":"password123","confirm_password":"password123","full_name":"Test One Vendor"}')
echo "  Register: $(echo "$resp" | grep -o '"success":[^,]*\|"code":"[^"]*"')"

# 2. Verify + set vendor role
echo "[2] Verify + set vendor role..."
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET is_verified = true, role = 'vendor' WHERE email = 'vendor.test-one@example.com';" 2>&1 | grep -v "^$"

# 3. Login
echo "[3] Login..."
resp=$(curl -s --max-time 15 -X POST "${BASE_URL}/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"vendor.test-one@example.com","password":"password123"}')
TOKEN=$(echo "$resp" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)
echo "  Token: ${TOKEN:0:30}..."
if [ -z "$TOKEN" ]; then
  echo "  FAILED: $(echo "$resp" | head -c 300)"
  exit 1
fi

# 4. Create vendor
echo "[4] Create vendor..."
resp=$(curl -s --max-time 15 -X POST "${BASE_URL}/api/v1/vendors" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Test One Store","contact_email":"vendor.test-one@example.com","description":"Test store","city":"Jakarta"}')
echo "  Vendor: $(echo "$resp" | head -c 300)"
VENDOR_ID=$(echo "$resp" | grep -o '"id": *"[^"]*"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/')

# If already exists, get vendor ID from DB
if [ -z "$VENDOR_ID" ]; then
  USER_ID=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -t -c \
    "SELECT id FROM users WHERE email = 'vendor.test-one@example.com';" 2>/dev/null | tr -d ' ')
  VENDOR_ID=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d vendor_db -t -c \
    "SELECT id FROM vendor_stores WHERE owner_id = '$USER_ID' LIMIT 1;" 2>/dev/null | tr -d ' ')
  echo "  Vendor ID (from DB): $VENDOR_ID"
else
  echo "  Vendor ID: $VENDOR_ID"
fi

# 4b. Approve vendor
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d vendor_db -c \
  "UPDATE vendor_stores SET status = 'active', verification_status = 'approved' WHERE id = '$VENDOR_ID';" > /dev/null 2>&1
echo "  Approved vendor"

# 5. Get category ID
echo "[5] Get category..."
CAT_ID=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT id FROM categories WHERE slug = 'casual-shirts' LIMIT 1;" 2>/dev/null | tr -d ' ')
echo "  Category ID (casual-shirts): ${CAT_ID:-NOT FOUND}"

# 6. Create product
echo "[6] Create product..."
body="{\"name\":\"Test Polo Shirt\",\"slug\":\"test-polo-shirt\",\"description\":\"Test product\",\"short_description\":\"Test\",\"price\":100000,\"weight\":0.3,\"condition\":\"new\",\"sku\":\"TEST-001\",\"vendor_id\":\"$VENDOR_ID\""
if [ -n "$CAT_ID" ]; then
  body="$body,\"category_id\":\"$CAT_ID\""
fi
body="$body}"

resp=$(curl -s --max-time 15 -X POST "${BASE_URL}/api/v1/products" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$body")
echo "  Product: $(echo "$resp" | head -c 300)"
PRODUCT_ID=$(echo "$resp" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
echo "  Product ID: $PRODUCT_ID"

if [ -z "$PRODUCT_ID" ]; then
  echo "  FAILED to create product"
  exit 1
fi

# 7. Publish product
echo "[7] Publish product..."
resp=$(curl -s --max-time 15 -X PUT "${BASE_URL}/api/v1/products/$PRODUCT_ID/publish" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{}')
echo "  Publish: $(echo "$resp" | grep -o '"success":[^,]*')"

# 8. Create variant
echo "[8] Create variant..."
resp=$(curl -s --max-time 15 -X POST "${BASE_URL}/api/v1/products/$PRODUCT_ID/variants" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Size M","sku":"TEST-001-M","options":{"size":"M"},"price_adjustment":0,"stock_quantity":25}')
echo "  Variant: $(echo "$resp" | head -c 300)"

echo ""
echo "=== Done ==="
