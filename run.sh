#!/usr/bin/env bash
# =============================================================================
# run.sh — Partial Docker Compose launcher for IqmalrPedia
#
# Usage:
#   bash run.sh                  # show help
#   bash run.sh infra            # infra only (postgres, redis, rabbitmq, es)
#   bash run.sh core             # infra + auth + user + kong
#   bash run.sh catalog          # core + vendor + product + search + media
#   bash run.sh transaction      # catalog + transaction + shipping + promotion
#   bash run.sh full             # everything including monitoring
#   bash run.sh seed             # run seeder (after services are up)
#   bash run.sh down             # stop all
#   bash run.sh reset            # stop all + remove volumes
#   bash run.sh status           # show container status
#   bash run.sh logs <service>   # tail logs for a service
# =============================================================================
set -euo pipefail

# ---------------------------------------------------------------------------
# Service groups
# ---------------------------------------------------------------------------
INFRA="postgres redis rabbitmq elasticsearch"
GATEWAY="kong"
CORE="auth-service user-service"
CATALOG="vendor-service product-service search-service media-service"
TRANSACTION="transaction-service shipping-service promotion-service"
SUPPORT="notification-service admin-service"
MONITORING="prometheus loki promtail grafana swagger-ui"

# ---------------------------------------------------------------------------
# Colors
# ---------------------------------------------------------------------------
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m'

info()  { echo -e "${BLUE}[INFO]${NC} $*"; }
ok()    { echo -e "${GREEN}[OK]${NC}   $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }

# ---------------------------------------------------------------------------
# Commands
# ---------------------------------------------------------------------------
start_services() {
  local services="$1"
  local label="$2"
  info "Starting: $label"
  echo "  Services: $services"
  echo ""
  docker compose up -d --build $services
  echo ""
  ok "$label started"
}

case "${1:-help}" in

  infra)
    start_services "$INFRA" "Infrastructure (Postgres, Redis, RabbitMQ, Elasticsearch)"
    echo ""
    warn "No services started yet. Run: bash run.sh core"
    ;;

  core)
    start_services "$INFRA $GATEWAY $CORE" "Core (infra + Kong + Auth + User)"
    echo ""
    info "Gateway: http://localhost:8000"
    info "Next: bash run.sh catalog"
    ;;

  catalog)
    start_services "$INFRA $GATEWAY $CORE $CATALOG" "Catalog (core + Vendor + Product + Search + Media)"
    echo ""
    info "Gateway: http://localhost:8000"
    info "Try: curl http://localhost:8000/api/v1/categories"
    info "Next: bash run.sh transaction"
    ;;

  transaction)
    start_services "$INFRA $GATEWAY $CORE $CATALOG $TRANSACTION" "Transaction (catalog + Transaction + Shipping + Promotion)"
    echo ""
    info "Gateway: http://localhost:8000"
    info "Next: bash run.sh seed"
    ;;

  full)
    start_services "$INFRA $GATEWAY $CORE $CATALOG $TRANSACTION $SUPPORT $MONITORING" "Full Stack"
    echo ""
    info "Gateway:    http://localhost:8000"
    info "Swagger:    http://localhost:8080"
    info "Grafana:    http://localhost:3000 (admin/admin)"
    info "RabbitMQ:   http://localhost:15672 (guest/guest)"
    info "Prometheus: http://localhost:9090"
    ;;

  seed)
    info "Running Go seeder..."
    echo ""
    cd seed/cmd/seeder && go run . -fixtures ../../fixtures ${2:+-start $2}
    ;;

  down)
    info "Stopping all containers..."
    docker compose down
    ok "All stopped"
    ;;

  reset)
    warn "This will stop all containers AND delete all data volumes!"
    read -p "  Are you sure? (y/N) " -n 1 -r
    echo ""
    if [[ $REPLY =~ ^[Yy]$ ]]; then
      docker compose down -v
      ok "All stopped and volumes removed"
    else
      info "Cancelled"
    fi
    ;;

  status)
    docker compose ps
    ;;

  logs)
    if [ -z "${2:-}" ]; then
      warn "Usage: bash run.sh logs <service-name>"
      echo "  Example: bash run.sh logs product-service"
      echo ""
      echo "  Available services:"
      docker compose ps --format '{{.Service}}' 2>/dev/null | sort | sed 's/^/    /'
    else
      docker compose logs -f --tail=100 "$2"
    fi
    ;;

  *)
    echo "IqmalrPedia — Docker Compose Runner"
    echo ""
    echo "Usage: bash run.sh <command>"
    echo ""
    echo "Commands (incremental — each includes the previous):"
    echo ""
    echo "  infra         Postgres, Redis, RabbitMQ, Elasticsearch"
    echo "  core          + Kong, Auth, User"
    echo "  catalog       + Vendor, Product, Search, Media"
    echo "  transaction   + Transaction, Shipping, Promotion"
    echo "  full          + Notification, Admin, Monitoring, Swagger"
    echo ""
    echo "  seed [step]   Run data seeder (default: all steps)"
    echo "  down          Stop all containers"
    echo "  reset         Stop all + delete volumes (reset data)"
    echo "  status        Show container status"
    echo "  logs <svc>    Tail logs for a service"
    echo ""
    echo "Examples:"
    echo "  bash run.sh core          # start minimal for auth testing"
    echo "  bash run.sh catalog       # start enough for product browsing"
    echo "  bash run.sh transaction   # start for full checkout flow"
    echo "  bash run.sh seed          # seed data after services are up"
    echo "  bash run.sh seed 4        # seed starting from step 4"
    echo "  bash run.sh logs kong     # check gateway logs"
    ;;
esac
