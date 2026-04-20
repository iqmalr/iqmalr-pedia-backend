#!/bin/bash
# Run k6 load tests against IqmalrPedia.
# Usage:
#   ./run.sh                    # run all tests (smoke)
#   ./run.sh auth-login         # run single test
#   ./run.sh search --vus 50    # override options
#
# Prerequisites:
#   - k6 installed: https://k6.io/docs/get-started/installation/
#   - docker compose up -d (all services running)
#   - Test user registered (or set TEST_EMAIL / TEST_PASSWORD env vars)

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
export BASE_URL="${BASE_URL:-http://localhost:8000}"

if [ -z "$1" ] || [ "$1" = "all" ]; then
  echo "=== Running all k6 tests (smoke mode) ==="
  for test in auth-login product-list search shipping-calculate checkout-flow; do
    echo ""
    echo "--- $test ---"
    k6 run "$SCRIPT_DIR/$test.js" --duration 10s --vus 1
  done
else
  TEST="$1"
  shift
  echo "=== Running $TEST ==="
  k6 run "$SCRIPT_DIR/$TEST.js" "$@"
fi
