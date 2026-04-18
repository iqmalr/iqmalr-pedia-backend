# Step 7: Verify seed data by hitting key endpoints.

echo ""
echo "  Verifying endpoints..."

# Products
prod_resp=$(curl -s "$BASE_URL/api/v1/products?limit=1")
prod_total=$(echo "$prod_resp" | grep -o '"total":[0-9]*' | head -1 | cut -d':' -f2)
echo "  Products: ${prod_total:-0} total"

# Categories
cat_resp=$(curl -s "$BASE_URL/api/v1/products/categories" 2>/dev/null || curl -s "$BASE_URL/api/v1/categories" 2>/dev/null || echo "{}")
cat_count=$(echo "$cat_resp" | grep -o '"id"' | wc -l)
echo "  Categories: ${cat_count:-0}"

# Vendors
vendor_token="${TOKENS[vendor.elektronik@example.com]:-}"
if [ -n "$vendor_token" ]; then
  vendor_resp=$(api_get "$vendor_token" "/api/v1/vendors?limit=1")
  vendor_total=$(echo "$vendor_resp" | grep -o '"total":[0-9]*' | head -1 | cut -d':' -f2)
  echo "  Vendors: ${vendor_total:-0} total"
fi

# Search
search_resp=$(curl -s "$BASE_URL/api/v1/search?q=laptop&limit=1")
search_ok=$(echo "$search_resp" | grep -o '"success":true' || true)
if [ -n "$search_ok" ]; then
  search_hits=$(echo "$search_resp" | grep -o '"total":[0-9]*' | head -1 | cut -d':' -f2)
  echo "  Search 'laptop': ${search_hits:-0} results"
else
  echo "  Search: not available (ES index may still be updating)"
fi

# Login check
login_resp=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"budi@example.com","password":"password123"}')
login_ok=$(echo "$login_resp" | grep -o '"success":true' || true)
if [ -n "$login_ok" ]; then
  echo "  Login (budi@example.com): OK"
else
  echo "  Login (budi@example.com): FAILED"
fi

ok "Verification complete"
