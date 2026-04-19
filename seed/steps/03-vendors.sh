# Step 3: Create vendor stores via API, then approve via DB.
# Reads from seed/fixtures/vendors.json

VENDORS_JSON="$SEED_DIR/fixtures/vendors.json"

count=0
total=$(grep -c '"slug"' "$VENDORS_JSON")

# Phase 1: Create vendors via API
info "Creating $total vendors..."
while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"owner_email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  store_name=$(echo "$line" | grep -o '"store_name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  desc=$(echo "$line" | grep -o '"description": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  city=$(echo "$line" | grep -o '"city": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')

  [ -z "$store_name" ] && continue

  token="${TOKENS[$email]:-}"
  if [ -z "$token" ]; then
    continue
  fi

  resp=$(api_post "$token" "/api/v1/vendors" \
    "{\"name\":\"$store_name\",\"contact_email\":\"$email\",\"description\":\"$desc\",\"city\":\"$city\"}")

  if echo "$resp" | grep -q '"success":true'; then
    count=$((count + 1))
  elif echo "$resp" | grep -q 'ALREADY_VENDOR'; then
    count=$((count + 1))
  else
    warn "Vendor create failed for $store_name: $(echo "$resp" | grep -o '"message":"[^"]*"' | head -1)"
  fi

  if [ $((count % 20)) -eq 0 ] && [ $count -gt 0 ]; then
    sleep 0.5
  fi
done < <(json_lines "$VENDORS_JSON")
info "Created/existing $count/$total vendors"

# Phase 2: Approve all pending vendors via DB
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d vendor_db -c \
  "UPDATE vendor_stores SET status = 'active', verification_status = 'approved' WHERE status = 'pending';" > /dev/null 2>&1
info "Approved all pending vendors"

# Phase 3: Build email→user_id map, then user_id→vendor_id map
declare -A EMAIL_TO_UID
while IFS='|' read -r email uid; do
  email=$(echo "$email" | tr -d ' ')
  uid=$(echo "$uid" | tr -d ' ')
  [ -z "$email" ] && continue
  EMAIL_TO_UID["$email"]="$uid"
done < <(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -t -c \
  "SELECT email, id FROM users WHERE email LIKE 'vendor.%@example.com';" 2>/dev/null)

declare -A UID_TO_VID
while IFS='|' read -r owner_id vid; do
  owner_id=$(echo "$owner_id" | tr -d ' ')
  vid=$(echo "$vid" | tr -d ' ')
  [ -z "$owner_id" ] && continue
  UID_TO_VID["$owner_id"]="$vid"
done < <(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d vendor_db -t -c \
  "SELECT owner_id, id FROM vendor_stores WHERE status = 'active';" 2>/dev/null)

# Map slug → vendor_id
while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"owner_email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  slug=$(echo "$line" | grep -o '"slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  [ -z "$slug" ] && continue
  uid="${EMAIL_TO_UID[$email]:-}"
  [ -z "$uid" ] && continue
  vid="${UID_TO_VID[$uid]:-}"
  [ -n "$vid" ] && VENDOR_IDS["$slug"]="$vid"
done < <(json_lines "$VENDORS_JSON")

ok "Vendor stores ready (${#VENDOR_IDS[@]} mapped)"
