# iqmalr-pedia — Project Context for Claude

## Project Overview

**iqmalr-pedia** is a microservices-based e-commerce platform built with Go.
Each service runs independently, communicating via REST (internal) and event-driven (Kafka/RabbitMQ).
The API Gateway uses **Kong**.

---

## Repository Structure

```
iqmalr-pedia/
├── infrastructure/docker/     # Kong, Postgres, docker-compose infra
├── iqmalr-pedia-docs/
│   ├── api-contracts/         # API contracts per service (SOURCE OF TRUTH)
│   ├── database-schema/       # DB schema per service
│   ├── prd-milestones/        # PRD per milestone (M1–M8)
│   ├── sequence-diagrams/     # Request flow between services
│   ├── 00-architecture-overview.md
│   └── 01-architecture-decision-records.md
├── services/
│   ├── auth-service/          # ✅ DONE
│   ├── user-service/          # ✅ DONE
│   ├── vendor-service/        # ✅ DONE
│   ├── product-service/       # ✅ DONE
│   ├── search-service/        # 🚧 WIP
│   └── transaction-service/   # 🎯 ACTIVE — M4 Transaction Core
└── docker-compose.yml
```

---

## Active Milestone

**M4 - Transaction Core** (`iqmalr-pedia-docs/prd-milestones/M4-transaction-core.md`)

Service currently being worked on: `services/transaction-service/`

Before starting any task in transaction-service, read:
1. `iqmalr-pedia-docs/prd-milestones/M4-transaction-core.md`
2. `iqmalr-pedia-docs/api-contracts/06-transaction-service-api.md`
3. `iqmalr-pedia-docs/database-schema/06-transaction-database.md`
4. `iqmalr-pedia-docs/sequence-diagrams/03-transaction-flow-sequence.md`

---

## Service Status

| Service | Status | API Contract | DB Schema |
|---|---|---|---|
| auth-service | ✅ Done | 01-auth-service-api.md | 02-auth-database.md |
| user-service | ✅ Done | 02-user-service-api.md | 03-user-database.md |
| vendor-service | ✅ Done | 03-vendor-service-api.md | 04-vendor-database.md |
| product-service | ✅ Done | 04-product-service-api.md | 05-product-database.md |
| search-service | 🚧 WIP | 05-search-service-api.md | 11-search-index.md |
| transaction-service | 🎯 Active | 06-transaction-service-api.md | 06-transaction-database.md |
| shipping-service | ⏳ Pending | 07-shipping-service-api.md | 07-shipping-database.md |
| promotion-service | ⏳ Pending | 08-promotion-service-api.md | 08-promotion-database.md |
| notification-service | ⏳ Pending | 09-notification-service-api.md | 09-notification-database.md |
| media-service | ⏳ Pending | 10-media-service-api.md | 10-media-database.md |

---

## Infrastructure Stack

- **API Gateway**: Kong (`infrastructure/docker/kong/kong.yml`)
- **Database**: PostgreSQL (per-service database, not shared)
- **Cache**: Redis
- **Search**: Elasticsearch
- **Message Broker**: Kafka / RabbitMQ
- **Media Storage**: Cloudinary (see `internal/media/` in product-service & vendor-service)
- **Payment**: Stripe (see `pkg/stripe/` in transaction-service)
- **Containerization**: Docker Compose (`docker-compose.yml` in root and `infrastructure/docker/`)

---

## Go Project Conventions

### Structure per Service
Every service follows the same pattern — **do not deviate from this pattern**:
```
services/<name>-service/
├── cmd/main.go           # Entry point
├── config/config.go      # Env config (struct + loader)
├── internal/
│   ├── domain/           # Pure structs, NO business logic
│   ├── dto/              # request.go, response.go
│   ├── handler/          # HTTP handler + routes.go + response.go
│   ├── repository/       # DB queries, interface-based
│   ├── service/          # Business logic, interface-based
│   └── server/server.go  # HTTP server setup
├── migrations/           # SQL migration files (golang-migrate format)
├── pkg/                  # Shared utilities (database, jwt, migrate, etc.)
└── .env.example
```

### Naming Conventions
- File: `snake_case.go`
- Struct/Interface: `PascalCase`
- Function/Method: `PascalCase` (exported), `camelCase` (internal)
- Database table: `snake_case`, plural
- Migration file: `NNNNNN_description.up.sql` / `.down.sql`

