# IqmalrPedia - Architecture Overview

## Document Information

| Attribute    | Value                            |
| ------------ | -------------------------------- |
| Project Name | IqmalrPedia                      |
| Repo BE         | https://github.com/iqmalr/iqmalr-pedia-backend      |
| Repo FE (Vendor)         | https://github.com/iqmalr/      |
| Repo FE ()         | https://github.com/iqmalr/      |
| Repo FE ()         | https://github.com/iqmalr/      |
| Type         | Multi-Vendor E-Commerce Platform |
| Tech Stack   | Go (Golang) + Gin Framework      |
| Version      | 1.1.0                            |
| Last Updated | 2026-04-15                       |

---

## Quick Navigation - Cara Membaca Dokumentasi

### Urutan Pembacaan untuk Memulai Project

```
┌─────────────────────────────────────────────────────────────────┐
│  STEP 1: Mulai dari sini (File ini)                             │
│     Pahami arsitektur keseluruhan & tech stack                  │
└─────────────────────────────┬───────────────────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│  STEP 2: Baca Database Schema Overview                          │
│     database-schema/01-database-schema-overview.md              │
│     Pahami struktur database & relasi antar service             │
└─────────────────────────────┬───────────────────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│  STEP 3: Baca PRD Milestone M1                                  │
│     prd-milestones/M1-foundation-auth.md                        │
│     Pahami scope, user stories, & acceptance criteria           │
└─────────────────────────────┬───────────────────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│  STEP 4: Baca Detail Database & API per Service                 │
│     database-schema/02-auth-database.md                         │
│     api-contracts/01-auth-service-api.md                        │
│     sequence-diagrams/01-auth-flow-sequence.md                  │
│     Pelajari detail implementasi per service                    │
└─────────────────────────────────────────────────────────────────┘
```

---

## Daftar Dokumen per Kebutuhan

### Saya mau mulai coding, baca apa?

| Urutan | Dokumen                                          | Keterangan              |
| ------ | ------------------------------------------------ | ----------------------- |
| 1      | **File ini**                                     | Pahami arsitektur       |
| 2      | `database-schema/01-database-schema-overview.md` | Overview database       |
| 3      | `prd-milestones/M1-foundation-auth.md`           | Scope milestone pertama |
| 4      | `database-schema/02-auth-database.md`            | Schema Auth Service     |
| 5      | `api-contracts/01-auth-service-api.md`           | Endpoints Auth Service  |
| 6      | `sequence-diagrams/01-auth-flow-sequence.md`     | Flow diagram Auth       |

### Saya mau setup infrastruktur, baca apa?

| Dokumen                                          | Keterangan          |
| ------------------------------------------------ | ------------------- |
| `database-schema/01-database-schema-overview.md` | Database instances  |
| `database-schema/11-search-index.md`             | Elasticsearch setup |
| `prd-milestones/M1-foundation-auth.md`           | Infra requirements  |

### Saya mau implementasi fitur tertentu?

| Fitur              | Database Schema               | API Contract                     | Sequence Diagram                  | PRD |
| ------------------ | ----------------------------- | -------------------------------- | --------------------------------- | --- |
| Authentication     | `02-auth-database.md`         | `01-auth-service-api.md`         | `01-auth-flow-sequence.md`        | M1  |
| User Profile       | `03-user-database.md`         | `02-user-service-api.md`         | `01-auth-flow-sequence.md`        | M1  |
| Vendor             | `04-vendor-database.md`       | `03-vendor-service-api.md`       | `02-product-flow-sequence.md`     | M2  |
| Product            | `05-product-database.md`      | `04-product-service-api.md`      | `02-product-flow-sequence.md`     | M2  |
| Search             | `11-search-index.md`          | `05-search-service-api.md`       | `04-search-flow-sequence.md`      | M3  |
| Transaction/Order  | `06-transaction-database.md`  | `06-transaction-service-api.md`  | `03-transaction-flow-sequence.md` | M4  |
| Shipping           | `07-shipping-database.md`     | `07-shipping-service-api.md`     | `03-transaction-flow-sequence.md` | M5  |
| Promotion          | `08-promotion-database.md`    | `08-promotion-service-api.md`    | `03-transaction-flow-sequence.md` | M5  |
| Notification       | `09-notification-database.md` | `09-notification-service-api.md` | -                                 | M5  |
| Media (Cloudinary) | `10-media-database.md`        | `10-media-service-api.md`        | -                                 | M2  |
| Admin & Reporting  | `12-admin-database.md`        | `13-admin-service-api.md`        | -                                 | M6  |

