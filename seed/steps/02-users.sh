# Step 2: Register users via API, verify via DB, login to get tokens.
# PASSWORD, register_and_login, json_lines defined in run.sh

USERS_JSON="$SEED_DIR/fixtures/users.json"
total=$(grep -c '"email"' "$USERS_JSON")

# Phase 1: Register all users (login skipped for now)
info "Registering $total users..."
reg_count=0
while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  name=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  [ -z "$email" ] && continue

  local_resp=""
  for attempt in 1 2 3; do
    local_resp=$(curl -s --max-time 15 -X POST "${BASE_URL}/api/v1/auth/register" \
      -H "Content-Type: application/json" \
      -d "{\"email\":\"$email\",\"password\":\"$PASSWORD\",\"confirm_password\":\"$PASSWORD\",\"full_name\":\"$name\"}" 2>/dev/null || echo "{}")
    if echo "$local_resp" | grep -q '"success":true\|CONFLICT'; then
      reg_count=$((reg_count + 1))
      break
    fi
    sleep 1
  done
  # Small delay every 20 users to avoid overwhelming auth-service
  if [ $((reg_count % 20)) -eq 0 ] && [ $reg_count -gt 0 ]; then
    sleep 1
  fi
done < <(json_lines "$USERS_JSON")
info "Registered $reg_count/$total"

# Phase 2: Bulk verify + set roles via SQL (single DB call each)
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET is_verified = true WHERE is_verified = false;" > /dev/null 2>&1
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET role = 'admin' WHERE email = 'admin@iqmalrpedia.com';" > /dev/null 2>&1
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET role = 'vendor' WHERE email LIKE 'vendor.%@example.com';" > /dev/null 2>&1
info "Verified all users + set roles"

# Phase 3: Login all users to get tokens
info "Logging in all users..."
login_count=0
while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  [ -z "$email" ] && continue

  local resp token
  for attempt in 1 2 3; do
    resp=$(curl -s --max-time 15 -X POST "${BASE_URL}/api/v1/auth/login" \
      -H "Content-Type: application/json" \
      -d "{\"email\":\"$email\",\"password\":\"$PASSWORD\"}" 2>/dev/null || echo "{}")
    token=$(echo "$resp" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)
    if [ -n "$token" ]; then
      TOKENS["$email"]="$token"
      login_count=$((login_count + 1))
      break
    fi
    sleep 0.3
  done
done < <(json_lines "$USERS_JSON")

ok "Users: registered $reg_count, logged in $login_count/$total"
