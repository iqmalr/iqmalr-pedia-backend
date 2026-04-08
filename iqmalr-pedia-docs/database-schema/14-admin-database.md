# IqmalrPedia - Admin Service Database Schema

## Database Information

| Property      | Value                                                            |
| ------------- | ---------------------------------------------------------------- |
| Database Name | `admin_db`                                                       |
| Service       | Admin Service                                                    |
| Port          | 5432                                                             |
| Purpose       | Admin user authentication, role-based access control, audit logging |

---

## Tables Overview

| Table              | Description                                               |
| ------------------ | --------------------------------------------------------- |
| `admin_roles`      | Built-in and custom admin roles with JSONB permission set |
| `admin_users`      | Admin user accounts (email + bcrypt password hash)        |
| `admin_audit_logs` | Immutable audit trail of all mutating admin actions       |

---

## Entity Relationship Diagram

```
┌──────────────────────────────────────────────────────────────────────┐
│                          admin_db ERD                                │
├──────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌─────────────────────────┐          ┌──────────────────────────┐  │
│  │       admin_roles       │──1:N────▶│       admin_users        │  │
│  ├─────────────────────────┤          ├──────────────────────────┤  │
│  │ PK id   UUID            │          │ PK id          UUID       │  │
│  │    name VARCHAR(100)    │          │ FK role_id     UUID       │  │
│  │    permissions JSONB    │          │    email       VARCHAR    │  │
│  │    description TEXT     │          │    password_hash VARCHAR  │  │
│  │    created_at TIMESTAMPTZ│         │    name        VARCHAR    │  │
│  │    updated_at TIMESTAMPTZ│         │    is_active   BOOLEAN    │  │
│  │    deleted_at TIMESTAMPTZ│         │    last_login_at TIMESTAMPTZ│ │
│  └─────────────────────────┘          │    created_at  TIMESTAMPTZ│  │
│                                       │    updated_at  TIMESTAMPTZ│  │
│                                       │    deleted_at  TIMESTAMPTZ│  │
│                                       └──────────────┬───────────┘  │
│                                                      │               │
│                                                      │ 0:N           │
│                                                      ▼               │
│                                       ┌──────────────────────────┐  │
│                                       │    admin_audit_logs      │  │
│                                       ├──────────────────────────┤  │
│                                       │ PK id          UUID       │  │
│                                       │ FK admin_id    UUID (nullable)│
│                                       │    action      VARCHAR    │  │
│                                       │    resource_type VARCHAR  │  │
│                                       │    resource_id VARCHAR    │  │
│                                       │    payload     JSONB      │  │
│                                       │    ip          VARCHAR(45)│  │
│                                       │    user_agent  TEXT       │  │
│                                       │    created_at  TIMESTAMPTZ│  │
│                                       └──────────────────────────┘  │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
```

---

## Table Definitions

### admin_roles

Stores all admin roles. Permissions are stored as a JSONB array of strings. Each element is either a wildcard (`"*"`), a domain wildcard (`"orders.*"`), or an explicit permission string (`"orders.refund"`).

```sql
CREATE TABLE admin_roles (
    id          UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(100) NOT NULL,
    permissions JSONB        NOT NULL DEFAULT '[]',
    description TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);
```

| Column      | Type         | Nullable | Default              | Description                                         |
| ----------- | ------------ | -------- | -------------------- | --------------------------------------------------- |
| id          | UUID         | No       | uuid_generate_v4()   | Primary key                                         |
| name        | VARCHAR(100) | No       |                      | Unique role name (enforced by partial unique index) |
| permissions | JSONB        | No       | `'[]'`               | Array of permission strings; supports wildcards     |
| description | TEXT         | Yes      |                      | Human-readable role description                     |
| created_at  | TIMESTAMPTZ  | No       | NOW()                | Row creation timestamp                              |
| updated_at  | TIMESTAMPTZ  | No       | NOW()                | Updated by `trg_admin_roles_updated_at` trigger     |
| deleted_at  | TIMESTAMPTZ  | Yes      |                      | Soft-delete; NULL means active                      |

#### Indexes

```sql
CREATE UNIQUE INDEX idx_admin_roles_name
    ON admin_roles (name)
    WHERE deleted_at IS NULL;
```

#### Trigger

```sql
CREATE TRIGGER trg_admin_roles_updated_at
    BEFORE UPDATE ON admin_roles
    FOR EACH ROW
    EXECUTE PROCEDURE fn_set_updated_at();
```

---

### admin_users