---

## System Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              CLIENT APPLICATIONS                             │
│  ┌───────────────────┐  ┌───────────────────┐  ┌───────────────────┐        │
│  │   Customer App    │  │    Vendor App     │  │    Admin App      │        │
│  │   (Next.js)       │  │    (Next.js)      │  │    (Next.js)      │        │
│  │   Port: 3000      │  │    Port: 3001     │  │    Port: 3002     │        │
│  └─────────┬─────────┘  └─────────┬─────────┘  └─────────┬─────────┘        │
└────────────┼────────────────────────┼────────────────────────┼───────────────┘
             │                        │                        │
             └────────────────────────┼────────────────────────┘
                                      │ REST API (HTTP/JSON)
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              API GATEWAY (Kong)                              │
│                    - Rate Limiting  - Authentication                         │
│                    - Request Routing  - SSL Termination                      │
│                              Port: 80/443                                    │
└─────────────────────────────────┬───────────────────────────────────────────┘
                                  │
       ┌──────────────────────────┼──────────────────────────┐
       │                          │                          │
       ▼                          ▼                          ▼
┌─────────────┐          ┌─────────────┐          ┌─────────────┐
│ Auth Svc    │          │ User Svc    │          │ Vendor Svc  │
│ (Go/Gin)    │          │ (Go/Gin)    │          │ (Go/Gin)    │
│ Port: 8081  │          │ Port: 8082  │          │ Port: 8083  │
└──────┬──────┘          └──────┬──────┘          └──────┬──────┘
       │                        │                        │
       ▼                        ▼                        ▼
┌─────────────┐          ┌─────────────┐          ┌─────────────┐
│ Product Svc │          │ Search Svc  │          │ Trans Svc   │
│ (Go/Gin)    │          │ (Go/Gin)    │          │ (Go/Gin)    │
│ Port: 8084  │          │ Port: 8085  │          │ Port: 8086  │
└──────┬──────┘          └──────┬──────┘          └──────┬──────┘
       │                        │                        │
       ▼                        ▼                        ▼
┌─────────────┐          ┌─────────────┐          ┌─────────────┐
│ Ship Svc    │          │ Promo Svc   │          │ Notif Svc   │
│ (Go/Gin)    │          │ (Go/Gin)    │          │ (Go/Gin)    │
│ Port: 8087  │          │ Port: 8088  │          │ Port: 8089  │
└──────┬──────┘          └──────┬──────┘          └──────┬──────┘
       │                        │                        │
       ▼                        ▼                        │
┌─────────────┐          ┌─────────────┐                 │
│ Media Svc   │          │ Admin Svc   │                 │
│ (Go/Gin)    │          │ (Go/Gin)    │                 │
│ Port: 8090  │          │ Port: 8091  │                 │
└──────┬──────┘          └──────┬──────┘                 │
       │                        │                        │
       └────────────────────────┼────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           INFRASTRUCTURE LAYER                               │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │ PostgreSQL  │  │   Redis     │  │ RabbitMQ    │  │Elasticsearch│         │
│  │ (Per Svc)   │  │  (Cache)    │  │ (Message)   │  │  (Search)   │         │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘         │
│                                                                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │ Cloudinary  │  │ Kubernetes  │  │ Prometheus/ │  │ Loki/       │         │
│  │  (Media)    │  │ (K3s/VPS)   │  │  Grafana    │  │ Promtail    │         │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Microservices Overview

| Service                  | Port | Database        | Description                                    | Status |
| ------------------------ | ---- | --------------- | ---------------------------------------------- | ------ |
| **Auth Service**         | 8081 | auth_db         | Authentication, authorization, JWT tokens      | Done   |
| **User Service**         | 8082 | user_db         | User profiles, addresses, preferences          | Done   |
| **Vendor Service**       | 8083 | vendor_db       | Vendor management, verification, payouts       | Done   |
| **Product Service**      | 8084 | product_db      | Products, variants, categories, inventory      | Done   |
| **Search Service**       | 8085 | search_db       | Elasticsearch integration, search API          | Done   |
| **Transaction Service**  | 8086 | transaction_db  | Orders, payments, cart, checkout               | Active |
| **Shipping Service**     | 8087 | shipping_db     | RajaOngkir rates, province/city, address validation | Done |
| **Promotion Service**    | 8088 | promotion_db    | Coupons, flash sales, vouchers, loyalty points | Done   |
| **Notification Service** | 8089 | notification_db | Email (Mailtrap), in-app notifications         | Done   |
| **Media Service**        | 8090 | media_db        | Cloudinary upload, image variants, RBAC        | Done   |
| **Admin Service**        | 8091 | admin_db        | Admin dashboard, reports, moderation, RBAC     | Done   |