### Interface Pattern
Always define interfaces for service and repository:
```go
// In service/interfaces.go or in the same file
type UserRepository interface {
    FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}
```

### Error Handling
- Use appropriate HTTP status codes (see handler in auth-service as reference)
- Consistent response format — follow `handler/response.go` from completed services
- Do not expose internal errors to client

### Database Migrations
All services use golang-migrate. Format: golang-migrate. Always create `.up.sql` and `.down.sql` in pairs. Sequential migration numbers: `000001_`, `000002_`, etc. Migrations live in `services/<name>/migrations/`. See `pkg/migrate/migrate.go` for the runner. Schema is the source of truth — GORM is used only as the ORM for repository queries, never for AutoMigrate.

---

## Rules — MUST FOLLOW

1. **API Contract is the source of truth.** Do not create new endpoints or change response format without reading the API contract in `iqmalr-pedia-docs/api-contracts/` first.

2. **Follow the pattern of completed services.** Before implementing in a new service, read the code in `auth-service` or `vendor-service` as a reference for established conventions.

3. **Do not modify services that are ✅ Done** unless there are explicit instructions. If cross-service changes are required, ask first.

4. **Database per-service.** Do not query directly to other services' databases. Inter-service communication via internal REST or message broker.

5. **Environment variable via config struct.** All config is read from env via `config/config.go`, no hardcoded values.

6. **Commit messages must follow conventional commits:**
   - `feat:` new feature
   - `fix:` bug fix
   - `chore:` maintenance, config, dependency
   - `refactor:` refactor without behavior change
   - `docs:` documentation change
   - `test:` test addition/change

7. **Never commit unless explicitly instructed.** Do not run `git commit` (or any git write command: `git add`, `git push`, `git merge`, `git rebase`) unless the user explicitly says to commit. This applies even if a task is fully complete, even if asked repeatedly in the same session. Always stop at "ready to commit" and wait for the instruction.

---

### Commit Message Rules

Format: `<type>(<scope>): <subject>`

- **scope**: use service name, not milestone (`transaction-service`, not `m6`)
- **subject**: max 72 chars, imperative mood ("add" not "added")
- **body**: explain *what* and *why*, not *how* — avoid restating the diff
- **no task file references** in commit body (e.g. `project_xxx_task08.md`)
- One logical change per commit when possible; if bundled, keep body bullets focused
- **Trigger**: Commits are only executed when the user explicitly says "commit", "commit this", or equivalent. Completing a task does NOT imply permission to commit.

---

## AI Team Roles

This project uses an AI team with the following role distribution:

- **@orchestrator** — Main coordinator. Read PRD → breakdown task → delegate to team
- **@project-manager** — Break down milestone into technical tasks & acceptance criteria
- **@backend-developer** — Go implementation: handler, service, repository, migration
- **@devops** — Docker, docker-compose, Kong config, CI/CD, environment setup
- **@spec-reviewer** — Compliance checker. Cross-references implementation against API
  contracts, PRD requirements, architecture rules, DB schema, and CLAUDE.md conventions.
  Outputs a structured PASS/FAIL/DEVIATION report per service and milestone.
  Does NOT fix issues — flags them for @backend-developer or @orchestrator.
  Trigger: `@spec-reviewer review <service-name> against <milestone>`

Always start a new session by informing the milestone/service currently being worked on.

---

## Quick Reference — Important Documents

| Requirement | File |
|---|---|
| System architecture | `iqmalr-pedia-docs/00-architecture-overview.md` |
| Design decisions (ADR) | `iqmalr-pedia-docs/01-architecture-decision-records.md` |
| Active PRD (M4) | `iqmalr-pedia-docs/prd-milestones/M4-transaction-core.md` |
| Transaction API | `iqmalr-pedia-docs/api-contracts/06-transaction-service-api.md` |
| Transaction DB | `iqmalr-pedia-docs/database-schema/06-transaction-database.md` |
| Transaction Flow | `iqmalr-pedia-docs/sequence-diagrams/03-transaction-flow-sequence.md` |
| Best code reference | `services/auth-service/` or `services/vendor-service/` |
| Docker infra | `infrastructure/docker/docker-compose.yml` |