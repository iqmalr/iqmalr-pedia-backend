#!/usr/bin/env bash
# =============================================================================
# extract-vendors.sh
#
# Extracts unique vendor slugs from seed/fixtures/products/*.json,
# generates seed/fixtures/vendors.json and updates seed/fixtures/users.json
# with corresponding vendor owner accounts.
#
# Usage:  bash seed/scripts/extract-vendors.sh
# =============================================================================
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
PRODUCTS_DIR="$REPO_ROOT/seed/fixtures/products"
OUTPUT_VENDORS="$REPO_ROOT/seed/fixtures/vendors.json"
OUTPUT_USERS="$REPO_ROOT/seed/fixtures/users.json"

# ---------------------------------------------------------------------------
# 1. Extract unique vendor slugs
# ---------------------------------------------------------------------------
echo "[1/3] Extracting vendor slugs from $PRODUCTS_DIR ..."

mapfile -t SLUG_ARRAY < <(
  grep -roh '"vendor_slug": *"[^"]*"' "$PRODUCTS_DIR" \
    | sed 's/.*"vendor_slug": *"\([^"]*\)".*/\1/' \
    | sort -u
)

TOTAL=${#SLUG_ARRAY[@]}
echo "      Found $TOTAL unique vendor slugs."

# ---------------------------------------------------------------------------
# 2. Helper functions
# ---------------------------------------------------------------------------
slug_to_name() {
  local slug="$1"
  local clean
  clean=$(echo "$slug" \
    | sed -E 's/-(indonesia|official|store|id)$//g' \
    | sed -E 's/-(indonesia|official|store|id)$//g')
  local name
  name=$(echo "$clean" | tr '-' ' ' | awk '{for(i=1;i<=NF;i++) $i=toupper(substr($i,1,1)) tolower(substr($i,2))}1')
  # Ensure name is at least 3 chars (API min validation)
  if [ ${#name} -lt 3 ]; then
    name=$(echo "$slug" | tr '-' ' ' | awk '{for(i=1;i<=NF;i++) $i=toupper(substr($i,1,1)) tolower(substr($i,2))}1')
  fi
  echo "$name"
}

slug_to_email() {
  echo "vendor.${1}@example.com"
}

CITIES=("Jakarta" "Bandung" "Surabaya" "Yogyakarta" "Medan" "Semarang" "Makassar" "Denpasar" "Malang" "Palembang" "Tangerang" "Bekasi" "Depok" "Bogor" "Solo")
PROVINCES=("DKI Jakarta" "Jawa Barat" "Jawa Timur" "DI Yogyakarta" "Sumatera Utara" "Jawa Tengah" "Sulawesi Selatan" "Bali" "Jawa Timur" "Sumatera Selatan" "Banten" "Jawa Barat" "Jawa Barat" "Jawa Barat" "Jawa Tengah")
BANKS=("BCA" "Mandiri" "BRI" "BNI" "CIMB Niaga" "Bank Permata" "Bank Danamon" "BSI")

# ---------------------------------------------------------------------------
# 3. Generate vendors.json
# ---------------------------------------------------------------------------
echo "[2/3] Generating $OUTPUT_VENDORS ..."

{
  echo "["
  for idx in "${!SLUG_ARRAY[@]}"; do
    slug="${SLUG_ARRAY[$idx]}"
    [ -z "$slug" ] && continue

    store_name=$(slug_to_name "$slug")
    email=$(slug_to_email "$slug")
    city="${CITIES[$((idx % ${#CITIES[@]}))]}"
    province="${PROVINCES[$((idx % ${#PROVINCES[@]}))]}"
    bank="${BANKS[$((idx % ${#BANKS[@]}))]}"
    acct_num=$(printf "%010d" $((1000000000 + idx * 7 + 3)))
    desc="Toko resmi $store_name di IqmalrPedia. Menyediakan produk berkualitas dengan harga terbaik."

    # comma handling: no comma after last entry
    comma=","
    if [ "$idx" -eq $((TOTAL - 1)) ]; then
      comma=""
    fi

    cat <<EOF
  {
    "owner_email": "$email",
    "store_name": "$store_name",
    "slug": "$slug",
    "description": "$desc",
    "city": "$city",
    "province": "$province",
    "bank_account": {
      "bank_name": "$bank",
      "account_number": "$acct_num",
      "account_holder": "PT $store_name"
    }
  }$comma
EOF
  done
  echo "]"
} > "$OUTPUT_VENDORS"

echo "      Wrote $TOTAL vendors to $OUTPUT_VENDORS"

# ---------------------------------------------------------------------------
# 4. Generate users.json
# ---------------------------------------------------------------------------
echo "[3/3] Generating $OUTPUT_USERS ..."

{
  cat <<'HEADER'
[
  {"email": "admin@iqmalrpedia.com", "name": "Admin IqmalrPedia", "role": "admin"},
  {"email": "budi@example.com", "name": "Budi Santoso", "role": "customer"},
  {"email": "siti@example.com", "name": "Siti Rahayu", "role": "customer"},
  {"email": "andi@example.com", "name": "Andi Pratama", "role": "customer"},
  {"email": "dewi@example.com", "name": "Dewi Lestari", "role": "customer"},
  {"email": "riko@example.com", "name": "Riko Firmansyah", "role": "customer"},
HEADER

  for idx in "${!SLUG_ARRAY[@]}"; do
    slug="${SLUG_ARRAY[$idx]}"
    [ -z "$slug" ] && continue
    email=$(slug_to_email "$slug")
    store_name=$(slug_to_name "$slug")
    comma=","
    if [ "$idx" -eq $((TOTAL - 1)) ]; then
      comma=""
    fi
    echo "  {\"email\": \"$email\", \"name\": \"$store_name\", \"role\": \"vendor\"}$comma"
  done
  echo "]"
} > "$OUTPUT_USERS"

total_users=$((TOTAL + 6))
echo "      Wrote $total_users users ($TOTAL vendor owners + 6 base users)"

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------
echo ""
echo "=== Done ==="
echo "  Vendors:  $OUTPUT_VENDORS ($TOTAL entries)"
echo "  Users:    $OUTPUT_USERS ($total_users entries)"
echo ""
echo "Next steps:"
echo "  1. Review generated files"
echo "  2. Update seed/steps/02-users.sh to read from users.json"
echo "  3. Update seed/steps/03-vendors.sh to read from vendors.json"
echo "  4. Update seed/steps/04-products.sh to loop products/*.json files"
