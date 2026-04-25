#!/bin/bash
# IqmalrPedia Data Seeder (wrapper for Go seeder)
# Usage: ./scripts/seed.sh [options]
#   BASE_URL=https://api.devan.my.id ./scripts/seed.sh
#   ./scripts/seed.sh -start 4        # resume from step 4
#   ./scripts/seed.sh -workers 20     # more concurrency
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SEEDER_DIR="$PROJECT_ROOT/seed/cmd/seeder"
FIXTURES_DIR="$PROJECT_ROOT/seed/fixtures"
BASE_URL="${BASE_URL:-http://localhost:8000}"

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

echo "======================================"
echo "  IqmalrPedia Data Seeder"
echo "  Base URL: $BASE_URL"
echo "======================================"

# Pass all args through to Go seeder
cd "$SEEDER_DIR"
go run . -base-url "$BASE_URL" -fixtures "$FIXTURES_DIR" "$@"
EXIT_CODE=$?

if [ $EXIT_CODE -eq 0 ]; then
  echo ""
  echo "======================================"
  echo -e "  ${GREEN}Seed complete!${NC}"
  echo "  Browse: $BASE_URL/api/v1/products"
  echo "  Feed:   $BASE_URL/api/v1/feed/homepage"
  echo "  Search: $BASE_URL/api/v1/search?q=laptop"
  echo "  Login:  See seed/CREDENTIALS.md"
  echo "======================================"
else
  echo -e "  ${RED}Seed failed!${NC} Exit code: $EXIT_CODE"
  exit $EXIT_CODE
fi
