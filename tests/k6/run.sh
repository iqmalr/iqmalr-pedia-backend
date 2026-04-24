#!/bin/bash
# Run k6 load tests against IqmalrPedia.
# Usage:
#   ./run.sh                        # run all tests (smoke)
#   ./run.sh auth-login             # run single test
#   ./run.sh search --vus 50        # override options
#   MODE=load ./run.sh              # run all with load profile
#   MODE=stress ./run.sh search     # stress test search
#
# Prerequisites:
#   - k6 installed: https://k6.io/docs/get-started/installation/
#   - docker compose up -d (all services running)
#   - Seed data loaded (or set TEST_EMAIL / TEST_PASSWORD env vars)

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
export BASE_URL="${BASE_URL:-http://localhost:8000}"
export TEST_EMAIL="${TEST_EMAIL:-customer.001@example.com}"
export TEST_PASSWORD="${TEST_PASSWORD:-password123}"

MODE="${MODE:-smoke}"

K6_ENV="--env BASE_URL=$BASE_URL --env TEST_EMAIL=$TEST_EMAIL --env TEST_PASSWORD=$TEST_PASSWORD"

# Map mode to k6 duration/vus defaults
case "$MODE" in
  smoke)  K6_DEFAULTS="--duration 10s --vus 1" ;;
  load)   K6_DEFAULTS="" ;;  # use script-defined stages
  stress) K6_DEFAULTS="" ;;  # use script-defined stages
  *)      echo "Unknown mode: $MODE (use smoke/load/stress)"; exit 1 ;;
esac

if [ -z "$1" ] || [ "$1" = "all" ]; then
  echo "=== Running all k6 tests (mode: $MODE) ==="
  echo "  Base URL: $BASE_URL"
  echo ""
  for test in auth-login user-profile product-list product-detail category-browse search reviews orders-list vendor-crud promotions notifications shipping-calculate checkout-flow admin; do
    echo ""
    echo "--- $test ---"
    k6 run $K6_ENV $K6_DEFAULTS "$SCRIPT_DIR/$test.js"
  done
else
  TEST="$1"
  shift
  echo "=== Running $TEST (mode: $MODE) ==="
  k6 run $K6_ENV $K6_DEFAULTS "$SCRIPT_DIR/$TEST.js" "$@"
fi
