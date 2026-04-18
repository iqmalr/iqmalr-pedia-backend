# Step 2: Register users via API, verify via DB, login to get tokens.
# Reads from seed/fixtures/users.json
# PASSWORD and register_and_login are defined in run.sh

USERS_JSON="$SEED_DIR/fixtures/users.json"

success=0
total=$(grep -c '"email"' "$USERS_JSON")

while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  name=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')

  [ -z "$email" ] && continue

  if register_and_login "$email" "$PASSWORD" "$name"; then
    success=$((success + 1))
  fi
done < <(json_lines "$USERS_JSON")

# Set admin role directly in DB
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET role = 'admin' WHERE email = 'admin@iqmalrpedia.com';" > /dev/null 2>&1

# Set vendor role for all vendor.* emails
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET role = 'vendor' WHERE email LIKE 'vendor.%@example.com';" > /dev/null 2>&1

# Re-login admin and all vendors to get tokens with correct role
register_and_login "admin@iqmalrpedia.com" "$PASSWORD" "Admin IqmalrPedia" || true

# Re-login vendors to get tokens with vendor role
relogin_count=0
while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  name=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  role=$(echo "$line" | grep -o '"role": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  [ "$role" != "vendor" ] && continue
  [ -z "$email" ] && continue
  if register_and_login "$email" "$PASSWORD" "$name"; then
    relogin_count=$((relogin_count + 1))
  fi
done < <(json_lines "$USERS_JSON")
info "Re-logged $relogin_count vendors with vendor role"

ok "Users registered and logged in ($success/$total)"
