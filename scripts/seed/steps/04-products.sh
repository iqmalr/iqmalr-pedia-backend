# Step 4: Create products via API, then publish them.

PRODUCTS_JSON="$SEED_DIR/fixtures/products.json"

# Map vendor slugs to owner emails for token lookup
declare -A VENDOR_EMAILS
VENDOR_EMAILS["toko-elektronik-jaya"]="vendor.elektronik@example.com"
VENDOR_EMAILS["fashion-house-id"]="vendor.fashion@example.com"
VENDOR_EMAILS["dapur-nusantara"]="vendor.dapur@example.com"

# Get category IDs from DB
while IFS='|' read -r slug cat_id; do
  slug=$(echo "$slug" | tr -d ' ')
  cat_id=$(echo "$cat_id" | tr -d ' ')
  CATEGORY_IDS["$slug"]="$cat_id"
done < <(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT slug, id FROM categories;" 2>/dev/null)

created=0
published=0
total=$(grep -c '"name"' "$PRODUCTS_JSON")

# Parse products from JSON (line-by-line grep approach for portability)
while IFS= read -r line; do
  # Extract fields
  vendor_slug=$(echo "$line" | grep -o '"vendor_slug":"[^"]*"' | cut -d'"' -f4)
  cat_slug=$(echo "$line" | grep -o '"category_slug":"[^"]*"' | cut -d'"' -f4)
  name=$(echo "$line" | grep -o '"name":"[^"]*"' | cut -d'"' -f4)
  slug=$(echo "$line" | grep -o '"slug":"[^"]*"' | cut -d'"' -f4)
  price=$(echo "$line" | grep -o '"price":[0-9]*' | cut -d':' -f2)
  weight=$(echo "$line" | grep -o '"weight":[0-9.]*' | cut -d':' -f2)
  desc=$(echo "$line" | grep -o '"description":"[^"]*"' | cut -d'"' -f4)
  short_desc=$(echo "$line" | grep -o '"short_description":"[^"]*"' | cut -d'"' -f4)
  condition=$(echo "$line" | grep -o '"condition":"[^"]*"' | cut -d'"' -f4)
  sku=$(echo "$line" | grep -o '"sku":"[^"]*"' | cut -d'"' -f4)

  [ -z "$name" ] && continue

  email="${VENDOR_EMAILS[$vendor_slug]:-}"
  token="${TOKENS[$email]:-}"
  vendor_id="${VENDOR_IDS[$vendor_slug]:-}"
  category_id="${CATEGORY_IDS[$cat_slug]:-}"

  if [ -z "$token" ] || [ -z "$vendor_id" ]; then
    warn "Skipping $name — missing token or vendor_id"
    continue
  fi

  # Create product
  image_url="https://picsum.photos/seed/$slug/800/800"
  body="{\"name\":\"$name\",\"slug\":\"$slug\",\"description\":\"$desc\",\"short_description\":\"$short_desc\",\"price\":$price,\"weight\":$weight,\"condition\":\"$condition\",\"sku\":\"$sku\",\"vendor_id\":\"$vendor_id\""
  if [ -n "$category_id" ]; then
    body="$body,\"category_id\":\"$category_id\""
  fi
  body="$body}"

  resp=$(api_post "$token" "/api/v1/products" "$body")
  product_id=$(echo "$resp" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

  if [ -n "$product_id" ]; then
    PRODUCT_IDS["$slug"]="$product_id"
    created=$((created + 1))

    # Publish the product
    pub_resp=$(api_put "$token" "/api/v1/products/$product_id/publish" '{}')
    pub_ok=$(echo "$pub_resp" | grep -o '"success":true' || true)
    if [ -n "$pub_ok" ]; then
      published=$((published + 1))
    fi
  else
    # Maybe already exists
    get_resp=$(api_get "$token" "/api/v1/products/slug/$slug")
    existing_id=$(echo "$get_resp" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ -n "$existing_id" ]; then
      PRODUCT_IDS["$slug"]="$existing_id"
      created=$((created + 1))
      published=$((published + 1))
    fi
  fi
done < <(cat "$PRODUCTS_JSON" | tr -d '\n' | sed 's/},{/}\n{/g' | sed 's/^\[{/{/' | sed 's/}]$/}/')

ok "Products created ($created/$total), published ($published)"

# --- Create variants ---
VARIANTS_JSON="$SEED_DIR/fixtures/variants.json"
variant_count=0

while IFS= read -r line; do
  prod_slug=$(echo "$line" | grep -o '"product_slug":"[^"]*"' | cut -d'"' -f4)
  vname=$(echo "$line" | grep -o '"name":"[^"]*"' | cut -d'"' -f4)
  vsku=$(echo "$line" | grep -o '"sku":"[^"]*"' | cut -d'"' -f4)
  options=$(echo "$line" | grep -o '"options":{[^}]*}' | sed 's/"options"://')
  padj=$(echo "$line" | grep -o '"price_adjustment":[0-9]*' | cut -d':' -f2)
  stock=$(echo "$line" | grep -o '"stock_quantity":[0-9]*' | cut -d':' -f2)

  [ -z "$prod_slug" ] && continue

  product_id="${PRODUCT_IDS[$prod_slug]:-}"
  vendor_slug=""
  for vs in "toko-elektronik-jaya" "fashion-house-id" "dapur-nusantara"; do
    # Find which vendor owns this product by checking the products fixture
    if grep -q "\"$prod_slug\"" "$PRODUCTS_JSON" && grep -q "\"$vs\".*\"$prod_slug\"\|\"$prod_slug\".*\"$vs\"" "$PRODUCTS_JSON" 2>/dev/null; then
      vendor_slug="$vs"
      break
    fi
  done
  # Simpler: find vendor from product fixture line
  vendor_slug=$(grep "$prod_slug" "$PRODUCTS_JSON" | grep -o '"vendor_slug":"[^"]*"' | cut -d'"' -f4)
  email="${VENDOR_EMAILS[$vendor_slug]:-}"
  token="${TOKENS[$email]:-}"

  if [ -z "$token" ] || [ -z "$product_id" ]; then
    continue
  fi

  resp=$(api_post "$token" "/api/v1/products/$product_id/variants" \
    "{\"name\":\"$vname\",\"sku\":\"$vsku\",\"options\":$options,\"price_adjustment\":${padj:-0},\"stock_quantity\":${stock:-10}}")

  ok_flag=$(echo "$resp" | grep -o '"success":true' || true)
  if [ -n "$ok_flag" ]; then
    variant_count=$((variant_count + 1))
  fi
done < <(cat "$VARIANTS_JSON" | tr -d '\n' | sed 's/},{/}\n{/g' | sed 's/^\[{/{/' | sed 's/}]$/}/')

ok "Variants created ($variant_count)"

# Wait for search index to update via RabbitMQ
echo "  Waiting 5s for search index update..."
sleep 5
