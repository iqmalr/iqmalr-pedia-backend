# Architecture Decision Records - IqmalrPedia

This document records the significant architectural decisions made during the development of the IqmalrPedia platform. Each ADR describes the context, decision, rationale, and consequences.

---

## Table of Contents

| ID | Title | Status |
| :--- | :--- | :--- |
| [ADR-001](#adr-001-adoption-of-microservices-architecture) | Adoption of Microservices Architecture | Accepted |
| [ADR-002](#adr-002-backend-technology-stack-go--gin) | Backend Technology Stack (Go + Gin) | Accepted |
| [ADR-003](#adr-003-authentication-strategy-jwt--httponly-cookie) | Authentication Strategy (JWT + HttpOnly Cookie) | Accepted |
| [ADR-004](#adr-004-inter-service-communication-rest--rabbitmq) | Inter-Service Communication (REST & RabbitMQ) | Accepted |
| [ADR-005](#adr-005-deployment-infrastructure-kubernetes-on-vps) | Deployment Infrastructure (Kubernetes on VPS) | Accepted |
| [ADR-006](#adr-006-input-sanitization-strategy-bluemonday) | Input Sanitization Strategy (Bluemonday) | Accepted |
| [ADR-007](#adr-007-primary-key-strategy-uuidv7) | Primary Key Strategy (UUIDv7) | Accepted |
| [ADR-008](#adr-008-api-gateway-pattern-kong) | API Gateway Pattern (Kong) | Accepted |
| [ADR-009](#adr-009-media-storage-strategy-cloudinary) | Media Storage Strategy (Cloudinary) | Accepted |
| [ADR-010](#adr-010-full-text-search-engine-elasticsearch) | Full-Text Search Engine (Elasticsearch) | Accepted |
| [ADR-011](#adr-011-codebase-structure-monorepo) | Codebase Structure (Monorepo) | Accepted |
| [ADR-012](#adr-012-caching-strategy-redis) | Caching Strategy (Redis) | Accepted |
| [ADR-013](#adr-013-asynchronous-messaging-rabbitmq--outbox-pattern) | Asynchronous Messaging (RabbitMQ & Outbox Pattern) | Accepted |
| [ADR-014](#adr-014-observability-stack-prometheus-grafana-loki) | Observability Stack (Prometheus, Grafana, Loki) | Accepted |
| [ADR-015](#adr-015-testing-strategy-test-pyramid--testcontainers) | Testing Strategy (Test Pyramid & Testcontainers) | Accepted |
| [ADR-016](#adr-016-code-quality--static-analysis-golangci-lint) | Code Quality & Static Analysis (golangci-lint) | Accepted |
| [ADR-017](#adr-017-dashboard-data-source--elasticsearch-feature-scope) | Dashboard Data Source & Elasticsearch Feature Scope | Accepted |

---

## ADR-001: Adoption of Microservices Architecture

### Status
Accepted

### Context
IqmalrPedia is a multi-vendor e-commerce platform requiring high scalability and clear separation of concerns between business domains (User, Product, Transaction, Shipping). The system must be able to evolve independently, allowing teams to work on features in isolation.

### Decision
We have decided to adopt a **Microservices** architecture with a **Database-per-Service** pattern.

### Rationale
1.  **Scalability:** Services like Product or Transaction may have different resource requirements. With microservices, we can scale the `transaction` service independently during a flash sale without scaling the `auth` service.
2.  **Data Isolation:** Using separate databases (PostgreSQL) per service (`auth_db`, `product_db`, etc.) prevents tight coupling at the data level.
3.  **Technology Flexibility:** Although currently uniform using Go, this architecture allows specific services (like Search) to use different technologies (Elasticsearch) without impacting others.

### Consequences
*   **Complexity:** Operations become more complex. Kubernetes is required for orchestration.
*   **Data Consistency:** There are no distributed transactions (2PC). We must implement **Eventual Consistency** using RabbitMQ.
*   **Testing:** Integration testing becomes crucial as it involves network calls.

---

## ADR-002: Backend Technology Stack (Go + Gin)

### Status
Accepted

### Context
The platform requires a backend that is fast, efficient in memory usage, and capable of handling high concurrent requests. The PRD targets an API response time of < 200ms.

### Decision
Backend services will be built using **Go (Golang) 1.22+** with the **Gin** web framework.

### Rationale
1.  **Performance:** Go is a compiled language with performance close to C and a highly efficient concurrency model (Goroutines).
2.  **Gin Framework:** Chosen for being minimalist, fast, and having a mature middleware ecosystem.
3.  **Type Safety:** As a statically typed language, Go reduces runtime bugs as the codebase grows.

### Consequences
*   Higher learning curve compared to Node.js/Python for developers used to dynamic typing.
*   More boilerplate code compared to "magic" frameworks like Rails/Laravel.

---

## ADR-003: Authentication Strategy (JWT + HttpOnly Cookie)

### Status
Accepted

### Context
The system must authenticate requests from various clients (Web Browser, Mobile App) statelessly.

### Decision
We are using **JWT (JSON Web Token)** with an **Access Token + Refresh Token Rotation** strategy.
*   **Access Token:** Short-lived (15 minutes).
*   **Refresh Token:** Long-lived (7 days), stored in an HttpOnly Cookie (Web) or Secure Storage (Mobile).

### Rationale
1.  **Security:** HttpOnly Cookies protect against XSS attacks. Refresh token rotation minimizes the impact if a token is stolen.
2.  **Statelessness:** The Auth Service remains stateless for Access Token validation.

### Consequences
*   **CSRF:** Using Cookies requires CSRF protection (SameSite attribute).
*   **Token Blacklist:** Redis is required to store revoked tokens (blacklist) upon logout.

---

## ADR-004: Inter-Service Communication (REST & RabbitMQ)

### Status
Accepted

### Context
Microservices need to communicate, both for immediate responses and deferred processing.

### Decision
*   **Synchronous (REST API):** For critical operations requiring an immediate response (e.g., Check Stock).
*   **Asynchronous (RabbitMQ):** For event-driven processes (e.g., Send Email, Update Search Index).

### Rationale
*   **REST** is easy to debug and supported by all clients.
*   **RabbitMQ** ensures message durability and reliability.

### Consequences
*   REST over HTTP has network overhead. If latency becomes an issue, migration to gRPC should be considered.
*   Developers must handle failure scenarios (retry, circuit breaker).

---

## ADR-005: Deployment Infrastructure (Kubernetes on VPS)

### Status
Accepted

### Context
This project aims for operational cost (OPEX) efficiency. Managed Cloud Services are too expensive.

### Decision
The entire stack is deployed on a **VPS** using **Kubernetes (K3s)**. Databases are self-hosted within the cluster.

### Rationale
1.  **Cost:** VPS is significantly cheaper than managed cloud services.
2.  **Portability:** Kubernetes manifests are vendor-agnostic.

### Consequences
*   **Maintenance:** The team is fully responsible for backups, patching, and cluster monitoring.
*   **Reliability:** Requires a robust monitoring setup.

---

## ADR-006: Input Sanitization Strategy (Bluemonday)

### Status
Accepted

### Context
The platform accepts diverse text inputs (Product descriptions, Reviews), opening opportunities for XSS attacks.

### Decision
All string inputs are sanitized using the **Bluemonday** library at the Service layer.

### Rationale
Prevents XSS by stripping dangerous HTML/Script tags before storing them in the DB.

### Consequences
*   Requires strict policy definition.
*   Users cannot use free HTML, only allowed tags.

---

## ADR-007: Primary Key Strategy (UUIDv7)

### Status
Accepted

### Context
Auto-increment is not ideal for distributed systems (predictable, hard to sync). UUID v4 causes index fragmentation.

### Decision
Use **UUID version 7 (UUIDv7)** as the Primary Key.

### Rationale
1.  **Time-Ordered:** Makes INSERTs sequential, preventing index fragmentation.
2.  **Uniqueness:** Can be generated independently by any service.

### Consequences
*   Storage size is larger (16 bytes) compared to Integers.
*   Requires specific logic in the application or DB extension to generate.

---

## ADR-008: API Gateway Pattern (Kong)

### Status
Accepted

### Context
Microservices are scattered across different ports. They cannot be exposed to the public directly.

### Decision
Use **Kong API Gateway** as the Single Entry Point.

### Rationale
1.  **Security:** Handles SSL, Rate Limiting, and initial token validation.
2.  **Abstraction:** Clients do not need to know the physical location of services.

### Consequences
*   **Latency:** Adds one network "hop".
*   **SPOF:** Kong must be deployed with High Availability.

---

## ADR-009: Media Storage Strategy (Cloudinary)

### Status
Accepted

### Context
Storing files on local disks is not scalable and burdens the backend.

### Decision
Use **Cloudinary**. Uploads are done directly from the Client via Presigned URLs.

### Rationale
1.  **Offloading:** Go servers do not process binary files.
2.  **Transformation:** Automatically resizes/converts images.

### Consequences
*   **Cost:** Costs are based on usage.
*   **Vendor Lock-in:** Migration is needed if switching providers.

---

## ADR-010: Full-Text Search Engine (Elasticsearch)

### Status
Accepted

### Context
`LIKE` queries in PostgreSQL are insufficient for complex e-commerce search features.

### Decision
Use **Elasticsearch** for the Search Service.

### Rationale
High text search performance and relevance scoring features.

### Consequences
*   **Data Duplication:** Data is stored in two places (DB & ES).
*   **Eventual Consistency:** There is a short delay between data updates and appearance in search.

---

## ADR-011: Codebase Structure (Monorepo)

### Status
Accepted

### Context
Many services and shared libraries depend on each other.

### Decision
**Monorepo** structure within a single Git repository (`apps/`, `services/`, `pkg/`).

### Rationale
1.  **Code Sharing:** Easy to import shared libraries.
2.  **Atomic Commits:** API and Service changes can be in one commit.

### Consequences
*   **CI Scaling:** Pipelines can be slow, requiring selective CI.

---

## ADR-012: Caching Strategy (Redis)

### Status
Accepted

### Context
Some data is accessed very frequently (hot data) and burdens the DB.

### Decision
Use **Redis** for Distributed Cache, Session Store, and Rate Limiting.

### Rationale
Sub-millisecond latency and reduces Read load on PostgreSQL.

### Consequences
*   **Consistency:** Risk of stale data. Requires manual Cache Invalidation.
*   **Memory:** Redis relies on RAM, requiring monitoring.

---

## ADR-013: Asynchronous Messaging (RabbitMQ & Outbox Pattern)

### Status
Accepted

### Context
Async communication must be reliable. Events must not be lost.

### Decision
Use **RabbitMQ** with the **Transaction Outbox** pattern.

### Rationale
1.  **RabbitMQ:** Suitable for complex routing.
2.  **Outbox Pattern:** Guarantees events are not lost even if the broker is down (stored in local DB first).

### Consequences
*   **Complexity:** Requires an `outbox_events` table and a poller worker.

---

## ADR-014: Observability Stack (Prometheus, Grafana, Loki)

### Status
Accepted

### Context
Debugging microservices without visibility is impossible.

### Decision
Stack: **Prometheus** (Metrics), **Grafana** (Dashboard), **Loki** (Logs).

### Rationale
Open-source, integrates well with Kubernetes, and free.

### Consequences
*   **Storage:** Logs & metrics consume disk space, requiring a retention policy.

---

## ADR-015: Testing Strategy (Test Pyramid & Testcontainers)

### Status
Accepted

### Context
Unit tests mocking the DB often give false positives. E2E tests are expensive.

### Decision
Adopt the **Testing Pyramid** with **Testcontainers** for Integration Tests.

### Tools & Coverage

| Type              | Coverage Target  | Tools                          |
| ----------------- | ---------------- | ------------------------------ |
| Unit Tests        | > 80%            | `testing`, `testify`, `gomock` |
| Integration Tests | > 60%            | `testcontainers-go`            |
| E2E Tests         | Critical flows   | Cypress/Playwright             |
| **Load Tests**    | **Peak traffic** | **k6**                         |
| Security Tests    | OWASP Top 10     | OWASP ZAP                      |

### Rationale
*   **Testcontainers:** Ensures SQL queries actually run in a real DB environment (isolation).
*   **k6:** For performance validation before release.

### Consequences
*   **CI Requirement:** CI must support Docker.
*   **Execution Time:** Integration tests are slower.

---

## ADR-016: Code Quality & Static Analysis (golangci-lint)

### Status
Accepted

### Context
Maintaining code consistency and preventing common bugs automatically.

### Decision
Mandatory use of **golangci-lint** in pre-commit hooks and CI/CD.

### Rationale
Automates reviews for small things (formatting, unhandled errors) to focus reviews on logic.

### Consequences
Developers must fix warnings before pushing.

---

## ADR-017: Dashboard Data Source & Elasticsearch Feature Scope

### Status
Accepted

### Context
Milestone M6 (Admin & Reporting) membutuhkan dashboard dengan KPIs, charts, dan report generation. Perlu diputuskan apakah data source untuk dashboard menggunakan PostgreSQL atau Elasticsearch. Selain itu, perlu dievaluasi fitur Elasticsearch mana yang sudah diimplementasi, mana yang belum, dan apakah fitur tambahan diperlukan.

### Decision

#### A. Dashboard Data Source: PostgreSQL

Dashboard admin (M6) akan menggunakan **PostgreSQL** sebagai data source utama, bukan Elasticsearch.

**Rationale:**
1.  **Data sudah tersedia.** Analytics data (`search_queries`, `search_clicks`, `search_field_boost`) sudah di PostgreSQL. Data order, user, vendor, product juga di PostgreSQL masing-masing service.
2.  **Query pattern cocok.** Dashboard membutuhkan aggregasi terstruktur (`COUNT`, `GROUP BY`, `SUM`, window functions) — ini kekuatan SQL dengan query yang predictable.
3.  **Volume terjangkau.** Untuk skala saat ini, PostgreSQL mampu handle reporting queries tanpa bottleneck.
4.  **Operational simplicity.** Tidak perlu maintain pipeline indexing tambahan ke Elasticsearch hanya untuk dashboard.
5.  **Separation of concerns.** Elasticsearch tetap fokus untuk search & discovery (customer-facing), PostgreSQL untuk reporting & analytics (admin-facing).

**Kapan re-evaluate:**
- Volume analytics > 100 juta row/hari
- Butuh real-time aggregation langsung dari product/vendor index di Elasticsearch
- Butuh text analysis/clustering pada search terms (ML-level analytics, deferred ke M8)

#### B. Elasticsearch Feature Audit

Evaluasi fitur Elasticsearch berdasarkan kebutuhan e-commerce platform:

| Fitur | Status | Keterangan |
|-------|--------|------------|
| **Full-Text Search** | ✅ Sudah | Multi-match query dengan field boosts (`name^3`, `description`, `sku`), fuzziness AUTO, n-gram analysis |
| **Inverted Index** | ✅ Built-in | Bukan fitur yang perlu diimplementasi — ini adalah mekanisme internal Elasticsearch. Semua field text otomatis menggunakan inverted index |
| **Fuzzy Search** | ✅ Sudah | Fuzziness `AUTO` pada multi-match query dan fuzziness `1` pada completion suggester untuk typo tolerance |
| **Aggregations** | ✅ Sudah | 7+ tipe: categories (terms), brands (nested), price ranges, locations, rating distribution, price stats, attribute facets |
| **Autocomplete** | ✅ Sudah | Completion suggester dengan fuzzy matching, skip duplicates, product & category suggestions |
| **ELK Stack** | ⏳ Tidak perlu sekarang | Lihat detail di bawah |

##### Detail: ELK Stack (Elasticsearch, Logstash, Kibana)

**Status saat ini:** Hanya menggunakan **E** (Elasticsearch) untuk search. Belum menggunakan Logstash atau Kibana.

**Apakah perlu?**

| Komponen | Kebutuhan | Keputusan |
|----------|-----------|-----------|
| **Logstash** | Pipeline untuk ingest log/data ke Elasticsearch | **Tidak perlu.** Data sync sudah pakai RabbitMQ consumer. Log collection sudah ada di ADR-014 (Loki). Menambah Logstash = duplikasi fungsi |
| **Kibana** | Visualisasi & dashboard Elasticsearch | **Tidak perlu sekarang.** Dashboard admin dibangun custom (Next.js) dengan data dari PostgreSQL. Kibana hanya berguna jika tim ops butuh ad-hoc query langsung ke ES index — pertimbangkan di M8 untuk internal tooling |
| **Full ELK** | Centralized logging & analytics | **Tidak perlu.** Stack observability sudah diputuskan di ADR-014: Prometheus + Grafana + Loki. Menambah ELK = overhead operasional ganda tanpa benefit tambahan yang jelas |

**Kapan re-evaluate ELK:**
- Jika Loki tidak memenuhi kebutuhan log query yang kompleks
- Jika butuh Kibana untuk tim non-engineer (business analyst) explore data search secara ad-hoc
- Jika volume log > kapasitas Loki

### Consequences

*   **PostgreSQL untuk dashboard** berarti report queries bisa membebani database service yang sama dengan production read/write. Mitigasi: gunakan read replica atau materialized views untuk heavy reports.
*   **Tidak menambah ELK** berarti tim ops tidak punya GUI untuk ad-hoc explore Elasticsearch. Mitigasi: admin search config endpoints sudah tersedia via API.
*   **Semua fitur ES inti sudah terimplementasi** — tidak ada gap kritikal yang menghalangi M6. Fitur search saat ini sudah production-grade untuk kebutuhan e-commerce.