#!/bin/bash
# IqmalrPedia Data Seeder
# Usage: ./scripts/seed.sh
# Prerequisites: docker compose up -d (all services running)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SEED_DIR="$SCRIPT_DIR/seed"
BASE_URL="${BASE_URL:-http://localhost:8000}"

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

ok()   { echo -e "${GREEN}✓${NC} $1"; }
warn() { echo -e "${YELLOW}⚠${NC} $1"; }
fail() { echo -e "${RED}✗${NC} $1"; exit 1; }
step() { echo -e "\n${YELLOW}[$1/7]${NC} $2..."; }

# Token storage
declare -A TOKENS
declare -A USER_IDS
declare -A VENDOR_IDS
declare -A CATEGORY_IDS
declare -A PRODUCT_IDS

# --- Helper: register + verify + login ---
register_and_login() {
  local email="$1" password="$2" full_name="$3"

  # Register
  local reg_resp
  reg_resp=$(curl -s -X POST "$BASE_URL/api/v1/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$email\",\"password\":\"$password\",\"confirm_password\":\"$password\",\"full_name\":\"$full_name\"}" 2>&1)

  local reg_success
  reg_success=$(echo "$reg_resp" | grep -o '"success":true' || true)

  if [ -z "$reg_success" ]; then
    # Maybe already exists — try login directly
    :
  else
    # Verify email via DB
    docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
      "UPDATE users SET is_verified = true WHERE email = '$email';" > /dev/null 2>&1
  fi

  # Login
  local login_resp
  login_resp=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$email\",\"password\":\"$password\"}" 2>&1)

  local token
  token=$(echo "$login_resp" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)
  local user_id
  user_id=$(echo "$login_resp" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

  if [ -z "$token" ]; then
    warn "Failed to login $email"
    return 1
  fi

  TOKENS["$email"]="$token"
  USER_IDS["$email"]="$user_id"
  return 0
}

# --- Helper: authenticated API call ---
api_post() {
  local token="$1" url="$2" data="$3"
  curl -s -X POST "$BASE_URL$url" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
    -d "$data" 2>&1
}

api_put() {
  local token="$1" url="$2" data="$3"
  curl -s -X PUT "$BASE_URL$url" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
    -d "$data" 2>&1
}

api_get() {
  local token="$1" url="$2"
  curl -s -X GET "$BASE_URL$url" \
    -H "Authorization: Bearer $token" 2>&1
}

# =========================================================================
echo "======================================"
echo "  IqmalrPedia Data Seeder"
echo "  Base URL: $BASE_URL"
echo "======================================"

# --- Step 1: Categories (SQL) ---
step 1 "Seeding categories"
source "$SEED_DIR/steps/01-categories.sh"

# --- Step 2: Users ---
step 2 "Registering users"
source "$SEED_DIR/steps/02-users.sh"

# --- Step 3: Vendors ---
step 3 "Creating vendor stores"
source "$SEED_DIR/steps/03-vendors.sh"

# --- Step 4: Products ---
step 4 "Creating products"
source "$SEED_DIR/steps/04-products.sh"

# --- Step 5: Reviews ---
step 5 "Adding reviews"
source "$SEED_DIR/steps/05-reviews.sh"

# --- Step 6: Promotions ---
step 6 "Creating promotions"
source "$SEED_DIR/steps/06-promotions.sh"

# --- Step 7: Summary ---
step 7 "Verifying seed data"
source "$SEED_DIR/steps/07-verify.sh"

echo ""
echo "======================================"
echo -e "  ${GREEN}Seed complete!${NC}"
echo "  Browse: $BASE_URL/api/v1/products"
echo "  Search: $BASE_URL/api/v1/search?q=laptop"
echo "  Login:  See scripts/seed/CREDENTIALS.md"
echo "======================================"
