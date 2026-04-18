#!/usr/bin/env bash
# =============================================================================
# run.sh — Main seed runner for iqmalr-pedia
#
# Prerequisites:
#   docker compose up -d --build   (from repo root)
#   Wait until all services are healthy.
#
# Usage:
#   bash seed/run.sh               # run all steps
#   bash seed/run.sh 4             # run from step 4 onwards
# =============================================================================
# Intentionally not using set -e — step scripts handle errors individually
set +e

SEED_DIR="$(cd "$(dirname "$0")" && pwd)"
BASE_URL="${BASE_URL:-http://localhost:8000}"
PASSWORD="password123"

# Optional: start from a specific step (e.g., bash seed/run.sh 4)
START_STEP="${1:-1}"

# ---------------------------------------------------------------------------
# Associative arrays shared across steps
# ---------------------------------------------------------------------------
declare -A TOKENS        # email → JWT access token
declare -A VENDOR_IDS    # vendor_slug → vendor UUID
declare -A PRODUCT_IDS   # product_slug → product UUID
declare -A CATEGORY_IDS  # category_slug → category UUID

# ---------------------------------------------------------------------------
# Helper functions (used by step scripts)
# ---------------------------------------------------------------------------
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No color

ok()   { echo -e "  ${GREEN}✓${NC} $*"; }
warn() { echo -e "  ${YELLOW}⚠${NC} $*"; }
fail() { echo -e "  ${RED}✗${NC} $*"; }
info() { echo -e "  ${BLUE}ℹ${NC} $*"; }

# json_lines <file> — flatten JSON array to one object per line
# Handles both compact and pretty-printed JSON.
json_lines() {
  local content
  content=$(cat "$1" | tr -d '\n\r' | tr -s ' ')
  # Replace },{ with }NEWLINE{ using awk to ensure real newlines
  echo "$content" | awk '{gsub(/\}, *\{/, "}\n{"); gsub(/^\[ *\{/, "{"); gsub(/\} *\]$/, "}"); print}'
}

# api_post <token> <path> <json_body>
api_post() {
  local token="$1" path="$2" body="$3"
  curl -s -X POST "${BASE_URL}${path}" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
    -d "$body" 2>/dev/null || echo "{}"
}

# api_put <token> <path> <json_body>
api_put() {
  local token="$1" path="$2" body="$3"
  curl -s -X PUT "${BASE_URL}${path}" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
    -d "$body" 2>/dev/null || echo "{}"
}

# api_get <token> <path>
api_get() {
  local token="$1" path="$2"
  curl -s "${BASE_URL}${path}" \
    -H "Authorization: Bearer $token" 2>/dev/null || echo "{}"
}

# register_and_login <email> <password> <name>
# Registers user (ignores if exists), then logs in and stores token.
# Retries register up to 2 times on failure.
register_and_login() {
  local email="$1" password="$2" name="$3"
  local reg_resp attempt

  # Register with retry
  for attempt in 1 2 3; do
    reg_resp=$(curl -s --max-time 10 -X POST "${BASE_URL}/api/v1/auth/register" \
      -H "Content-Type: application/json" \
      -d "{\"email\":\"$email\",\"password\":\"$password\",\"confirm_password\":\"$password\",\"full_name\":\"$name\"}" 2>/dev/null || echo "{}")

    # Success or already exists — both are fine
    if echo "$reg_resp" | grep -q '"success":true\|already\|CONFLICT'; then
      break
    fi
    sleep 0.3
  done

  # Verify email directly in DB (skip email verification flow)
  docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
    "UPDATE users SET is_verified = true WHERE email = '$email' AND is_verified = false;" \
    > /dev/null 2>&1 || true

  # Login with retry
  local resp token
  for attempt in 1 2; do
    resp=$(curl -s --max-time 10 -X POST "${BASE_URL}/api/v1/auth/login" \
      -H "Content-Type: application/json" \
      -d "{\"email\":\"$email\",\"password\":\"$password\"}" 2>/dev/null || echo "{}")

    token=$(echo "$resp" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)
    if [ -n "$token" ]; then
      TOKENS["$email"]="$token"
      return 0
    fi
    sleep 0.3
  done

  warn "Login failed for $email"
  return 1
}

# ---------------------------------------------------------------------------
# Pre-flight checks
# ---------------------------------------------------------------------------
echo ""
echo "========================================="
echo "  IqmalrPedia Seed Runner"
echo "========================================="
echo "  Base URL:  $BASE_URL"
echo "  Seed dir:  $SEED_DIR"
echo "  Start at:  step $START_STEP"
echo ""

# Check gateway reachable
if ! curl -s --max-time 5 "$BASE_URL/health" > /dev/null 2>&1; then
  # Try individual service health
  if ! curl -s --max-time 5 "${BASE_URL}" > /dev/null 2>&1; then
    fail "Cannot reach $BASE_URL — is docker compose up?"
    echo "  Run: docker compose up -d --build"
    exit 1
  fi
fi
ok "Gateway reachable"

# Check postgres reachable
if ! docker exec iqmalr-pedia-postgres-1 pg_isready -U postgres > /dev/null 2>&1; then
  fail "Postgres not reachable via docker"
  exit 1
fi
ok "Postgres reachable"
echo ""

# ---------------------------------------------------------------------------
# Run steps
# ---------------------------------------------------------------------------
run_step() {
  local num="$1" name="$2" file="$3"

  if [ "$num" -lt "$START_STEP" ]; then
    return 0
  fi

  echo "━━━ Step $num: $name ━━━"

  if [ ! -f "$file" ]; then
    warn "File not found: $file (skipping)"
    echo ""
    return 0
  fi

  source "$file"
  echo ""
}

run_step 1 "Categories"  "$SEED_DIR/steps/01-categories.sh"
run_step 2 "Users"       "$SEED_DIR/steps/02-users.sh"
run_step 3 "Vendors"     "$SEED_DIR/steps/03-vendors.sh"
run_step 4 "Products"    "$SEED_DIR/steps/04-products.sh"
run_step 5 "Reviews"     "$SEED_DIR/steps/05-reviews.sh"
run_step 6 "Promotions"  "$SEED_DIR/steps/06-promotions.sh"
run_step 7 "Verify"      "$SEED_DIR/steps/07-verify.sh"

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------
echo "========================================="
echo "  Seed Complete!"
echo "========================================="
echo "  Users:    ${#TOKENS[@]} logged in"
echo "  Vendors:  ${#VENDOR_IDS[@]} created"
echo "  Products: ${#PRODUCT_IDS[@]} created"
echo ""
echo "  Credentials: seed/CREDENTIALS.md"
echo "  Password:    $PASSWORD (all accounts)"
echo "========================================="
