iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia (development)
$ docker ps -a
CONTAINER ID   IMAGE                                                  COMMAND                  CREATED              STATUS                        PORTS                                                                                          NAMES
4dcde399d313   iqmalr-pedia-transaction-service                       "/app/transaction-se…"   About a minute ago   Up 51 seconds                 8086/tcp                                                                                       iqmalr-pedia-transaction-service-1
50f376e1a047   iqmalr-pedia-search-service                            "/app/search-service"    About a minute ago   Up 40 seconds                 8085/tcp                                                                                       iqmalr-pedia-search-service-1
8c6136a65d49   iqmalr-pedia-shipping-service                          "./shipping-service"     About a minute ago   Up 14 seconds                 8087/tcp                                                                                       iqmalr-pedia-shipping-service-1
c2e0df39ce34   iqmalr-pedia-notification-service                      "./notification-serv…"   About a minute ago   Up 51 seconds (healthy)       8089/tcp                                                                                       iqmalr-pedia-notification-service-1
ae1170868fbd   iqmalr-pedia-promotion-service                         "./promotion-service"    About a minute ago   Up 51 seconds (healthy)       8088/tcp                                                                                       iqmalr-pedia-promotion-service-1
626b04fd5b80   grafana/grafana:10.4.1                                 "/run.sh"                About a minute ago   Up About a minute             0.0.0.0:3000->3000/tcp, [::]:3000->3000/tcp                                                    iqmalr-pedia-grafana-1
4a4de790f564   grafana/promtail:2.9.4                                 "/usr/bin/promtail -…"   About a minute ago   Up About a minute                                                                                                            iqmalr-pedia-promtail-1
6b0bed545cde   iqmalr-pedia-vendor-service                            "/app/vendor-service"    About a minute ago   Up 51 seconds                 8083/tcp                                                                                       iqmalr-pedia-vendor-service-1
62f5652af793   iqmalr-pedia-product-service                           "/app/product-service"   About a minute ago   Up 19 seconds                 8084/tcp                                                                                       iqmalr-pedia-product-service-1
b10a5bec9417   iqmalr-pedia-auth-service                              "/app/auth-service"      About a minute ago   Up 19 seconds                 8081/tcp                                                                                       iqmalr-pedia-auth-service-1
c0228f2d6514   iqmalr-pedia-admin-service                             "./admin-service"        About a minute ago   Up 51 seconds (healthy)       8090/tcp                                                                                       admin-service
d3682678f046   iqmalr-pedia-user-service                              "/app/user-service"      About a minute ago   Up 9 seconds                  8082/tcp                                                                                       iqmalr-pedia-user-service-1
d18f2df30bc8   iqmalr-pedia-media-service                             "./media-service"        About a minute ago   Up 12 seconds                 3010/tcp                                                                                       iqmalr-pedia-media-service-1
5b5ac0ac542b   redis:7-alpine                                         "docker-entrypoint.s…"   About a minute ago   Up About a minute (healthy)   6379/tcp                                                                                       iqmalr-pedia-redis-1
3bc4ccb2e29f   grafana/loki:2.9.4                                     "/usr/bin/loki -conf…"   About a minute ago   Up About a minute             0.0.0.0:3100->3100/tcp, [::]:3100->3100/tcp                                                    iqmalr-pedia-loki-1d38dfa680daf   prom/prometheus:v2.51.0                                "/bin/prometheus --c…"   About a minute ago   Up About a minute             0.0.0.0:9090->9090/tcp, [::]:9090->9090/tcp                                                    iqmalr-pedia-prometheus-1
7ada1c6660b5   swaggerapi/swagger-ui                                  "/docker-entrypoint.…"   About a minute ago   Up About a minute             0.0.0.0:8080->8080/tcp, [::]:8080->8080/tcp                                                    iqmalr-pedia-swagger-ui-1
c5c3a7dc3c40   rabbitmq:3.13-management-alpine                        "docker-entrypoint.s…"   About a minute ago   Up About a minute (healthy)   0.0.0.0:5672->5672/tcp, [::]:5672->5672/tcp, 0.0.0.0:15672->15672/tcp, [::]:15672->15672/tcp   iqmalr-pedia-rabbitmq-1
67daa149fdc4   postgres:16-alpine                                     "docker-entrypoint.s…"   About a minute ago   Up About a minute (healthy)   5432/tcp                                                                                       iqmalr-pedia-postgres-1
c4b3c39ab740   kong:3.4                                               "/docker-entrypoint.…"   About a minute ago   Up About a minute (healthy)   0.0.0.0:8000->8000/tcp, [::]:8000->8000/tcp, 0.0.0.0:8443->8443/tcp, [::]:8443->8443/tcp       iqmalr-pedia-kong-14f55003a23a6   docker.elastic.co/elasticsearch/elasticsearch:8.13.4   "/bin/tini -- /usr/l…"   About a minute ago   Up About a minute (healthy)   9200/tcp, 9300/tcp                                                                             iqmalr-pedia-elasticsearch-1
abaf358eeed6   voyana-africa-app                                      "docker-php-serversi…"   4 weeks ago          Exited (137) 8 hours ago                                                                                                     voyana-app
8bbdc592eaea   mysql:8.0                                              "docker-entrypoint.s…"   4 weeks ago          Exited (137) 3 hours ago                                                                                                     voyana-db

iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia (development)
$ 

iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia/seed/cmd/seeder (development)
$ go run . -fixtures ../../fixtures

=========================================
  IqmalrPedia Go Seeder
=========================================
  Base URL:   http://localhost:8000
  Fixtures:   ../../fixtures
  Workers:    10
  Start step: 1

━━━ Step 1: Categories ━━━
  ✓ L0: 6 categories
  ✓ L1: 34 categories
  ✓ L2: 29 categories
  ✓ L3: 3 categories
  ⏱  9.6s

━━━ Step 2: Users ━━━
  Registering 2943 users...
  ✓ Registered: 2943/2943
  ✓ Verified all + set roles
  ✓ Logged in: 2943/2943
  ⏱  2.5m

━━━ Step 3: Vendors ━━━
  Creating 242 vendors...
  ✓ Created/existing: 241/242
  ✓ Approved all vendors
  ✓ Mapped: 241 vendor IDs
  ⏱  4.2s

━━━ Step 4: Products ━━━
  Creating 1358 products from 27 files...
  ✓ Products: 1351 created, 1351 published (of 1358)
  ⏱  11.1s

━━━ Step 5: Variants ━━━
  Creating 5204 variants from 27 files...
  ✓ Variants: 4151/5204
  Waiting 5s for search index...
  ⏱  12.5s

━━━ Step 6: Promotions ━━━
  ✓ Promotions: 2/5
  ⏱  1.9s

━━━ Step 7: Vendor Vouchers ━━━
  Creating 84 vendor vouchers...
  ✓ Vendor vouchers: 0/84
  ⏱  3.3s

━━━ Step 8: Transactions ━━━
  Loading 3530 transactions from 27 files...
  ⚠ Skipped: 813
  ✓ Transactions: 2717/3530
  ⏱  32.0s

━━━ Step 9: Reviews ━━━
  Loading 3010 reviews from 27 files...
  ✓ Reviews: 0/3010
  ⏱  3.5s


┌─────┬──────────────────┬──────────┬──────────┬──────────┬────────┬──────────┐
│ #   │ Step             │ Total    │ Success  │ Failed   │ Rate   │ Time     │
├─────┼──────────────────┼──────────┼──────────┼──────────┼────────┼──────────┤
│ ✓ 1 │ Categories       │       72 │       72 │        0 │ 100.0% │     9.6s │
│ ✓ 2 │ Users            │     2943 │     2943 │        0 │ 100.0% │     2.5m │
│ ⚠ 3 │ Vendors          │      242 │      241 │        1 │  99.6% │     4.2s │
│ ⚠ 4 │ Products         │     1358 │     1351 │        7 │  99.5% │    11.1s │
│ ⚠ 5 │ Variants         │     5204 │     4151 │     1053 │  79.8% │    12.5s │
│ ⚠ 6 │ Promotions       │        5 │        2 │        3 │  40.0% │     1.9s │
│ ✗ 7 │ Vendor Vouchers  │       84 │        0 │       84 │   0.0% │     3.3s │
│ ⚠ 8 │ Transactions     │     3530 │     2717 │        0 │  77.0% │    32.0s │
│ ✗ 9 │ Reviews          │     3010 │        0 │     3010 │   0.0% │     3.5s │
├─────┴──────────────────┴──────────┴──────────┴──────────┴────────┴──────────┤
│ Overall: FAIL     │  Steps: 2 pass, 5 partial, 2 fail  │  Total: 3.8m     │
└─────────────────────────────────────────────────────────────────────────────┘

  Report: ..\..\reports\seed-report-2026-04-19T12-12-08.json

iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia/seed/cmd/seeder (development)
$ 


iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia (development)
$ docker compose logs --tail=10 auth-service vendor-service product-service promotion-service transaction-service
promotion-service-1  | {"level":"fatal","ts":1776600651.2848382,"caller":"cmd/main.go:50","msg":"migrate up","error":"migrate new: failed to open database: dial tcp 172.18.0.9:5432: connect: connection refused","stacktrace":"main.main\n\t/app/cmd/main.go:50\nruntime.main\n\t/usr/local/go/src/runtime/proc.go:290"}
promotion-service-1  | {"level":"fatal","ts":1776600652.3937643,"caller":"cmd/main.go:50","msg":"migrate up","error":"migrate new: failed to open database: dial tcp 172.18.0.9:5432: connect: connection refused","stacktrace":"main.main\n\t/app/cmd/main.go:50\nruntime.main\n\t/usr/local/go/src/runtime/proc.go:290"}
promotion-service-1  | {"level":"fatal","ts":1776600653.1408138,"caller":"cmd/main.go:50","msg":"migrate up","error":"migrate new: failed to open database: dial tcp 172.18.0.9:5432: connect: connection refused","stacktrace":"main.main\n\t/app/cmd/main.go:50\nruntime.main\n\t/usr/local/go/src/runtime/proc.go:290"}
promotion-service-1  | {"level":"fatal","ts":1776600653.9766998,"caller":"cmd/main.go:50","msg":"migrate up","error":"migrate new: failed to open database: dial tcp 172.18.0.9:5432: connect: connection refused","stacktrace":"main.main\n\t/app/cmd/main.go:50\nruntime.main\n\t/usr/local/go/src/runtime/proc.go:290"}
promotion-service-1  | {"level":"info","ts":1776600655.9392884,"caller":"cmd/main.go:68","msg":"redis connected","addr":"redis:6379"}
promotion-service-1  | {"level":"warn","ts":1776600655.9399557,"caller":"cmd/main.go:77","msg":"rabbitmq unavailable, using noop publisher","error":"amqp dial: dial tcp 172.18.0.3:5672: connect: connection refused"}
promotion-service-1  | {"level":"info","ts":1776600655.9402232,"caller":"cmd/main.go:137","msg":"promotion-service listening","addr":":8088"}
transaction-service-1  | [0.370ms] [rows:0] SELECT * FROM "cart_items" WHERE (cart_id = '019da5ab-28dc-7940-94c1-baede0a517f7' AND product_id = '019da5aa-5357-7dcb-bf78-beb13506e2a8') AND variant_id IS NULL ORDER BY "cart_items"."id" LIMIT 1
transaction-service-1  | 
transaction-service-1  | 2026/04/19 12:15:51 github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository/checkout_repository.go:65 record not found
transaction-service-1  | [4.844ms] [rows:0] SELECT * FROM "checkout_sessions" WHERE cart_id = '019da5ab-28dd-712c-b978-4c764ab3cd3f' AND status = 'active' ORDER BY created_at DESC,"checkout_sessions"."id" LIMIT 1
transaction-service-1  | 
transaction-service-1  | 2026/04/19 12:15:51 github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository/cart_repository.go:102 record not found
auth-service-1         | [0.228ms] [rows:0] SELECT * FROM "users" WHERE email = 'customer2697@example.com' AND "users"."deleted_at" IS NULL ORDER BY "users"."id" LIMIT 1
auth-service-1         | 
auth-service-1         | 2026/04/19 12:13:32 github.com/iqmalr/iqmalr-pedia/auth-service/internal/repository/user_repository.go:25 record not found
transaction-service-1  | [0.417ms] [rows:0] SELECT * FROM "cart_items" WHERE (cart_id = '019da5ab-28dc-7940-94c1-baede0a517f7' AND product_id = '019da5aa-59c0-774b-854f-c6dc327af537') AND variant_id IS NULL ORDER BY "cart_items"."id" LIMIT 1
transaction-service-1  | 
transaction-service-1  | 2026/04/19 12:15:51 github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository/cart_repository.go:102 record not found
transaction-service-1  | [0.559ms] [rows:0] SELECT * FROM "cart_items" WHERE (cart_id = '019da5ab-28ad-7f20-8f22-972c8f18841e' AND product_id = '019da5aa-5920-7e85-a10b-4856de36c106') AND variant_id IS NULL ORDER BY "cart_items"."id" LIMIT 1
vendor-service-1       | {"level":"info","ts":1776600655.5614858,"caller":"cmd/main.go:85","msg":"vendor media: media-service client","url":"http://media-service:3010"}
vendor-service-1       | {"level":"warn","ts":1776600655.562579,"caller":"cmd/main.go:109","msg":"rabbitmq unavailable, using noop publisher","error":"amqp dial: dial tcp 172.18.0.3:5672: connect: connection refused"}
vendor-service-1       | {"level":"warn","ts":1776600655.5627234,"caller":"cmd/main.go:132","msg":"payout: STRIPE_SECRET_KEY not set; bank token validation uses noop (development only)"}
vendor-service-1       | {"level":"warn","ts":1776600655.5627344,"caller":"cmd/main.go:147","msg":"notifications: SMTP_USER/SMTP_PASS not set, using mock (development only)"}
vendor-service-1       | {"level":"info","ts":1776600655.5627952,"caller":"cmd/main.go:151","msg":"user-service client configured","base_url":"http://user-service:8082","timeout":5}
vendor-service-1       | {"level":"info","ts":1776600655.5630028,"caller":"cmd/main.go:166","msg":"vendor-service listening","addr":":8083"}
vendor-service-1       | 
vendor-service-1       | 2026/04/19 12:14:49 github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository/vendor_repository.go:38 ERROR: duplicate key value violates unique constraint "vendor_stores_slug_key" (SQLSTATE 23505)
auth-service-1         | [0.224ms] [rows:0] SELECT * FROM "users" WHERE email = 'customer2698@example.com' AND "users"."deleted_at" IS NULL ORDER BY "users"."id" LIMIT 1
vendor-service-1       | [3.545ms] [rows:0] INSERT INTO "vendor_stores" ("id","owner_id","name","slug","description","logo_url","banner_url","contact_email","contact_phone","business_type","tax_id","status","address_line1","address_line2","city","state","postal_code","country","latitude","longitude","total_products","total_sales","rating_avg","total_reviews","verification_status","commission_rate","verification_notes","verified_by_admin_id","verified_at","verified_by","approved_at","approved_by","rejection_reason","website","instagram","facebook","twitter","tiktok","meta_title","meta_description","created_at","updated_at","deleted_at") VALUES ('019da5aa-3875-7e14-9ca2-b6e6aaca7aa1','019da5a7-f6d3-780a-a3d3-0141f7dcbaf1','Apple','apple','Toko resmi Apple di IqmalrPedia. Menyediakan produk berkualitas dengan harga terbaik.','https://placehold.co/200x200?text=apple','https://placehold.co/1200x400?text=apple','vendor.apple-id@example.com','','individual','','pending','','','Denpasar','','','Indonesia',NULL,NULL,0,0,0,0,'pending',5,NULL,NULL,NULL,NULL,NULL,NULL,'','','','','','','','','2026-04-19 12:14:49.461','2026-04-19 12:14:49.461',NULL)
auth-service-1         | 
auth-service-1         | 2026/04/19 12:13:32 github.com/iqmalr/iqmalr-pedia/auth-service/internal/repository/user_repository.go:25 record not found
auth-service-1         | [0.343ms] [rows:0] SELECT * FROM "users" WHERE email = 'customer2699@example.com' AND "users"."deleted_at" IS NULL ORDER BY "users"."id" LIMIT 1
auth-service-1         | 
auth-service-1         | 2026/04/19 12:13:32 github.com/iqmalr/iqmalr-pedia/auth-service/internal/repository/user_repository.go:25 record not found
auth-service-1         | [0.267ms] [rows:0] SELECT * FROM "users" WHERE email = 'customer2700@example.com' AND "users"."deleted_at" IS NULL ORDER BY "users"."id" LIMIT 1
product-service-1      | {"level":"fatal","ts":1776600651.5959034,"caller":"cmd/main.go:49","msg":"migrate up","error":"migrate new: failed to open database: dial tcp 172.18.0.9:5432: connect: connection refused","stacktrace":"main.main\n\tgithub.com/iqmalr/iqmalr-pedia/product-service/cmd/main.go:49\nruntime.main\n\truntime/proc.go:290"}
product-service-1      | {"level":"info","ts":1776600688.183018,"caller":"cmd/main.go:68","msg":"product media: media-service client","url":"http://media-service:3010"}
product-service-1      | {"level":"info","ts":1776600688.1870039,"caller":"cmd/main.go:96","msg":"rabbitmq connected"}
product-service-1      | {"level":"info","ts":1776600688.1871865,"caller":"cmd/main.go:120","msg":"product-service listening","addr":":8084"}

iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia (development)
$ 