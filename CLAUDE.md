# iqmalr-pedia — Project Context for Claude

Go microservices e-commerce platform. Services communicate via REST (sync) and RabbitMQ (async). API Gateway: Kong.

## Active Milestone
**M4 - Transaction Core** — `services/transaction-service/`

Before any transaction-service task, read:
1. `iqmalr-pedia-docs/prd-milestones/M4-transaction-core.md`
2. `iqmalr-pedia-docs/api-contracts/06-transaction-service-api.md`
3. `iqmalr-pedia-docs/database-schema/06-transaction-database.md`
4. `iqmalr-pedia-docs/sequence-diagrams/03-transaction-flow-sequence.md`

## Service Status
auth(Done) | user(Done) | vendor(Done) | product(Done) | search(Done) | transaction(Active/M4) | shipping(Pending/M5) | promotion(Pending/M5) | notification(Pending/M5) | media(Pending)

Full registry with ports/DBs: `.claude/shared/infrastructure-stack.md`

## Go Conventions
- **Structure**: `cmd/main.go`, `config/config.go`, `internal/{domain,dto,handler,repository,service,server}`, `migrations/`, `pkg/`
- **Naming**: files=`snake_case.go`, exported=`PascalCase`, internal=`camelCase`, tables=`snake_case` plural
- **Interfaces**: always define for repository and service layers
- **Config**: all env vars via `config/config.go` struct, no hardcoded values
- **Migrations**: golang-migrate format, `NNNNNN_desc.up.sql`+`.down.sql` paired, sequential numbering
- **Error handling**: structured JSON via `handler/response.go`, never expose internal errors
- **Reference code**: `services/auth-service/` or `services/vendor-service/`

## Rules — MUST FOLLOW
1. **API Contract = source of truth.** Read `iqmalr-pedia-docs/api-contracts/` before creating/changing endpoints.
2. **Follow completed service patterns.** Reference auth-service or vendor-service.
3. **Do NOT modify Done services** unless explicitly instructed. Ask first for cross-service changes.
4. **Database per-service.** No cross-DB queries. Use REST or RabbitMQ for inter-service communication.
5. **Never commit unless explicitly instructed.** No `git add/commit/push/merge/rebase` without user saying "commit".

## Commit Rules
Format: `<type>(<scope>): <subject>` — scope=service name, subject max 72 chars imperative mood.
Types: `feat:` `fix:` `chore:` `refactor:` `docs:` `test:`
Body: explain *what* and *why*, no task file references.

## Key Documents
| Doc | Path |
|---|---|
| Architecture | `iqmalr-pedia-docs/00-architecture-overview.md` |
| ADRs | `iqmalr-pedia-docs/01-architecture-decision-records.md` |
| Active PRD | `iqmalr-pedia-docs/prd-milestones/M4-transaction-core.md` |
| Infra + Stack | `.claude/shared/infrastructure-stack.md` |

## Shared Reference Files
Read these on demand — skip if not relevant to the current task:
- **Infrastructure details** (ports, stack, events): `.claude/shared/infrastructure-stack.md`
- **Memory protocol** (saving/reading agent memory): `.claude/shared/agent-memory-protocol.md`
- **New service setup**: read both files above
