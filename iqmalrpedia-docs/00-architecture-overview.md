# IqmalrPedia - Architecture Overview

## Document Information

| Attribute | Value |
|-----------|-------|
| Project Name | IqmalrPedia |
| Type | Multi-Vendor E-Commerce Platform |
| Tech Stack | Go (Golang) + Gin Framework |
| Version | 1.0.0 |
| Last Updated | 2026-03-03 |

---

## 🗺️ Quick Navigation - Cara Membaca Dokumentasi

### Urutan Pembacaan untuk Memulai Project

```
┌─────────────────────────────────────────────────────────────────┐
│  STEP 1: Mulai dari sini (File ini)                             │
│  👉 Pahami arsitektur keseluruhan & tech stack                  │
└─────────────────────────────┬───────────────────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│  STEP 2: Baca Database Schema Overview                          │
│  📄 database-schema/01-database-schema-overview.md              │
│  👉 Pahami struktur database & relasi antar service             │
└─────────────────────────────┬───────────────────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│  STEP 3: Baca PRD Milestone M1                                  │
│  📄 prd-milestones/M1-foundation-auth.md                        │
│  👉 Pahami scope, user stories, & acceptance criteria           │
└─────────────────────────────┬───────────────────────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│  STEP 4: Baca Detail Database & API per Service                 │
│  📄 database-schema/02-auth-database.md                         │
│  📄 api-contracts/01-auth-service-api.md                        │
│  📄 sequence-diagrams/01-auth-flow-sequence.md                  │
│  👉 Pelajari detail implementasi per service                    │
└─────────────────────────────────────────────────────────────────┘
```

---

## 📋 Daftar Dokumen per Kebutuhan

### Saya mau mulai coding, baca apa?

| Urutan | Dokumen | Keterangan |
|--------|---------|------------|
| 1 | **File ini** | Pahami arsitektur |
| 2 | `database-schema/01-database-schema-overview.md` | Overview database |
| 3 | `prd-milestones/M1-foundation-auth.md` | Scope milestone pertama |
| 4 | `database-schema/02-auth-database.md` | Schema Auth Service |
| 5 | `api-contracts/01-auth-service-api.md` | Endpoints Auth Service |
| 6 | `sequence-diagrams/01-auth-flow-sequence.md` | Flow diagram Auth |

### Saya mau setup infrastruktur, baca apa?

| Dokumen | Keterangan |
|---------|------------|
| `database-schema/01-database-schema-overview.md` | Database instances |
| `database-schema/11-search-index.md` | Elasticsearch setup |
| `prd-milestones/M1-foundation-auth.md` | Infra requirements |

### Saya mau implementasi fitur tertentu?

| Fitur | Database Schema | API Contract | Sequence Diagram | PRD |
|-------|-----------------|--------------|------------------|-----|
| Authentication | `02-auth-database.md` | `01-auth-service-api.md` | `01-auth-flow-sequence.md` | M1 |
| User Profile | `03-user-database.md` | `02-user-service-api.md` | `01-auth-flow-sequence.md` | M1 |
| Vendor | `04-vendor-database.md` | `03-vendor-service-api.md` | `02-product-flow-sequence.md` | M2 |
| Product | `05-product-database.md` | `04-product-service-api.md` | `02-product-flow-sequence.md` | M2 |
| Search | `11-search-index.md` | `05-search-service-api.md` | `04-search-flow-sequence.md` | M3 |
| Transaction/Order | `06-transaction-database.md` | `06-transaction-service-api.md` | `03-transaction-flow-sequence.md` | M4 |
| Shipping | `07-shipping-database.md` | `07-shipping-service-api.md` | `03-transaction-flow-sequence.md` | M5 |
| Promotion | `08-promotion-database.md` | `08-promotion-service-api.md` | `03-transaction-flow-sequence.md` | M5 |
| Notification | `09-notification-database.md` | `09-notification-service-api.md` | - | M5 |
| Media (Cloudinary) | `10-media-database.md` | `10-media-service-api.md` | - | M2 |

---

## 🏗️ System Architecture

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
│ Port: 3001  │          │ Port: 3002  │          │ Port: 3003  │
└──────┬──────┘          └──────┬──────┘          └──────┬──────┘
       │                        │                        │
       ▼                        ▼                        ▼
┌─────────────┐          ┌─────────────┐          ┌─────────────┐
│ Product Svc │          │ Search Svc  │          │ Trans Svc   │
│ (Go/Gin)    │          │ (Go/Gin)    │          │ (Go/Gin)    │
│ Port: 3004  │          │ Port: 3005  │          │ Port: 3006  │
└──────┬──────┘          └──────┬──────┘          └──────┬──────┘
       │                        │                        │
       ▼                        ▼                        ▼
