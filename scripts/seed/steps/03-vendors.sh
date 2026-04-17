# Step 3: Create vendor stores via API.

VENDORS=(
  "vendor.elektronik@example.com|Toko Elektronik Jaya|toko-elektronik-jaya|Toko elektronik terlengkap dengan harga terjangkau|Jakarta|DKI Jakarta"
  "vendor.fashion@example.com|Fashion House ID|fashion-house-id|Fashion brand lokal dengan kualitas premium|Bandung|Jawa Barat"
  "vendor.dapur@example.com|Dapur Nusantara|dapur-nusantara|Produk kuliner nusantara dan peralatan dapur berkualitas|Surabaya|Jawa Timur"
)

count=0
for entry in "${VENDORS[@]}"; do
  IFS='|' read -r email store_name slug desc city province <<< "$entry"
  token="${TOKENS[$email]:-}"
  if [ -z "$token" ]; then
    warn "No token for $email, skipping vendor"
    continue
  fi

  resp=$(api_post "$token" "/api/v1/vendors" \
    "{\"store_name\":\"$store_name\",\"slug\":\"$slug\",\"description\":\"$desc\",\"city\":\"$city\",\"province\":\"$province\"}")

  vendor_id=$(echo "$resp" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
  if [ -n "$vendor_id" ]; then
    VENDOR_IDS["$slug"]="$vendor_id"
    count=$((count + 1))
  else
    # Maybe already exists — try to get it
    list_resp=$(api_get "$token" "/api/v1/vendors/slug/$slug")
    vendor_id=$(echo "$list_resp" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ -n "$vendor_id" ]; then
      VENDOR_IDS["$slug"]="$vendor_id"
      count=$((count + 1))
    else
      warn "Failed to create vendor $store_name"
    fi
  fi
done

ok "Vendor stores created ($count/${#VENDORS[@]})"