Stores admin portal accounts. Each user belongs to exactly one role. Passwords are stored as bcrypt hashes (never plaintext). `deleted_at` provides soft-delete.

```sql
CREATE TABLE admin_users (
    id              UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    email           VARCHAR(255) NOT NULL,
    password_hash   VARCHAR(255),
    name            VARCHAR(255),
    role_id         UUID         NOT NULL REFERENCES admin_roles (id) ON DELETE RESTRICT,
    is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
```

| Column        | Type         | Nullable | Default            | Description                                             |
| ------------- | ------------ | -------- | ------------------ | ------------------------------------------------------- |
| id            | UUID         | No       | uuid_generate_v4() | Primary key                                             |
| email         | VARCHAR(255) | No       |                    | Login email; unique across active users                 |
| password_hash | VARCHAR(255) | Yes      |                    | bcrypt hash; NULL for SSO-only accounts (future)        |
| name          | VARCHAR(255) | Yes      |                    | Display name                                            |
| role_id       | UUID         | No       |                    | FK to admin_roles.id; RESTRICT prevents orphaned users  |
| is_active     | BOOLEAN      | No       | TRUE               | FALSE = deactivated (cannot log in)                     |
| last_login_at | TIMESTAMPTZ  | Yes      |                    | Updated on each successful login                        |
| created_at    | TIMESTAMPTZ  | No       | NOW()              | Row creation timestamp                                  |
| updated_at    | TIMESTAMPTZ  | No       | NOW()              | Updated by `trg_admin_users_updated_at` trigger         |
| deleted_at    | TIMESTAMPTZ  | Yes      |                    | Soft-delete; NULL means active                          |

#### Indexes

```sql
CREATE UNIQUE INDEX idx_admin_users_email
    ON admin_users (email)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_admin_users_role_id
    ON admin_users (role_id);
```

#### Trigger

```sql
CREATE TRIGGER trg_admin_users_updated_at
    BEFORE UPDATE ON admin_users
    FOR EACH ROW
    EXECUTE PROCEDURE fn_set_updated_at();
```

---

### admin_audit_logs

Immutable append-only log of all mutating admin actions. Written by `AuditMiddleware` on every POST / PUT / PATCH / DELETE request. The `admin_id` FK is set to `NULL ON DELETE SET NULL` so log entries survive admin user deletion.

```sql
CREATE TABLE admin_audit_logs (
    id            UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    admin_id      UUID         REFERENCES admin_users (id) ON DELETE SET NULL,
    action        VARCHAR(255),
    resource_type VARCHAR(100),
    resource_id   VARCHAR(100),
    payload       JSONB,
    ip            VARCHAR(45),
    user_agent    TEXT,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
```

| Column        | Type         | Nullable | Default            | Description                                              |
| ------------- | ------------ | -------- | ------------------ | -------------------------------------------------------- |
| id            | UUID         | No       | uuid_generate_v4() | Primary key                                              |
| admin_id      | UUID         | Yes      |                    | FK to admin_users.id; NULL if admin is deleted           |
| action        | VARCHAR(255) | Yes      |                    | Action label (e.g. `vendor.approve`, `order.refund`)     |
| resource_type | VARCHAR(100) | Yes      |                    | Domain entity type (e.g. `vendor`, `order`, `product`)   |
| resource_id   | VARCHAR(100) | Yes      |                    | UUID or identifier of the affected resource              |
| payload       | JSONB        | Yes      |                    | Request body snapshot (sensitive fields omitted)         |
| ip            | VARCHAR(45)  | Yes      |                    | IPv4 or IPv6 address of the requester                    |
| user_agent    | TEXT         | Yes      |                    | HTTP User-Agent header value                             |
| created_at    | TIMESTAMPTZ  | No       | NOW()              | Log entry timestamp; no updated_at (immutable rows)      |

#### Indexes

```sql
CREATE INDEX idx_admin_audit_logs_admin_id_created_at
    ON admin_audit_logs (admin_id, created_at DESC);

CREATE INDEX idx_admin_audit_logs_resource
    ON admin_audit_logs (resource_type, resource_id);
```

**Note:** There is no `updated_at` column and no trigger on this table. Audit log rows are never modified after insertion.

---

## Shared Trigger Function

```sql
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
```

Used by both `admin_roles` and `admin_users` via their respective `BEFORE UPDATE` triggers.

---

## Seed Data

Built-in roles are seeded in migration `000001_init.up.sql` with fixed UUIDs so they are stable across all environments (dev, staging, production). These UUIDs must not be changed.

### Built-in Roles

