# Step 5: Add product reviews via API.

REVIEWS_JSON="$SEED_DIR/fixtures/reviews.json"
count=0
total=$(grep -c '"product_slug"' "$REVIEWS_JSON")

while IFS= read -r line; do
  product_slug=$(echo "$line" | grep -o '"product_slug":"[^"]*"' | cut -d'"' -f4)
  reviewer_email=$(echo "$line" | grep -o '"reviewer_email":"[^"]*"' | cut -d'"' -f4)
  rating=$(echo "$line" | grep -o '"rating":[0-9]*' | cut -d':' -f2)
  title=$(echo "$line" | grep -o '"title":"[^"]*"' | cut -d'"' -f4)
  comment=$(echo "$line" | grep -o '"comment":"[^"]*"' | cut -d'"' -f4)

  [ -z "$product_slug" ] && continue

  token="${TOKENS[$reviewer_email]:-}"
  product_id="${PRODUCT_IDS[$product_slug]:-}"

  if [ -z "$token" ] || [ -z "$product_id" ]; then
    continue
  fi

  resp=$(api_post "$token" "/api/v1/products/$product_id/reviews" \
    "{\"rating\":$rating,\"title\":\"$title\",\"comment\":\"$comment\"}")

  review_ok=$(echo "$resp" | grep -o '"success":true' || true)
  if [ -n "$review_ok" ]; then
    count=$((count + 1))
  fi
done < <(cat "$REVIEWS_JSON" | tr -d '\n' | sed 's/},{/}\n{/g' | sed 's/^\[{/{/' | sed 's/}]$/}/')

ok "Reviews added ($count/$total)"
