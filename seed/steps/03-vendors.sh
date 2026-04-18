# Step 3: Create vendor stores via API.
# Reads from seed/fixtures/vendors.json

VENDORS_JSON="$SEED_DIR/fixtures/vendors.json"

count=0
total=$(grep -c '"slug"' "$VENDORS_JSON")

while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"owner_email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  store_name=$(echo "$line" | grep -o '"store_name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  slug=$(echo "$line" | grep -o '"slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  desc=$(echo "$line" | grep -o '"description": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  city=$(echo "$line" | grep -o '"city": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')

  [ -z "$slug" ] && continue

  token="${TOKENS[$email]:-}"
  if [ -z "$token" ]; then
    warn "No token for $email, skipping vendor $slug"
    continue
  fi

  # API expects: name (required), contact_email (required), description, city
  resp=$(api_post "$token" "/api/v1/vendors" \
    "{\"name\":\"$store_name\",\"contact_email\":\"$email\",\"description\":\"$desc\",\"city\":\"$city\"}")

  vendor_id=$(echo "$resp" | grep -o '"id": *"[^"]*"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/')
  if [ -n "$vendor_id" ]; then
    VENDOR_IDS["$slug"]="$vendor_id"
    count=$((count + 1))
  else
    # Maybe already exists — try listing
    list_resp=$(api_get "$token" "/api/v1/vendors")
    vendor_id=$(echo "$list_resp" | grep -o '"id": *"[^"]*"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/')
    if [ -n "$vendor_id" ]; then
      VENDOR_IDS["$slug"]="$vendor_id"
      count=$((count + 1))
    else
      warn "Failed to create vendor $store_name"
    fi
  fi
done < <(json_lines "$VENDORS_JSON")

ok "Vendor stores created ($count/$total)"
