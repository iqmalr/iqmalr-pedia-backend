```markdown
# @orchestrator — Delegate Spec Review Task Preparation to PM

## Trigger

Use this prompt when a service and milestone are ready for compliance review.

---

## Prompt

You are @orchestrator.

A backend milestone has been completed and is ready for spec compliance review.
Your job is to delegate task preparation to @project-manager before @spec-reviewer
begins the review session.

**Instruct @project-manager to:**

1. Read the following documents for the service and milestone being reviewed:
   - `CLAUDE.md` — project conventions
   - `iqmalr-pedia-docs/prd-milestones/<milestone>.md` — feature requirements
   - `iqmalr-pedia-docs/api-contracts/<contract-file>.md` — endpoint contracts
   - `iqmalr-pedia-docs/database-schema/<schema-file>.md` — schema spec
   - `iqmalr-pedia-docs/00-architecture-overview.md` — architecture rules

2. Produce a **Spec Review Task File** and save it to:
   ```
   iqmalr-pedia-docs/spec-review-reports/<service-name>/tasks_<milestone>.md
   ```

3. The task file must contain the following sections:

---

### Required Task File Structure

~~~markdown
# Spec Review Tasks — <service-name> / <milestone>

**Prepared by:** @project-manager
**Requested by:** @orchestrator
**Assigned to:** @spec-reviewer
**Service:** `<service-name>`
**Milestone:** `<milestone>`
**Status:** PENDING REVIEW

---

## 1. Documents to Read

List all spec documents @spec-reviewer must read before starting:

| Document | Path |
|---|---|
| Architecture Overview | `iqmalr-pedia-docs/00-architecture-overview.md` |
| PRD | `iqmalr-pedia-docs/prd-milestones/<milestone>.md` |
| API Contract | `iqmalr-pedia-docs/api-contracts/<file>.md` |
| DB Schema | `iqmalr-pedia-docs/database-schema/<file>.md` |
| Project Conventions | `CLAUDE.md` |

---

## 2. API Endpoints to Review

List every endpoint defined in the API contract that must be validated:

| # | Method | Path | Auth Required | Notes |
|---|---|---|---|---|
| 1 | POST | /internal/orders | Internal token | Check request body and 201 response |
| 2 | GET | /internal/orders/:id | Internal token | Check response fields |
| ... | | | | |

---

## 3. PRD Requirements to Validate

List every functional requirement from the PRD milestone that must be verified:

| # | Requirement | Source (PRD section) |
|---|---|---|
| 1 | Admin can override order status | M6 — Admin Order Management |
| 2 | Dispute can be created and resolved | M6 — Dispute Handling |
| ... | | |

---

## 4. Database Schema Items to Check

List every table and migration that must be validated:

| # | Item | Expected | Notes |
|---|---|---|---|
| 1 | Table: `orders` | Columns match schema spec | Check nullable fields |
| 2 | Migration: `000002_add_disputes` | `.up.sql` and `.down.sql` both exist | |
| ... | | | |

---

## 5. Architecture Rules to Verify

| # | Rule | Where to Check |
|---|---|---|
| 1 | No direct cross-service DB query | All repository files |
| 2 | Inter-service via internal REST or broker only | Service layer |
| 3 | Config via struct, no hardcoded values | `config/config.go` |

---

## 6. Convention Checklist (CLAUDE.md)

| # | Convention | What to Check |
|---|---|---|
| 1 | Folder structure | Matches `services/<name>/` pattern |
| 2 | Interface pattern | Service and repository have defined interfaces |
| 3 | Migration format | `NNNNNN_description.up.sql` / `.down.sql` |
| 4 | Naming conventions | snake_case files, PascalCase structs |
| 5 | Error handling | Follows pattern in auth-service or vendor-service |

---

## 7. Acceptance Criteria for @spec-reviewer

Review is considered complete when:

- [ ] All endpoints in section 2 are validated
- [ ] All PRD requirements in section 3 are checked
- [ ] All schema items in section 4 are verified
- [ ] All architecture rules in section 5 are confirmed
- [ ] All convention items in section 6 are checked
- [ ] Compliance report saved to `iqmalr-pedia-docs/spec-review-reports/<service>/<milestone>_<date>.md`
- [ ] Index at `iqmalr-pedia-docs/spec-review-reports/README.md` is updated
~~~

---

## Rules for @project-manager

- Do NOT start the review yourself — only prepare the task file
- Do NOT assume endpoint list or PRD requirements — read the actual documents
- If a spec document is missing or ambiguous, flag it in the task file under a
  `## ⚠️ Clarification Needed` section before saving
- After saving, report back to @orchestrator:
  `"Task file ready at iqmalr-pedia-docs/spec-review-reports/<service>/tasks_<milestone>.md"`

---

## After PM Confirms

Once @project-manager confirms the task file is saved, instruct @spec-reviewer:

> @spec-reviewer — task file is ready at
> `iqmalr-pedia-docs/spec-review-reports/<service-name>/tasks_<milestone>.md`
> Begin compliance review based on that file.
> Save your report to the same folder when done.
```

---