┌─────────────┐          ┌─────────────┐          ┌─────────────┐
│ Ship Svc    │          │ Promo Svc   │          │ Notif Svc   │
│ (Go/Gin)    │          │ (Go/Gin)    │          │ (Go/Gin)    │
│ Port: 3007  │          │ Port: 3008  │          │ Port: 3009  │
└──────┬──────┘          └──────┬──────┘          └──────┬──────┘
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
│  │ Cloudinary  │  │ Kubernetes  │  │ Prometheus/ │  │   k6        │         │
│  │  (Media)    │  │  (Deploy)   │  │   Grafana   │  │ (Load Test) │         │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Microservices Overview

| Service | Port | Database | Description |
|---------|------|----------|-------------|
| **Auth Service** | 3001 | auth_db | Authentication, authorization, JWT tokens |
| **User Service** | 3002 | user_db | User profiles, addresses, preferences |
| **Vendor Service** | 3003 | vendor_db | Vendor management, verification, payouts |
| **Product Service** | 3004 | product_db | Products, variants, categories, inventory |
| **Search Service** | 3005 | - | Elasticsearch integration, search API |
| **Transaction Service** | 3006 | transaction_db | Orders, payments, cart, checkout |
| **Shipping Service** | 3007 | shipping_db | Shipping rates, tracking, RajaOngkir |
| **Promotion Service** | 3008 | promotion_db | Promotions, vouchers, loyalty points |
| **Notification Service** | 3009 | notification_db | Email, push, SMS, in-app notifications |

---

## 🛠️ Tech Stack

### Backend (Go Stack)

| Component | Technology | Version | Notes |
|-----------|------------|---------|-------|
| **Language** | **Go (Golang)** | **1.22+** | High performance, concurrent |
| **HTTP Framework** | **Gin** | **v1.9+** | Fast, minimalist web framework |
| **Database Driver** | **pgx** | v5 | High-performance PostgreSQL driver |
| **ORM / Query Builder** | **GORM** | v1.25 | (Opsional) Bisa diganti SQLC/Ent |
| **Dependency Injection** | **Google Wire** | v0.5 | Compile-time dependency injection |
| **Configuration** | **Viper** | v1.18 | Environment variables, config files |
| **Validation** | **go-playground/validator** | v10 | Tag-based validation |
| **Security (Sanitization)** | **Bluemonday** | latest | HTML sanitization (Anti-XSS) |
| **Security (Rate Limit)** | **uber-go/rate** | latest | Token bucket rate limiter |
| **HTTP Client** | **Resty / net/http** | latest | Untuk komunikasi antar service |
| **Database Migration** | **golang-migrate** | v4 | CLI & library migration |
| **Logging** | **Zap** | latest | Structured, blazing fast logging |
| **JWT** | **golang-jwt/jwt** | v5 | Auth tokens implementation |
| **Messaging** | **amqp091-go** | v1.9 | RabbitMQ driver |

### Frontend

| Component | Technology | Version |
|-----------|------------|---------|
| Framework | Next.js | 14.x (App Router) |
| Language | TypeScript | 5.x |
| Styling | Tailwind CSS | 3.x |
| UI Components | shadcn/ui | latest |
| State Management | Zustand | 4.x |
| Form Handling | React Hook Form | 7.x |
| Data Fetching | TanStack Query | 5.x |

### Infrastructure & Tools

| Component | Technology |
|-----------|------------|
| Container Orchestration | Kubernetes |
| API Gateway | Kong |
| Media Storage | Cloudinary |
| Monitoring | Prometheus + Grafana |
| Logging | Loki + Grafana |
| Error Tracking | Sentry |
| CI/CD | GitHub Actions |
| **Code Quality** | **golangci-lint** |
| **Load Testing** | **k6** |

### External Services

| Service | Purpose |
|---------|---------|
| Midtrans | Payment Gateway |
| RajaOngkir | Shipping Rates |
| SendGrid | Transactional Email |
| Twilio | SMS Notifications |
| Firebase | Push Notifications |
| Google Analytics | Analytics |

---

## 📁 Project Structure

### Go Monorepo Structure (Recommended)

```
iqmalrpedia/
├── apps/
│   ├── customer-web/          # Next.js - Customer frontend
│   ├── vendor-web/            # Next.js - Vendor dashboard
│   └── admin-web/             # Next.js - Admin dashboard
│
├── services/                  # Backend Microservices (Go)
│   ├── auth-service/
│   ├── user-service/
│   ├── product-service/
│   ├── vendor-service/
│   ├── transaction-service/
│   ├── shipping-service/
│   ├── promotion-service/
│   ├── notification-service/
│   └── search-service/
│
├── pkg/                       # Shared Libraries (Global)
│   ├── sanitizer/             # Bluemonday policies
│   ├── middleware/            # Auth, RateLimiter, Logging
│   ├── config/                # Config loader (Viper)
│   ├── logger/                # Zap setup
│   ├── utils/                 # Helper functions
│   └── validator/             # Custom validators
│
├── api/                       # API Definitions
│   └── swagger/               # OpenAPI/Swagger specs (YAML/JSON)
│
├── scripts/
│   ├── k6/                    # k6 Load Test Scripts
│   ├── sql/                   # Raw SQL queries
│   └── makefiles/             # Build scripts
│
├── infrastructure/
│   ├── k8s/                   # Kubernetes manifests
│   ├── docker/                # Dockerfiles
│   └── terraform/             # Infrastructure as Code
│
├── docs/                      # Documentation
│
├── go.mod                     # Root go module
├── go.sum
├── Makefile                   # Task runner
├── docker-compose.yml
└── .golangci.yml              # Linter configuration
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
├── wire/                      # Google Wire (Dependency Injection)
│   ├── wire.go                # DI Setup
│   └── wire_gen.go            # Generated file
│
├── migrations/                # Database migration files (.sql)
├── Dockerfile
├── .env
└── README.md
```

