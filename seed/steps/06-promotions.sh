# Step 6: Create coupons and banners via API (admin token).

PROMOTIONS_JSON="$SEED_DIR/fixtures/promotions.json"
admin_token="${TOKENS[admin@iqmalrpedia.com]:-}"

if [ -z "$admin_token" ]; then
  warn "No admin token, skipping promotions"
  return 0
fi

# Coupons
coupon_count=0
while IFS= read -r line; do
  code=$(echo "$line" | grep -o '"code":"[^"]*"' | cut -d'"' -f4)
  name=$(echo "$line" | grep -o '"name":"[^"]*"' | head -1 | cut -d'"' -f4)
  desc=$(echo "$line" | grep -o '"description":"[^"]*"' | cut -d'"' -f4)
  type=$(echo "$line" | grep -o '"type":"[^"]*"' | cut -d'"' -f4)
  value=$(echo "$line" | grep -o '"value":[0-9.]*' | cut -d':' -f2)
  max_discount=$(echo "$line" | grep -o '"max_discount":[0-9.]*' | cut -d':' -f2)
  min_purchase=$(echo "$line" | grep -o '"min_purchase":[0-9.]*' | cut -d':' -f2)
  usage_limit=$(echo "$line" | grep -o '"usage_limit":[0-9]*' | cut -d':' -f2)
  usage_per_user=$(echo "$line" | grep -o '"usage_per_user":[0-9]*' | cut -d':' -f2)
  start_date=$(echo "$line" | grep -o '"start_date":"[^"]*"' | cut -d'"' -f4)
  end_date=$(echo "$line" | grep -o '"end_date":"[^"]*"' | cut -d'"' -f4)

  [ -z "$code" ] && continue

  body="{\"code\":\"$code\",\"name\":\"$name\",\"description\":\"$desc\",\"type\":\"$type\",\"value\":$value,\"min_purchase\":$min_purchase,\"usage_limit\":$usage_limit,\"usage_per_user\":$usage_per_user,\"start_date\":\"$start_date\",\"end_date\":\"$end_date\",\"is_active\":true"
  if [ -n "$max_discount" ]; then
    body="$body,\"max_discount\":$max_discount"
  fi
  body="$body}"

  resp=$(api_post "$admin_token" "/api/v1/promotions" "$body")
  ok_flag=$(echo "$resp" | grep -o '"success":true' || true)
  if [ -n "$ok_flag" ]; then
    coupon_count=$((coupon_count + 1))
  fi
done < <(cat "$PROMOTIONS_JSON" | grep -A50 '"coupons"' | tr -d '\n' | grep -oP '\{[^{}]+\}')

# Banners
banner_count=0
while IFS= read -r line; do
  title=$(echo "$line" | grep -o '"title":"[^"]*"' | cut -d'"' -f4)
  image_url=$(echo "$line" | grep -o '"image_url":"[^"]*"' | cut -d'"' -f4)
  link_url=$(echo "$line" | grep -o '"link_url":"[^"]*"' | cut -d'"' -f4)
  position=$(echo "$line" | grep -o '"position":"[^"]*"' | cut -d'"' -f4)
  start_date=$(echo "$line" | grep -o '"start_date":"[^"]*"' | cut -d'"' -f4)
  end_date=$(echo "$line" | grep -o '"end_date":"[^"]*"' | cut -d'"' -f4)

  [ -z "$title" ] && continue

  resp=$(api_post "$admin_token" "/api/v1/banners" \
    "{\"title\":\"$title\",\"image_url\":\"$image_url\",\"link_url\":\"$link_url\",\"position\":\"$position\",\"is_active\":true,\"start_date\":\"$start_date\",\"end_date\":\"$end_date\"}")
  ok_flag=$(echo "$resp" | grep -o '"success":true' || true)
  if [ -n "$ok_flag" ]; then
    banner_count=$((banner_count + 1))
  fi
done < <(cat "$PROMOTIONS_JSON" | grep -A50 '"banners"' | tr -d '\n' | grep -oP '\{[^{}]+\}')

ok "Promotions created ($coupon_count coupons, $banner_count banners)"
