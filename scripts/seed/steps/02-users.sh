# Step 2: Register users via API, verify via DB, login to get tokens.

PASSWORD="Seeder1234!"
USERS=(
  "admin@iqmalrpedia.com|Admin IqmalrPedia"
  "budi@example.com|Budi Santoso"
  "siti@example.com|Siti Rahayu"
  "andi@example.com|Andi Pratama"
  "dewi@example.com|Dewi Lestari"
  "riko@example.com|Riko Firmansyah"
  "vendor.elektronik@example.com|Jaya Electronics"
  "vendor.fashion@example.com|Fashion House"
  "vendor.dapur@example.com|Dapur Nusantara"
)

success=0
for entry in "${USERS[@]}"; do
  IFS='|' read -r email name <<< "$entry"
  if register_and_login "$email" "$PASSWORD" "$name"; then
    success=$((success + 1))
  fi
done

# Set admin role directly in DB (register creates customer role by default)
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "UPDATE users SET role = 'admin' WHERE email = 'admin@iqmalrpedia.com';" > /dev/null 2>&1

# Re-login admin to get token with admin role
register_and_login "admin@iqmalrpedia.com" "$PASSWORD" "Admin IqmalrPedia" || true

ok "Users registered and logged in ($success/${#USERS[@]})"