| UUID                                   | name        | Description                             |
| -------------------------------------- | ----------- | --------------------------------------- |
| `00000000-0000-0000-0000-000000000001` | super_admin | Full system access (`["*"]`)            |
| `00000000-0000-0000-0000-000000000002` | admin       | General administrator                   |
| `00000000-0000-0000-0000-000000000003` | moderator   | Content and vendor moderation           |
| `00000000-0000-0000-0000-000000000004` | finance     | Financial reporting and payout management |
| `00000000-0000-0000-0000-000000000005` | support     | Customer support                        |

Initial permission sets per role (after all migrations are applied):

| Role        | Permissions                                                                                                          |
| ----------- | -------------------------------------------------------------------------------------------------------------------- |
| super_admin | `["*", "admin_users.view", "admin_users.create", "admin_users.update"]`                                              |
| admin       | `["users.*","vendors.*","products.*","orders.*","promotions.*","reports.view","settings.view","dashboard.view","orders.refund","disputes.view","disputes.resolve","reports.financial"]` |
| moderator   | `["vendors.view","vendors.verify","products.view","products.moderate","orders.view","reports.view","dashboard.view"]` |
| finance     | `["orders.view","reports.*","payouts.*","dashboard.view","orders.refund","reports.view","reports.financial"]`         |
| support     | `["users.view","orders.view","orders.update","disputes.*","reports.view","dashboard.view"]`                           |

**Note:** The `super_admin` USER account is NOT seeded in SQL. It is created at startup by `SeedService.SeedSuperAdmin()` so that bcrypt hashing remains in Go code. Credentials are provided via `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` environment variables.

---

## Migration History

| Version | File                                        | Description                                                 |
| ------- | ------------------------------------------- | ----------------------------------------------------------- |
| 000001  | `000001_init.up.sql`                        | Create extension, admin_roles, admin_users, admin_audit_logs tables; triggers; seed 5 built-in roles |
| 000002  | `000002_order_dispute_permissions.up.sql`   | Append `orders.refund`, `disputes.view`, `disputes.resolve` to admin role; append `orders.refund` to finance role |
| 000003  | `000003_report_permissions.up.sql`          | Append `reports.view` and `reports.financial` to admin and finance roles |
| 000004  | `000004_admin_users_permissions.up.sql`     | Append `admin_users.view`, `admin_users.create`, `admin_users.update` to super_admin role |

### Rollback SQL Summary

| Version | File                                          | Rollback Behaviour                                                                         |
| ------- | --------------------------------------------- | ------------------------------------------------------------------------------------------ |
| 000001  | `000001_init.down.sql`                        | Drop triggers, function, and all three tables in dependency order                          |
| 000002  | `000002_order_dispute_permissions.down.sql`   | Remove `orders.refund`, `disputes.view`, `disputes.resolve` from admin; `orders.refund` from finance |
| 000003  | `000003_report_permissions.down.sql`          | Remove `reports.view` and `reports.financial` from admin and finance roles                 |
| 000004  | `000004_admin_users_permissions.down.sql`     | No-op (super_admin wildcard already covers admin_users.*)                                  |

---

## Design Notes

1. **No inter-service tables.** `admin_db` contains only the three tables above. All domain data (users, vendors, products, orders, disputes) lives in the respective service databases and is accessed via internal REST calls. The admin service is a BFF aggregator.

2. **JSONB permissions array.** Storing permissions in a JSONB column (rather than a join table) avoids an extra query on every authenticated request and aligns with the permission-evaluation logic in the `RequirePermission` middleware, which iterates the in-memory slice loaded at JWT decode time.

3. **Partial unique indexes.** Both `idx_admin_roles_name` and `idx_admin_users_email` are partial indexes filtered on `deleted_at IS NULL`. This allows soft-deleted rows to coexist with new rows sharing the same email/name, which is the standard multi-tenant safety pattern.

4. **Audit log immutability.** `admin_audit_logs` has no `updated_at` and no UPDATE trigger. Rows are never modified; this is enforced by convention rather than DDL to avoid performance overhead from an INSERT-heavy append log.

5. **Migration runner.** Migrations are executed via `pkg/migrate/migrate.go` using `golang-migrate`. The migration table `schema_migrations` is created and managed automatically by the golang-migrate library; it is not part of the application schema.

---

**Document Version:** 1.0.0
**Last Updated:** 2026-04-08
**Service Port:** 8090
**Database:** admin_db (PostgreSQL)
**Previous:** [13-admin-service-api.md](../api-contracts/13-admin-service-api.md)