---

## 🚀 Getting Started Checklist

### Prerequisites

- [ ] **Go (Golang) 1.22+** installed
- [ ] Docker & Docker Compose installed
- [ ] PostgreSQL installed (or use Docker)
- [ ] Redis installed (or use Docker)
- [ ] **Make** installed (for running tasks)
- [ ] IDE (VS Code with Go extension or GoLand)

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

---

## 📊 Database Design Decisions

### Database per Service Pattern

```
✅ KEPUTUSAN: Database-per-Service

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
⚠️ ALTERNATIF: Single Database dengan Schemas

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

## 🔄 Service Communication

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

| Event | Publisher | Consumers |
|-------|-----------|-----------|
| `user.registered` | Auth Service | Notification, User |
| `vendor.verified` | Vendor Service | Notification, Product |
| `product.created` | Product Service | Search, Notification |
| `product.updated` | Product Service | Search |
| `order.created` | Transaction Service | Notification, Product, Vendor |
| `order.paid` | Transaction Service | Notification, Product, Vendor, Shipping |
| `order.shipped` | Shipping Service | Notification, Transaction |
| `order.delivered` | Shipping Service | Notification, Transaction, Loyalty |
| `payment.success` | Transaction Service | Notification, Vendor |
| `payment.failed` | Transaction Service | Notification |

---

## 🔐 Security Architecture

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

| Role | Permissions |
|------|-------------|
| **customer** | Browse products, manage cart, place orders, manage own profile |
| **vendor** | Manage own store, products, orders, view own analytics |
| **admin** | Full platform management, user/vendor management, reports |
| **super_admin** | Everything admin has + system configuration |

---

## 🖼️ Media Handling Strategy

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

## 🏥 Health Check & Reliability

### Health Check Endpoints
Untuk kebutuhan orchestration di Kubernetes dan monitoring.

| Endpoint | Purpose | Response |
|----------|---------|----------|
| `GET /health` | **Liveness Probe**: Cek apakah service hidup/mati. | `200 OK` (body: `{"status": "ok"}`) |
| `GET /ready` | **Readiness Probe**: Cek apakah service siap menerima traffic (DB/Redis connected). | `200 OK` atau `503` jika DB down. |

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

## 📈 Performance Targets

| Metric | Target | Measurement |
|--------|--------|-------------|
| API Response Time (p95) | < 500ms | Prometheus |
| Page Load Time (p95) | < 3s | Lighthouse |
| Database Query Time | < 100ms | Query logs |
| Cache Hit Rate | > 90% | Redis metrics |
| Error Rate | < 0.1% | Monitoring |
| Uptime | 99.9% | Uptime monitor |

---

## 🧪 Testing Strategy

### Tools & Coverage

| Type | Coverage Target | Tools |
|------|-----------------|-------|
| Unit Tests | > 80% | `testing`, `testify`, `gomock` |
| Integration Tests | > 60% | `testcontainers-go` |
| E2E Tests | Critical flows | Cypress/Playwright |
| **Load Tests** | **Peak traffic** | **k6** |
| Security Tests | OWASP Top 10 | OWASP ZAP |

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
  const res = http.post('http://localhost:3001/api/v1/auth/login', JSON.stringify({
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

## 📚 Additional Resources

### Recommended Reading Order for New Team Members

1. **File ini** - Architecture Overview (30 min)
2. `database-schema/01-database-schema-overview.md` (20 min)
3. `prd-milestones/M1-foundation-auth.md` (45 min)
4. Detail docs based on assigned service

### External Documentation

| Topic | Resource |
|-------|----------|
| Go | https://go.dev/doc/ |
| Gin | https://gin-gonic.com/docs/ |
| GORM | https://gorm.io/docs/ |
| Wire | https://github.com/google/wire |
| Bluemonday | https://github.com/microcosm-cc/bluemonday |
| k6 | https://grafana.com/docs/k6/latest/ |
| Midtrans | https://api-docs.midtrans.com |
| RajaOngkir | https://rajaongkir.com/dokumentasi |
| Cloudinary | https://cloudinary.com/documentation |

---

## 📞 Contact & Support

| Role | Responsibility |
|------|----------------|
| Product Manager | Requirements, priorities |
| Tech Lead | Architecture decisions |
| DevOps | Infrastructure, deployment |
| QA | Testing, quality |

---

**Last Updated**: 2026-03-03  
**Version**: 1.0.0