---

## Tech Stack

### Backend (Go Stack)

| Component                   | Technology                  | Version   | Notes                               |
| --------------------------- | --------------------------- | --------- | ----------------------------------- |
| **Language**                | **Go (Golang)**             | **1.26**  | High performance, concurrent        |
| **HTTP Framework**          | **Gin**                     | **v1.9+** | Fast, minimalist web framework      |
| **Database Driver**         | **pgx**                     | v5        | High-performance PostgreSQL driver  |
| **ORM / Query Builder**     | **GORM**                    | v1.25     | (Opsional) Bisa diganti SQLC/Ent    |
| **Dependency Injection**    | **Manual (cmd/main.go)**    | -         | Simple constructor injection        |
| **Configuration**           | **Viper**                   | v1.18     | Environment variables, config files |
| **Validation**              | **go-playground/validator** | v10       | Tag-based validation                |
| **Security (Sanitization)** | **Bluemonday**              | latest    | HTML sanitization (Anti-XSS)        |
| **Security (Rate Limit)**   | **uber-go/rate**            | latest    | Token bucket rate limiter           |
| **HTTP Client**             | **Resty / net/http**        | latest    | Untuk komunikasi antar service      |
| **Database Migration**      | **golang-migrate**          | v4        | CLI & library migration             |
| **Logging**                 | **Zap**                     | latest    | Structured, blazing fast logging    |
| **JWT**                     | **golang-jwt/jwt**          | v5        | Auth tokens implementation          |
| **Messaging**               | **amqp091-go**              | v1.9      | RabbitMQ driver                     |

### Frontend

| Component        | Technology      | Version           |
| ---------------- | --------------- | ----------------- |
| Framework        | Next.js         | 14.x (App Router) |
| Language         | TypeScript      | 5.x               |
| Styling          | Tailwind CSS    | 3.x               |
| UI Components    | shadcn/ui       | latest            |
| State Management | Zustand         | 4.x               |
| Form Handling    | React Hook Form | 7.x               |
| Data Fetching    | TanStack Query  | 5.x               |

### Infrastructure & Tools

| Component               | Technology           |
| ----------------------- | -------------------- |
| Containerization        | Docker               |
| Container Orchestration | Kubernetes (K3s/K8s) |
| API Gateway             | Kong                 |
| Media Storage           | Cloudinary           |
| Monitoring              | Prometheus + Grafana |
| Logging                 | Loki + Grafana       |
| Error Tracking          | Sentry               |
| CI/CD                   | GitHub Actions       |
| **Code Quality**        | **golangci-lint**    |
| **Load Testing**        | **k6**               |

### External Services

| Service              | Purpose                                | Status      |
| -------------------- | -------------------------------------- | ----------- |
| **RajaOngkir**       | Domestic shipping rates & city data    | Integrated  |
| **Cloudinary**       | Media upload, transformation, CDN      | Integrated  |
| **Mailtrap**         | Transactional email (dev/staging)      | Integrated  |
| Stripe               | Payment gateway                        | Planned (M7)|
| Google Analytics     | Analytics                              | Planned (M7)|
| Sentry               | Error tracking                         | Planned (M8)|

---

## Project Structure

### Go Monorepo Structure (Recommended)

```
iqmalr-pedia/
├── services/                  # Backend Microservices (Go 1.26 + Gin)
│   ├── auth-service/          # Port 8081 — JWT, OAuth, sessions
│   ├── user-service/          # Port 8082 — profiles, addresses
│   ├── vendor-service/        # Port 8083 — vendor management
│   ├── product-service/       # Port 8084 — products, categories, reviews
│   ├── search-service/        # Port 8085 — Elasticsearch search & suggest
│   ├── transaction-service/   # Port 8086 — orders, payments, cart, checkout
│   ├── shipping-service/      # Port 8087 — RajaOngkir, shipping cost
│   ├── promotion-service/     # Port 8088 — coupons, flash sales, loyalty
│   ├── notification-service/  # Port 8089 — email (Mailtrap)
│   ├── media-service/         # Port 8090 — Cloudinary upload, variants
│   └── admin-service/         # Port 8091 — dashboard, reports, moderation
│
├── iqmalr-pedia-docs/         # Project Documentation
│   ├── api-contracts/         # API endpoint specs per service
│   ├── database-schema/       # Database schema docs per service
│   ├── prd-milestones/        # PRD per milestone (M1-M8)
│   └── sequence-diagrams/     # Flow diagrams
│
├── tests/
│   └── k6/                    # k6 load test scripts (auth, search, shipping, etc.)
│
├── infrastructure/
│   ├── docker/                # Docker configs (Kong, Postgres init)
│   ├── k8s/                   # Kubernetes manifests (Kustomize)
│   │   ├── base/              # Namespace, ConfigMap, Secrets, Deployments
│   │   └── overlays/          # dev/ and prod/ patches
│   ├── prometheus/            # prometheus.yml scrape config
│   ├── loki/                  # Loki log aggregation config
│   ├── promtail/              # Promtail Docker SD config
│   └── grafana/               # Grafana provisioning (datasources)
│
├── docker-compose.yml         # Full stack: 11 services + infra + observability
└── .golangci.yml              # golangci-lint v2 config
```

