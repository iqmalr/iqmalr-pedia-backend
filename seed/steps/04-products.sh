# Step 4: Create products via API, then publish them.
# Reads from seed/fixtures/products/*.json and seed/fixtures/variants/*.json

PRODUCTS_DIR="$SEED_DIR/fixtures/products"
VARIANTS_DIR="$SEED_DIR/fixtures/variants"

# Get category IDs from DB (CATEGORY_IDS declared in run.sh)
while IFS='|' read -r slug cat_id; do
  slug=$(echo "$slug" | tr -d ' ')
  cat_id=$(echo "$cat_id" | tr -d ' ')
  [ -z "$slug" ] && continue
  CATEGORY_IDS["$slug"]="$cat_id"
done < <(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT slug, id FROM categories;" 2>/dev/null)

# --- Create products ---
created=0
published=0
total=0

for products_file in "$PRODUCTS_DIR"/products*.json; do
  [ ! -f "$products_file" ] && continue
  file_total=$(grep -c '"name"' "$products_file")
  total=$((total + file_total))

  while IFS= read -r line; do
    vendor_slug=$(echo "$line" | grep -o '"vendor_slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    cat_slug=$(echo "$line" | grep -o '"category_slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    name=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    slug=$(echo "$line" | grep -o '"slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    price=$(echo "$line" | grep -o '"price": *[0-9]*' | grep -o '[0-9]*$')
    weight=$(echo "$line" | grep -o '"weight": *[0-9.]*' | grep -o '[0-9.]*$')
    desc=$(echo "$line" | grep -o '"description": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    short_desc=$(echo "$line" | grep -o '"short_description": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    condition=$(echo "$line" | grep -o '"condition": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    sku=$(echo "$line" | grep -o '"sku": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')

    [ -z "$name" ] && continue

    email="vendor.${vendor_slug}@example.com"
    token="${TOKENS[$email]:-}"
    vendor_id="${VENDOR_IDS[$vendor_slug]:-}"
    category_id=""
    if [ -n "$cat_slug" ]; then
      category_id="${CATEGORY_IDS[$cat_slug]:-}"
    fi

    if [ -z "$token" ] || [ -z "$vendor_id" ]; then
      warn "Skipping $name — missing token or vendor_id for $vendor_slug"
      continue
    fi

    # Build request body
    body="{\"name\":\"$name\",\"slug\":\"$slug\",\"description\":\"$desc\",\"short_description\":\"$short_desc\",\"price\":$price,\"weight\":$weight,\"condition\":\"$condition\",\"sku\":\"$sku\",\"vendor_id\":\"$vendor_id\""
    if [ -n "$category_id" ]; then
      body="$body,\"category_id\":\"$category_id\""
    fi
    body="$body}"

    resp=$(api_post "$token" "/api/v1/products" "$body")
    product_id=$(echo "$resp" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

    # Log first 3 products for debugging
    if [ $created -lt 3 ] && [ -z "$product_id" ]; then
      warn "Product create failed: $name → $(echo "$resp" | head -c 200)"
    fi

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
  done < <(json_lines "$products_file")

  echo "  Processed $(basename "$products_file")"
done

ok "Products created ($created/$total), published ($published)"

# --- Create variants ---
variant_count=0
variant_total=0

for variants_file in "$VARIANTS_DIR"/variants*.json; do
  [ ! -f "$variants_file" ] && continue
  file_total=$(grep -c '"product_slug"' "$variants_file")
  variant_total=$((variant_total + file_total))

  while IFS= read -r line; do
    prod_slug=$(echo "$line" | grep -o '"product_slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    vname=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    vsku=$(echo "$line" | grep -o '"sku": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
    options=$(echo "$line" | grep -o '"options": *{[^}]*}' | sed 's/"options": *//')
    padj=$(echo "$line" | grep -o '"price_adjustment": *[0-9]*' | grep -o '[0-9]*$')
    stock=$(echo "$line" | grep -o '"stock_quantity": *[0-9]*' | grep -o '[0-9]*$')

    [ -z "$prod_slug" ] && continue

    product_id="${PRODUCT_IDS[$prod_slug]:-}"

    # Find vendor token for this product
    vendor_slug=""
    for pf in "$PRODUCTS_DIR"/products*.json; do
      vs=$(grep -l "\"$prod_slug\"" "$pf" 2>/dev/null | head -1)
      if [ -n "$vs" ]; then
        vendor_slug=$(grep "$prod_slug" "$pf" | grep -o '"vendor_slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
        break
      fi
    done

    email="vendor.${vendor_slug}@example.com"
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
  done < <(json_lines "$variants_file")

  echo "  Processed $(basename "$variants_file")"
done

ok "Variants created ($variant_count/$variant_total)"

# Wait for search index to update via RabbitMQ
echo "  Waiting 5s for search index update..."
sleep 5
