# Step 2: Register users via API, verify via DB, login to get tokens.
# Reads from seed/fixtures/users.json

USERS_JSON="$SEED_DIR/fixtures/users.json"
PASSWORD="password123"

success=0
total=$(grep -c '"email"' "$USERS_JSON")

while IFS= read -r line; do
  email=$(echo "$line" | grep -o '"email": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
  name=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')

  [ -z "$email" ] && continue

  if register_and_login "$email" "$PASSWORD" "$name"; then
    success=$((success + 1))
  fi
done < <(cat "$USERS_JSON" | tr -d '\n' | sed 's/},{/}\n{/g' | sed 's/^\[{/{/' | sed 's/}]$/}/')

# Set admin role directly in DB
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET role = 'admin' WHERE email = 'admin@iqmalrpedia.com';" > /dev/null 2>&1

# Re-login admin to get token with admin role
register_and_login "admin@iqmalrpedia.com" "$PASSWORD" "Admin IqmalrPedia" || true

ok "Users registered and logged in ($success/$total)"