### Single Service Structure (Standard Go Layout)

Struktur di dalam satu service (contoh: `auth-service`). Menggunakan pola **Clean Architecture**.

```
services/auth-service/
├── cmd/
│   └── main.go                # Entry point aplikasi
│
├── internal/                  # Private code
│   ├── domain/                # Entities/Models (User.go, Token.go)
│   ├── handler/               # HTTP Handlers (Controllers)
│   │   ├── auth_handler.go
│   │   └── routes.go          # Route definitions
│   ├── service/               # Business Logic Layer
│   │   └── auth_service.go
│   ├── repository/            # Data Access Layer
│   │   └── auth_repository.go
│   └── dto/                   # Data Transfer Objects
│
├── migrations/                # Database migration files (.sql)
├── Dockerfile
├── .env
└── README.md
```

---

## Getting Started Checklist

### Prerequisites

- **Go (Golang) 1.26+** installed
- Docker & Docker Compose installed
- PostgreSQL installed (or use Docker)
- Redis installed (or use Docker)
- **Make** installed (for running tasks)
- IDE (VS Code with Go extension or GoLand)

### Development Setup Order

```
STEP 1: Setup Environment
├── Install Go, Docker
├── git clone <repo>
└── Setup .env file

STEP 2: Initialize Project
├── go mod init github.com/username/iqmalrpedia
├── Setup /pkg (shared libs)
└── Setup Docker Compose (Postgres, Redis, RabbitMQ)

STEP 3: Implement M1 - Foundation (Auth Service)
├── Setup Gin Router
├── Connect DB (pgx/Gorm)
├── Implement Repository (DB interaction)
├── Implement Service (Logic & Bluemonday Sanitization)
├── Implement Handler (HTTP)
├── Setup Wire (Dependency Injection)
├── Run Migration
└── Testing (Unit & Integration)

STEP 4: Quality Assurance
├── Run golangci-lint
├── Run Unit Tests (Coverage > 80%)
└── Run k6 Load Test

STEP 5: Continue with M2-M8
└── Follow PRD milestones sequentially
```

### API Gateway (Kong)

Setelah Auth dan User service berjalan, satu entry point bisa dipakai via Kong:

1. **Jalankan Kong:** dari root repo, `docker compose up -d`.
2. **Entry point:** http://localhost:8000 — request ke `/api/v1/auth` dan `/api/v1/users` di-proxy ke auth-service (8081) dan user-service (8082).
3. **Detail:** lihat `infrastructure/docker/README.md` di repo untuk cara menjalankan dan testing.

Konfigurasi deklaratif: `infrastructure/docker/kong/kong.yml`.

---

## Deployment Architecture

Bagian ini menjelaskan strategi deployment menggunakan **VPS (Virtual Private Server)** dengan **Kubernetes** untuk orkestrasi container. Arsitektur ini dirancang untuk mengoptimalkan biaya operasional (OPEX) dengan menghapus ketergantungan pada managed cloud services yang mahal, namun tetap menjaga kualitas dan skalabilitas.

### Kubernetes on VPS

Platform di-deploy menggunakan cluster Kubernetes (disarankan menggunakan **K3s** untuk ringannya atau **Kubeadm** untuk setup standar) di atas VPS (contoh: DigitalOcean, Linode, atau Vultr).

#### Namespace Strategy
Untuk mengisolasi lingkungan dan resource:
- `iqmalrpedia-dev`: Lingkungan pengembangan/staging.
- `iqmalrpedia-prod`: Lingkungan produksi.

#### Workloads & Manifests
Setiap microservice didefinisikan sebagai **Deployment** object.

**Struktur Manifests (`infrastructure/k8s/`):**
```text
infrastructure/k8s/
├── base/
│   ├── namespace/           # Namespace, ConfigMap, Secrets
│   ├── infra/               # PostgreSQL, Redis, RabbitMQ, Elasticsearch
│   ├── services/            # 11 Go service Deployments + Services
│   └── kustomization.yml
├── overlays/
│   ├── dev/                 # Single replica, reduced ES heap
│   └── prod/                # 2 replicas for critical services
```

**Target VPS:** 4 core / 8GB RAM (k3s single-node).

**Resource Budget per Go Service:**
- **Requests:** CPU `25m`, Memory `32Mi`
- **Limits:** CPU `150m`, Memory `128Mi`
- **Probes:** `livenessProbe` → `/health`, `readinessProbe` → `/ready`
- **Metrics:** `/metrics` (Prometheus promhttp)

**Deploy:** `kubectl apply -k infrastructure/k8s/overlays/prod/`

#### Networking & Ingress
Karena menggunakan VPS (bukan Cloud Provider Load Balancer), strategi networking adalah:
1.  **Ingress Controller:** NGINX Ingress Controller.
2.  **SSL Management:** Cert-Manager (untuk automatis Let's Encrypt SSL).
3.  **Load Balancing:** Jika hanya 1 Node VPS, Ingress Controller bisa di-expose via `hostPort` atau `NodePort`. Jika multi-node, bisa menggunakan **MetalLB** (Load Balancer bare-metal) untuk mengelola IP eksternal.

### VPS Infrastructure Diagram

Berikut adalah arsitektur fisik pada VPS:

```
┌─────────────────────────────────────────────────────────────────────┐
│                           INTERNET (DNS)                            │
└───────────────────────────────┬─────────────────────────────────────┘
                                │
                      ┌─────────▼─────────┐
                      │   VPS Instance    │
                      │  (Public IP: X.X) │
                      │                   │
                      │ ┌───────────────┐ │
                      │ │  NGINX/Ingress│ │ (Port 80/443)
                      │ └───────┬───────┘ │
                      │         │         │
                      │ ┌───────▼───────┐ │
                      │ │  Kubernetes   │ │
                      │ │   Cluster     │ │
                      │ │               │ │
                      │ │ ┌───────────┐ │ │
                      │ │ │Microservice│ │ │
                      │ │ │  Pods     │ │ │
                      │ │ └─────┬─────┘ │ │
                      │ │       │       │ │
                      │ │ ┌─────▼─────┐ │ │
                      │ │ │ Persistent │ │ │
                      │ │ │  Volumes   │ │ │
                      │ │ └───────────┘ │ │
                      │ └───────────────┘ │
                      │                   │
                      └───────────────────┘
```

### Self-Hosted Services on Kubernetes

Menggantikan managed services (AWS RDS/ElastiCache) dengan pod Kubernetes:

1.  **Database (PostgreSQL):**
    -   Di-deploy sebagai **StatefulSet** untuk memastikan identitas pod dan storage stabil.
    -   Menggunakan **PersistentVolumeClaim** (PVC) untuk menyimpan data di disk VPS.
    -   **Backup:** Menggunakan script CronJob Kubernetes untuk `pg_dump` dan upload ke S3-compatible storage (seperti Backblaze B2 atau MinIO di server lain).

2.  **Cache (Redis):**
    -   Deployment standar dengan persistence enabled (jika diperlukan) menggunakan PVC.

3.  **Message Broker (RabbitMQ):**
    -   Di-deploy sebagai StatefulSet atau menggunakan Operator RabbitMQ Cluster jika butuh High Availability.

4.  **Storage (Media):**
    -   Tetap menggunakan **Cloudinary** untuk optimasi bandwidth dan processing gambar. Hanya metadata URL yang disimpan di DB lokal.

### CI/CD Pipeline

Alur otomasi menggunakan GitHub Actions menuju VPS.

#### Pipeline Stages
```
┌─────────────┐   ┌─────────────┐   ┌─────────────┐   ┌─────────────┐
│   Commit    │──►│   Build &   │──►│   Push to   │──►│   Deploy    │
│   (Push)    │   │    Test     │   │  Registry   │   │   (VPS/K8s) │
└─────────────┘   └─────────────┘   └─────────────┘   └─────────────┘
```

#### Detail Workflow

**A. Continuous Integration (CI)**
Trigger: `on: push` ke branch `main`.
1.  **Linting:** `golangci-lint run`.
2.  **Testing:** `go test ./...`.
3.  **Build & Push:** Build Docker image & push ke GitHub Container Registry (`ghcr.io`).

**B. Continuous Deployment (CD)**
1.  **Trigger:** Setelah CI sukses.
2.  **Update K8s:**
    - Runner (bisa self-hosted di VPS atau cloud runner) mengakses Kubeconfig.
    - Menjalankan `kubectl set image deployment/auth-service auth-service=ghcr.io/username/iqmalrpedia-auth:v1.0.1`.
    - Strategy: **Rolling Update**.

#### Branching Strategy
- **`main`**: Kode siap produksi -> Trigger deploy ke **Production**.
- **`develop`**: Kode pengembangan -> Trigger deploy ke **Development Namespace**.

---

## Database Design Decisions

### Database per Service Pattern

```
KEPUTUSAN: Database-per-Service

Alasan:
1. Independent deployment & scaling
2. Technology flexibility
3. Failure isolation
4. Team autonomy

Implementation:
- Each service has own PostgreSQL database
- Services communicate via REST API (HTTP)
- No direct database sharing
- Event-driven sync via RabbitMQ
```

### Shared Database Alternative (Simpler for Portfolio)

```
ALTERNATIF: Single Database dengan Schemas

Jika ingin lebih simple untuk portfolio:
- 1 PostgreSQL instance
- Separate schemas per service
  - auth
  - users
  - vendors
  - products
  - transactions
  - etc.

Pros:
+ Simpler setup
+ Easier local development
+ Less resource consumption

Cons:
- Tighter coupling
- Shared point of failure
```

---

## Service Communication

### Communication Style: REST API (HTTP/JSON)

Seluruh komunikasi, baik dari Client ke Service maupun antar Service, menggunakan **REST API**. Pendekatan ini dipilih untuk konsistensi, kemudahan debugging (dibanding gRPC), dan kecepatan development di fase awal.

### Sync Communication (Service-to-Service)

Komunikasi sinkron dilakukan via HTTP Call menggunakan library seperti `resty` atau `net/http`.

```
┌─────────────┐   HTTP GET/POST    ┌─────────────┐
│ Transaction │───────────────────►│   Product   │
│   Service   │  /internal/stock   │   Service   │
└─────────────┘                    └─────────────┘
                      │
                      ▼ Check stock via REST API

Use Sync REST for:
- Stock reservation (real-time check)
- User validation
- Vendor verification
- Critical data needs immediate response
```

### Async Communication (RabbitMQ)

Komunikasi asinkron menggunakan RabbitMQ untuk proses background agar tidak memblokir main thread.

```
┌─────────────┐                 ┌─────────────┐
│ Transaction │    Publish      │   Message   │
│   Service   │────────────────►│    Queue    │
└─────────────┘   order.created └──────┬──────┘
                                         │
              ┌──────────────────────────┼──────────────────────────┐
              │                          │                          │
              ▼                          ▼                          ▼
      ┌─────────────┐          ┌─────────────┐          ┌─────────────┐
      │ Notification│          │   Product   │          │   Vendor    │
      │   Service   │          │   Service   │          │   Service   │
      └─────────────┘          └─────────────┘          └─────────────┘

Use Events for:
- Sending Notifications
- Search indexing (Elasticsearch)
- Audit logging
- Analytics update
```

### Event Types

| Event             | Publisher           | Consumers                               |
| ----------------- | ------------------- | --------------------------------------- |
| `user.registered` | Auth Service        | Notification, User                      |
| `vendor.verified` | Vendor Service      | Notification, Product                   |
| `product.created` | Product Service     | Search, Notification                    |
| `product.updated` | Product Service     | Search                                  |
| `order.created`   | Transaction Service | Notification, Product, Vendor           |
| `order.paid`      | Transaction Service | Notification, Product, Vendor, Shipping |
| `order.shipped`   | Shipping Service    | Notification, Transaction               |
| `order.delivered` | Shipping Service    | Notification, Transaction, Loyalty      |
| `payment.success` | Transaction Service | Notification, Vendor                    |
| `payment.failed`  | Transaction Service | Notification                            |

---

## Security Architecture

### Input Sanitization (Bluemonday)

Mencegah serangan XSS dengan menyaring input HTML/Script.

```go
// pkg/sanitizer/sanitizer.go
package sanitizer

import "github.com/microcosm-cc/bluemonday"

var (
    // StrictPolicy: Hanya allow text, hapus semua tag HTML
    StrictPolicy = bluemonday.StrictPolicy()
    
    // UGCPolicy: Allow tag aman (b, i, u, a) untuk deskripsi
    UGCPolicy = bluemonday.UGCPolicy()
)

func SanitizeStrict(input string) string {
    return StrictPolicy.Sanitize(input)
}
```

### Rate Limiting

Membatasi request untuk mencegah DDoS.

```go
import "golang.org/x/time/rate"

func RateLimiter() gin.HandlerFunc {
    limiter := rate.NewLimiter(100, 50) // 100 req/s
    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.AbortWithStatusJSON(429, gin.H{"error": "too many requests"})
            return
        }
        c.Next()
    }
}
```

### Idempotency Keys (Prevent Double Charge)

Mencegah request ganda yang menyebabkan double charge atau data duplikat, sangat krusial untuk Payment & Order.

**Mechanism:**

1. Client mengirim header unik `X-Idempotency-Key` (UUID) saat hit API POST create order.
2. Backend cek Redis/DB apakah key tersebut sudah ada.
3. Jika sudah ada -> Return response sebelumnya (cached) tanpa eksekusi ulang logic.
4. Jika belum ada -> Eksekusi logic, simpan hasil & key ke cache, return response.

```go
// Middleware Example Logic
func IdempotencyMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        key := c.GetHeader("X-Idempotency-Key")
        if key == "" {
            c.Next()
            return
        }

        val, err := redis.Get(key).Result()
        if err == nil {
            // Key found, return cached response immediately
            c.AbortWithStatusJSON(200, val)
            return
        }

        // Process request...
        c.Next()
        // Save result to Redis with TTL
        redis.Set(key, responseBody, 24*time.Hour)
    }
}
```

### Authentication Flow

```
┌──────────┐     1. Login      ┌──────────┐
│  Client  │──────────────────►│ API      │
│          │                    │ Gateway  │
└──────────┘                    └────┬─────┘
                                     │
                           2. Forward to Auth Service (REST)
                                     │
                                     ▼
                               ┌──────────┐
                               │   Auth   │
                               │ Service  │
                               └────┬─────┘
                                     │
                    3. Verify credentials & generate JWT
                                     │
                                     ▼
                            ┌────────────────┐
                            │ Access Token   │ (15 min)
                            │ Refresh Token  │ (7 days)
                            └────────────────┘
                                     │
                           4. Return tokens
                                     │
                                     ▼
┌──────────┐     5. API Request     ┌──────────┐
│  Client  │──────────────────────►│ API      │
│ Bearer   │   Authorization Header │ Gateway  │
│  Token   │                        └────┬─────┘
└──────────┘                              │
                                 6. Validate JWT
                                          │
                                          ▼
                                   ┌──────────┐
                                   │ Target   │
                                   │ Service  │
                                   └──────────┘
```

### Graceful Shutdown

Memastikan tidak ada request yang terputus saat deploy/restart.

```go
// main.go
srv := &http.Server{Addr: ":8080", Handler: r}

go func() {
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("listen: %s\n", err)
    }
}()

quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

log.Println("Shutting down server...")
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
srv.Shutdown(ctx)
```

### Role-Based Access Control (RBAC)

| Role            | Permissions                                                    |
| --------------- | -------------------------------------------------------------- |
| **customer**    | Browse products, manage cart, place orders, manage own profile |
| **vendor**      | Manage own store, products, orders, view own analytics         |
| **admin**       | Full platform management, user/vendor management, reports      |
| **super_admin** | Everything admin has + system configuration                    |

---

## Media Handling Strategy

### Presigned URL Upload (Offload Strategy)

Untuk menghindari beban berlebih pada backend Go dan network latency, proses upload file tidak melalui backend stream, melainkan langsung ke Cloudinary Storage.

**Flow:**

1. **Request Upload URL:** Client request ke Backend `POST /api/v1/media/upload-url` dengan payload `{ "filename": "image.jpg", "type": "product" }`.
2. **Generate Presigned URL:** Backend generate URL sementara (Presigned URL) dari Cloudinary yang hanya valid 15 menit.
3. **Direct Upload:** Client upload file secara langsung ke URL tersebut (Host: Cloudinary).
4. **Confirmation:** Client mengirim `public_id` atau URL hasil upload ke Backend untuk disimpan di database.

**Keuntungan:**

- **Performa:** Backend tidak memproses binary file, menghemat memory & CPU.
- **Keamanan:** URL bersifat sementara (Signed URL).
- **Scalability:** Trafik upload tidak membebani server Go.

---

## Health Check & Reliability

### Health Check Endpoints

Untuk kebutuhan orchestration di Kubernetes dan monitoring.

| Endpoint      | Purpose                                                                             | Response                            |
| ------------- | ----------------------------------------------------------------------------------- | ----------------------------------- |
| `GET /health` | **Liveness Probe**: Cek apakah service hidup/mati.                                  | `200 OK` (body: `{"status": "ok"}`) |
| `GET /ready`  | **Readiness Probe**: Cek apakah service siap menerima traffic (DB/Redis connected). | `200 OK` atau `503` jika DB down.   |

**Implementation Gin:**

```go
func HealthCheck(c *gin.Context) {
    c.JSON(200, gin.H{"status": "ok"})
}

func ReadinessCheck(db *sql.DB, redis *redis.Client) gin.HandlerFunc {
    return func(c *gin.Context) {
        if err := db.PingContext(c.Request.Context()); err != nil {
            c.JSON(503, gin.H{"error": "db not ready"})
            return
        }
        // Check redis...
        c.JSON(200, gin.H{"status": "ready"})
    }
}
```

---

## Performance Targets

| Metric                  | Target  | Measurement    |
| ----------------------- | ------- | -------------- |
| API Response Time (p95) | < 500ms | Prometheus     |
| Page Load Time (p95)    | < 3s    | Lighthouse     |
| Database Query Time     | < 100ms | Query logs     |
| Cache Hit Rate          | > 90%   | Redis metrics  |
| Error Rate              | < 0.1%  | Monitoring     |
| Uptime                  | 99.9%   | Uptime monitor |

---

## Testing Strategy

### Tools & Coverage

| Type              | Coverage Target  | Tools                          |
| ----------------- | ---------------- | ------------------------------ |
| Unit Tests        | > 80%            | `testing`, `testify`, `gomock` |
| Integration Tests | > 60%            | `testcontainers-go`            |
| E2E Tests         | Critical flows   | Cypress/Playwright             |
| **Load Tests**    | **Peak traffic** | **k6**                         |
| Security Tests    | OWASP Top 10     | OWASP ZAP                      |

### Testing Commands (Makefile)

```makefile
test:
	go test ./... -v

test-coverage:
	go test ./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run
```

### k6 Load Test Example

```javascript
// scripts/k6/load_test.js
import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
  stages: [
    { duration: '30s', target: 20 },
    { duration: '1m', target: 20 },
    { duration: '30s', target: 0 },
  ],
};

export default function () {
  const res = http.post('http://localhost:8081/api/v1/auth/login', JSON.stringify({
    email: 'test@example.com',
    password: 'password123',
  }), { headers: { 'Content-Type': 'application/json' } });

  check(res, {
    'status was 200': (r) => r.status == 200,
    'transaction time OK': (r) => r.timings.duration < 200,
  });

  sleep(1);
}
```

---

## Additional Resources

### Recommended Reading Order for New Team Members

1. **File ini** - Architecture Overview (30 min)
2. `database-schema/01-database-schema-overview.md` (20 min)
3. `prd-milestones/M1-foundation-auth.md` (45 min)
4. Detail docs based on assigned service

### External Documentation

| Topic       | Resource                                                                                 |
| ----------- | ---------------------------------------------------------------------------------------- |
| Go          | [https://go.dev/doc/](https://go.dev/doc/)                                               |
| Gin         | [https://gin-gonic.com/docs/](https://gin-gonic.com/docs/)                               |
| GORM        | [https://gorm.io/docs/](https://gorm.io/docs/)                                           |
| Bluemonday  | [https://github.com/microcosm-cc/bluemonday](https://github.com/microcosm-cc/bluemonday) |
| k6          | [https://grafana.com/docs/k6/latest/](https://grafana.com/docs/k6/latest/)               |
| Cloudinary  | [https://cloudinary.com/documentation](https://cloudinary.com/documentation)             |
| RajaOngkir  | [https://rajaongkir.com/dokumentasi](https://rajaongkir.com/dokumentasi)                 |
| Prometheus  | [https://prometheus.io/docs/](https://prometheus.io/docs/)                               |
| Grafana     | [https://grafana.com/docs/grafana/latest/](https://grafana.com/docs/grafana/latest/)     |

---

## Contact & Support

| Role            | Responsibility             |
| --------------- | -------------------------- |
| Product Manager | Requirements, priorities   |
| Tech Lead       | Architecture decisions     |
| DevOps          | Infrastructure, deployment |
| QA              | Testing, quality           |

---

**Last Updated**: 2026-04-15
**Version**: 1.1.0