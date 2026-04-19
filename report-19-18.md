iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia/seed/cmd/seeder (development)
$ docker compose down -v
[+] down 28/28
 ✔ Container iqmalr-pedia-product-service-1      Removed                                                                      2.0s ✔ Container iqmalr-pedia-notification-service-1 Removed                                                                      1.9s ✔ Container iqmalr-pedia-media-service-1        Removed                                                                      2.9s ✔ Container iqmalr-pedia-vendor-service-1       Removed                                                                      1.2s ✔ Container iqmalr-pedia-auth-service-1         Removed                                                                      1.8s ✔ Container iqmalr-pedia-user-service-1         Removed                                                                      2.7s ✔ Container iqmalr-pedia-promtail-1             Removed                                                                      2.6s ✔ Container iqmalr-pedia-promotion-service-1    Removed                                                                      0.9s ✔ Container iqmalr-pedia-shipping-service-1     Removed                                                                      2.3s ✔ Container iqmalr-pedia-swagger-ui-1           Removed                                                                      2.8s ✔ Container iqmalr-pedia-transaction-service-1  Removed                                                                      0.7s ✔ Container admin-service                       Removed                                                                      1.7s ✔ Container iqmalr-pedia-grafana-1              Removed                                                                      2.6s ✔ Container iqmalr-pedia-search-service-1       Removed                                                                      2.1s ✔ Container iqmalr-pedia-kong-1                 Removed                                                                      2.0s ✔ Container iqmalr-pedia-elasticsearch-1        Removed                                                                      2.1s ✔ Container iqmalr-pedia-rabbitmq-1             Removed                                                                      2.0s ✔ Container iqmalr-pedia-redis-1                Removed                                                                      1.1s ✔ Container iqmalr-pedia-prometheus-1           Removed                                                                      2.9s ✔ Container iqmalr-pedia-loki-1                 Removed                                                                      1.7s ✔ Container iqmalr-pedia-postgres-1             Removed                                                                      0.8s ✔ Volume iqmalr-pedia_vendor_pgdata             Removed                                                                      0.3s ✔ Volume iqmalr-pedia_rabbitmq_data             Removed                                                                      0.3s ✔ Volume iqmalr-pedia_loki_data                 Removed                                                                      0.3s ✔ Volume iqmalr-pedia_es_data                   Removed                                                                      0.3s ✔ Volume iqmalr-pedia_prometheus_data           Removed                                                                      0.3s ✔ Volume iqmalr-pedia_grafana_data              Removed                                                                      0.3s ✔ Network iqmalr-pedia_iqmalr                   Removed                                                                      0.4s
iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia/seed/cmd/seeder (development)
$ docker compose up -d --build
#1 [internal] load local bake definitions
#1 reading from stdin 5.57kB done
#1 DONE 0.0s

#2 [shipping-service internal] load build definition from Dockerfile
#2 transferring dockerfile: 495B done
#2 ...

#3 [auth-service internal] load build definition from Dockerfile
#3 transferring dockerfile: 493B done
#3 DONE 0.2s

#4 [admin-service internal] load build definition from Dockerfile
#4 transferring dockerfile: 1.20kB done
#4 DONE 0.2s

#5 [notification-service internal] load build definition from Dockerfile
#5 transferring dockerfile: 485B done
#5 DONE 0.3s

#2 [shipping-service internal] load build definition from Dockerfile
#2 DONE 0.3s

#6 [notification-service internal] load metadata for docker.io/library/alpine:3.19
#6 ...

#7 [search-service internal] load build definition from Dockerfile
#7 transferring dockerfile: 501B done
#7 DONE 0.3s

#8 [transaction-service internal] load build definition from Dockerfile
#8 transferring dockerfile: 543B done
#8 DONE 0.3s

#9 [product-service internal] load build definition from Dockerfile
#9 transferring dockerfile: 505B done
#9 DONE 0.4s

#10 [media-service internal] load build definition from Dockerfile
#10 transferring dockerfile: 486B done
#10 DONE 0.4s

#6 [shipping-service internal] load metadata for docker.io/library/alpine:3.19
#6 ...

#11 [vendor-service internal] load build definition from Dockerfile
#11 transferring dockerfile: 523B done
#11 DONE 0.4s

#12 [user-service internal] load build definition from Dockerfile
#12 transferring dockerfile: 493B done
#12 DONE 0.5s

#6 [media-service internal] load metadata for docker.io/library/alpine:3.19
#6 ...

#13 [promotion-service internal] load build definition from Dockerfile
#13 transferring dockerfile: 476B done
#13 DONE 0.5s

#6 [promotion-service internal] load metadata for docker.io/library/alpine:3.19
#6 ...

#14 [search-service internal] load metadata for gcr.io/distroless/static-debian12:nonroot
#14 DONE 0.7s

#15 [auth] library/alpine:pull token for registry-1.docker.io
#15 DONE 0.0s

#16 [auth] library/golang:pull token for registry-1.docker.io
#16 DONE 0.0s

#17 [user-service internal] load metadata for docker.io/library/golang:1.26-bookworm
#17 DONE 1.7s

#6 [notification-service internal] load metadata for docker.io/library/alpine:3.19
#6 DONE 1.5s

#18 [search-service internal] load .dockerignore
#18 ...

#19 [admin-service internal] load metadata for docker.io/library/golang:1.26-alpine
#19 DONE 1.6s

#18 [search-service internal] load .dockerignore
#18 transferring context: 2B done
#18 ...

#20 [user-service internal] load .dockerignore
#20 transferring context: 2B done
#20 DONE 0.2s

#21 [user-service internal] load build context
#21 DONE 0.0s

#22 [product-service internal] load .dockerignore
#22 transferring context: 2B done
#22 DONE 0.2s

#18 [search-service internal] load .dockerignore
#18 DONE 0.3s

#23 [product-service internal] load build context
#23 DONE 0.0s

#24 [vendor-service internal] load .dockerignore
#24 transferring context: 76B done
#24 DONE 0.3s

#25 [product-service build 1/6] FROM docker.io/library/golang:1.26-bookworm@sha256:4f4ab2c90005e7e63cb631f0b4427f05422f241622ee3ec4727cc5febbf83e34
#25 resolve docker.io/library/golang:1.26-bookworm@sha256:4f4ab2c90005e7e63cb631f0b4427f05422f241622ee3ec4727cc5febbf83e34
#25 ...

#26 [search-service internal] load build context
#26 DONE 0.0s

#27 [transaction-service internal] load .dockerignore
#27 transferring context: 65B done
#27 DONE 0.4s

#28 [vendor-service internal] load build context
#28 DONE 0.0s

#29 [auth-service internal] load .dockerignore
#29 transferring context: 2B done
#29 DONE 0.4s

#25 [transaction-service build 1/6] FROM docker.io/library/golang:1.26-bookworm@sha256:4f4ab2c90005e7e63cb631f0b4427f05422f241622ee3ec4727cc5febbf83e34
#25 resolve docker.io/library/golang:1.26-bookworm@sha256:4f4ab2c90005e7e63cb631f0b4427f05422f241622ee3ec4727cc5febbf83e34 0.2s done
#25 DONE 0.2s

#30 [promotion-service internal] load .dockerignore
#30 transferring context: 2B done
#30 DONE 0.5s

#31 [transaction-service internal] load build context
#31 DONE 0.0s

#32 [user-service stage-1 1/4] FROM gcr.io/distroless/static-debian12:nonroot@sha256:a9329520abc449e3b14d5bc3a6ffae065bdde0f02667fa10880c49b35c109fd1
#32 resolve gcr.io/distroless/static-debian12:nonroot@sha256:a9329520abc449e3b14d5bc3a6ffae065bdde0f02667fa10880c49b35c109fd1 0.2s done
#32 DONE 0.2s

#33 [media-service internal] load .dockerignore
#33 transferring context: 2B done
#33 DONE 0.5s

#34 [notification-service internal] load .dockerignore
#34 transferring context: 2B done
#34 DONE 0.5s

#35 [shipping-service internal] load .dockerignore
#35 transferring context: 2B done
#35 DONE 0.5s

#36 [admin-service internal] load .dockerignore
#36 transferring context: 296B done
#36 DONE 0.6s

#25 [auth-service build 1/6] FROM docker.io/library/golang:1.26-bookworm@sha256:4f4ab2c90005e7e63cb631f0b4427f05422f241622ee3ec4727cc5febbf83e34
#25 resolve docker.io/library/golang:1.26-bookworm@sha256:4f4ab2c90005e7e63cb631f0b4427f05422f241622ee3ec4727cc5febbf83e34 0.2s done
#25 DONE 0.2s

#32 [auth-service stage-1 1/4] FROM gcr.io/distroless/static-debian12:nonroot@sha256:a9329520abc449e3b14d5bc3a6ffae065bdde0f02667fa10880c49b35c109fd1
#32 resolve gcr.io/distroless/static-debian12:nonroot@sha256:a9329520abc449e3b14d5bc3a6ffae065bdde0f02667fa10880c49b35c109fd1 0.2s done
#32 DONE 0.3s

#37 [promotion-service internal] load build context
#37 DONE 0.0s

#38 [media-service internal] load build context
#38 DONE 0.0s

#39 [shipping-service internal] load build context
#39 DONE 0.0s

#40 [notification-service internal] load build context
#40 DONE 0.0s

#41 [admin-service internal] load build context
#41 DONE 0.0s

#42 [shipping-service builder 1/6] FROM docker.io/library/golang:1.26-alpine@sha256:f85330846cde1e57ca9ec309382da3b8e6ae3ab943d2739500e08c86393a21b1
#42 resolve docker.io/library/golang:1.26-alpine@sha256:f85330846cde1e57ca9ec309382da3b8e6ae3ab943d2739500e08c86393a21b1
#42 ...

#23 [product-service internal] load build context
#23 transferring context: 3.98kB done
#23 DONE 0.2s

#42 [admin-service builder 1/6] FROM docker.io/library/golang:1.26-alpine@sha256:f85330846cde1e57ca9ec309382da3b8e6ae3ab943d2739500e08c86393a21b1
#42 resolve docker.io/library/golang:1.26-alpine@sha256:f85330846cde1e57ca9ec309382da3b8e6ae3ab943d2739500e08c86393a21b1 0.2s done#42 DONE 0.2s

#43 [shipping-service stage-1 1/6] FROM docker.io/library/alpine:3.19@sha256:6baf43584bcb78f2e5847d1de515f23499913ac9f12bdf834811a3145eb11ca1
#43 resolve docker.io/library/alpine:3.19@sha256:6baf43584bcb78f2e5847d1de515f23499913ac9f12bdf834811a3145eb11ca1 0.2s done
#43 DONE 0.3s

#28 [vendor-service internal] load build context
#28 transferring context: 3.94kB done
#28 DONE 0.3s

#31 [transaction-service internal] load build context
#31 transferring context: 4.68kB done
#31 DONE 0.2s

#21 [user-service internal] load build context
#21 transferring context: 2.65kB done
#21 DONE 0.3s

#44 [auth-service internal] load build context
#44 transferring context: 2.82kB done
#44 DONE 0.3s

#26 [search-service internal] load build context
#26 transferring context: 2.97kB done
#26 DONE 0.3s

#40 [notification-service internal] load build context
#40 transferring context: 2.85kB done
#40 DONE 0.1s

#38 [media-service internal] load build context
#38 transferring context: 1.88kB done
#38 DONE 0.1s

#39 [shipping-service internal] load build context
#39 transferring context: 2.43kB done
#39 DONE 0.1s

#37 [promotion-service internal] load build context
#37 transferring context: 4.09kB done
#37 DONE 0.2s

#45 [user-service build 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/user-service ./cmd
#45 CACHED

#46 [user-service build 4/6] RUN go mod download
#46 CACHED

#47 [user-service build 3/6] COPY go.mod go.sum ./
#47 CACHED

#48 [user-service build 5/6] COPY . .
#48 CACHED

#49 [user-service stage-1 3/4] COPY --from=build /out/user-service /app/user-service
#49 CACHED

#50 [vendor-service build 4/6] RUN go mod download
#50 CACHED

#51 [vendor-service build 5/6] COPY . .
#51 CACHED

#52 [vendor-service build 3/6] COPY go.mod go.sum ./
#52 CACHED

#53 [vendor-service stage-1 3/4] COPY --from=build /out/vendor-service /app/vendor-service
#53 CACHED

#54 [vendor-service build 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/vendor-service ./cmd
#54 CACHED

#55 [user-service stage-1 4/4] COPY --from=build /src/migrations /app/migrations
#55 CACHED

#56 [vendor-service stage-1 4/4] COPY --from=build /src/migrations /app/migrations
#56 CACHED

#57 [product-service stage-1 3/4] COPY --from=build /out/product-service /app/product-service
#57 CACHED

#58 [product-service build 3/6] COPY go.mod go.sum ./
#58 CACHED

#59 [product-service build 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/product-service ./cmd
#59 CACHED

#60 [product-service build 4/6] RUN go mod download
#60 CACHED

#61 [product-service build 5/6] COPY . .
#61 CACHED

#62 [product-service stage-1 4/4] COPY --from=build /src/migrations /app/migrations
#62 CACHED

#63 [transaction-service build 3/6] COPY go.mod go.sum ./
#63 CACHED

#64 [transaction-service build 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/transaction-service ./cmd
#64 CACHED

#65 [transaction-service build 5/6] COPY . .
#65 CACHED

#66 [transaction-service stage-1 3/4] COPY --from=build /out/transaction-service /app/transaction-service
#66 CACHED

#67 [transaction-service build 4/6] RUN go mod download
#67 CACHED

#68 [transaction-service stage-1 4/4] COPY --from=build /src/migrations /app/migrations
#68 CACHED

#69 [search-service build 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/search-service ./cmd
#69 CACHED

#70 [search-service stage-1 3/4] COPY --from=build /out/search-service /app/search-service
#70 CACHED

#71 [search-service build 5/6] COPY . .
#71 CACHED

#72 [search-service build 4/6] RUN go mod download
#72 CACHED

#73 [search-service build 3/6] COPY go.mod go.sum ./
#73 CACHED

#74 [auth-service build 3/6] COPY go.mod go.sum ./
#74 CACHED

#75 [auth-service build 4/6] RUN go mod download
#75 CACHED

#76 [vendor-service build 2/6] WORKDIR /src
#76 CACHED

#77 [auth-service build 5/6] COPY . .
#77 CACHED

#78 [auth-service build 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/auth-service ./cmd
#78 CACHED

#79 [auth-service stage-1 3/4] COPY --from=build /out/auth-service /app/auth-service
#79 CACHED

#80 [vendor-service stage-1 2/4] WORKDIR /app
#80 CACHED

#81 [search-service stage-1 4/4] COPY --from=build /src/migrations /app/migrations
#81 CACHED

#82 [auth-service stage-1 4/4] COPY --from=build /src/migrations /app/migrations
#82 CACHED

#83 [auth-service] exporting to image
#83 exporting layers done
#83 ...

#41 [admin-service internal] load build context
#41 transferring context: 5.43kB done
#41 DONE 0.1s

#83 [auth-service] exporting to image
#83 exporting manifest sha256:587d15fece1f63c52330f8bb5d15cbfa865d42dd67cec795c45830077312f6da
#83 ...

#84 [promotion-service builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -o /promotion-service ./cmd/main.go
#84 CACHED

#85 [promotion-service builder 4/6] RUN go mod download
#85 CACHED

#86 [promotion-service builder 3/6] COPY go.mod go.sum ./
#86 CACHED

#87 [promotion-service builder 5/6] COPY . .
#87 CACHED

#88 [promotion-service stage-1 5/6] COPY --from=builder /app/migrations ./migrations
#88 CACHED

#89 [promotion-service stage-1 4/6] COPY --from=builder /promotion-service .
#89 CACHED

#90 [promotion-service stage-1 6/6] COPY --from=builder /app/.env.example .env
#90 CACHED

#91 [media-service builder 5/6] COPY . .
#91 CACHED

#92 [media-service stage-1 5/6] COPY --from=builder /app/migrations ./migrations
#92 CACHED

#93 [media-service builder 3/6] COPY go.mod go.sum ./
#93 CACHED

#94 [media-service builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -o /media-service ./cmd/main.go
#94 CACHED

#95 [media-service builder 4/6] RUN go mod download
#95 CACHED

#96 [media-service stage-1 4/6] COPY --from=builder /media-service .
#96 CACHED

#97 [media-service stage-1 6/6] COPY --from=builder /app/.env.example .env
#97 CACHED

#98 [shipping-service stage-1 5/6] COPY --from=builder /app/migrations ./migrations
#98 CACHED

#99 [shipping-service builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -o /shipping-service ./cmd/main.go
#99 CACHED

#100 [shipping-service stage-1 4/6] COPY --from=builder /shipping-service .
#100 CACHED

#101 [shipping-service builder 3/6] COPY go.mod go.sum ./
#101 CACHED

#102 [shipping-service builder 5/6] COPY . .
#102 CACHED

#103 [shipping-service builder 4/6] RUN go mod download
#103 CACHED

#104 [shipping-service stage-1 6/6] COPY --from=builder /app/.env.example .env
#104 CACHED

#105 [media-service builder 2/6] WORKDIR /app
#105 CACHED

#106 [notification-service builder 3/6] COPY go.mod go.sum ./
#106 CACHED

#107 [media-service stage-1 2/6] RUN apk --no-cache add ca-certificates tzdata
#107 CACHED

#108 [notification-service builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -o /notification-service ./cmd/main.go
#108 CACHED

#109 [notification-service stage-1 4/6] COPY --from=builder /notification-service .
#109 CACHED

#110 [notification-service builder 5/6] COPY . .
#110 CACHED

#111 [notification-service stage-1 5/6] COPY --from=builder /app/migrations ./migrations
#111 CACHED

#112 [media-service stage-1 3/6] WORKDIR /app
#112 CACHED

#113 [notification-service builder 4/6] RUN go mod download
#113 CACHED

#114 [notification-service stage-1 6/6] COPY --from=builder /app/.env.example .env
#114 CACHED

#115 [admin-service stage-1 3/5] WORKDIR /app
#115 CACHED

#116 [admin-service builder 3/7] WORKDIR /src
#116 CACHED

#117 [admin-service builder 5/7] RUN go mod download
#117 CACHED

#118 [admin-service builder 2/7] RUN apk add --no-cache git ca-certificates
#118 CACHED

#119 [admin-service builder 7/7] RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64     go build -trimpath -ldflags="-s -w" -o /out/admin-service ./cmd
#119 CACHED

#120 [admin-service stage-1 2/5] RUN apk add --no-cache ca-certificates tzdata     && addgroup -S appgroup     && adduser  -S appuser -G appgroup
#120 CACHED

#121 [admin-service builder 4/7] COPY go.mod go.sum ./
#121 CACHED

#122 [admin-service builder 6/7] COPY . .
#122 CACHED

#123 [admin-service stage-1 4/5] COPY --from=builder /out/admin-service ./admin-service
#123 CACHED

#124 [admin-service stage-1 5/5] COPY --from=builder /src/migrations ./migrations
#124 CACHED

#83 [auth-service] exporting to image
#83 exporting manifest sha256:587d15fece1f63c52330f8bb5d15cbfa865d42dd67cec795c45830077312f6da 0.1s done
#83 exporting config sha256:64ec590aaa17fb9d4855166db2d6a0ee2e77957ca3037e7c76c0ff1ef4382b43 0.1s done
#83 exporting attestation manifest sha256:00b3ef14feff8f1c28855e4c1869aad8af808436f570d229602dd162fe24fd76
#83 exporting attestation manifest sha256:00b3ef14feff8f1c28855e4c1869aad8af808436f570d229602dd162fe24fd76 0.3s done
#83 exporting manifest list sha256:f3051406057b7d0efbf359e518fdbe0016ad38a44067970755f95a476884a657
#83 ...

#125 [transaction-service] exporting to image
#125 exporting layers done
#125 exporting manifest sha256:61db8ba940e737290f1c43ecd619754f3b05a2a38c6c74b95e56454b7607cb5e 0.0s done
#125 exporting config sha256:ad2fd290165658dc5816c1fe922afe06420fa93f718e9ab7478d7d9b8dd1db10 0.0s done
#125 exporting attestation manifest sha256:f3aebebb86cc6470610c5d8b9ecf6b2f9067054119c5e2a2429030db38649415 0.4s done
#125 exporting manifest list sha256:56289c59863845f5f935cced807e23ef5c38cd9e0677071406737f9315250f23 0.1s done
#125 naming to docker.io/library/iqmalr-pedia-transaction-service:latest 0.1s done
#125 unpacking to docker.io/library/iqmalr-pedia-transaction-service:latest 0.1s done
#125 DONE 1.0s

#83 [auth-service] exporting to image
#83 exporting manifest list sha256:f3051406057b7d0efbf359e518fdbe0016ad38a44067970755f95a476884a657 0.1s done
#83 naming to docker.io/library/iqmalr-pedia-auth-service:latest 0.0s done
#83 unpacking to docker.io/library/iqmalr-pedia-auth-service:latest
#83 unpacking to docker.io/library/iqmalr-pedia-auth-service:latest 0.1s done
#83 DONE 1.1s

#126 [product-service] exporting to image
#126 exporting layers done
#126 exporting manifest sha256:fd1732aadf4de0d80c03bebd8d64b41acf979f00ba72ddeb7fb89ec7ebbd6622 0.0s done
#126 exporting config sha256:04d987a376923dacd128902a881a4f6278998ce1e18efc873ff5b9123645b7a8 0.0s done
#126 exporting attestation manifest sha256:5f812a090100d4e8bed81980c081c44061545b41025fb2bc979767443c4cfa47 0.3s done
#126 exporting manifest list sha256:cf50cc2cce91a273031a363052bfe31a9e1d39d3db24977d1a29b950fee7e187 0.1s done
#126 naming to docker.io/library/iqmalr-pedia-product-service:latest 0.1s done
#126 unpacking to docker.io/library/iqmalr-pedia-product-service:latest 0.1s done
#126 DONE 1.1s

#127 [search-service] exporting to image
#127 exporting layers done
#127 exporting manifest sha256:f17796b47f3846a89189381d5dfedb9e332650b00eb3dd29527addcf8bba13df 0.1s done
#127 exporting config sha256:26891f2e9f6b6081fe3133fd65984421be029614d67c384c1bdf9fed8b33500c 0.1s done
#127 exporting attestation manifest sha256:080202f17ff5ba4414f44db5fd3e5f7f19ae418ca672614661cceacaa2907853 0.3s done
#127 exporting manifest list sha256:f00b975d8c290c6bc5d076208134fece510fa229e625e39ea0317dd0017700d6 0.1s done
#127 naming to docker.io/library/iqmalr-pedia-search-service:latest 0.1s done
#127 unpacking to docker.io/library/iqmalr-pedia-search-service:latest 0.1s done
#127 DONE 1.0s

#128 [admin-service] exporting to image
#128 exporting layers done
#128 exporting manifest sha256:c30b5c40e2eba22bbfcdc6ce2c3365c2830e22c60b70acc62b3641d8d459e999 0.1s done
#128 exporting config sha256:8ab54210837b9ea58eb1991af8e269fe4121ca417fd034415d3271a53c4bf7f1 0.0s done
#128 exporting attestation manifest sha256:0431ac5b39263612620656622b0d2298b7664678a894af170e528e29c067c4ba 0.3s done
#128 exporting manifest list sha256:b10fc6960c033d75216e40ec184409e471b3b8aadf763d211f74906ea0125dcb 0.1s done
#128 naming to docker.io/library/iqmalr-pedia-admin-service:latest
#128 ...

#129 [user-service] exporting to image
#129 exporting layers done
#129 exporting manifest sha256:e576d99bd8f5c20968d6e80341d63edb3e91df5d1367fa3ba93c785d4cc59da7 0.0s done
#129 exporting config sha256:472c14dd8b1346c35ae253bb68c979185628cf85bd3bff940c63c8a978ccbd9e 0.1s done
#129 exporting attestation manifest sha256:da4e0a7547919466ffa7807b81b3143639b72c97ffcd2231ebec18fb6ce7a998 0.3s done
#129 exporting manifest list sha256:18759ff78e312f99f1e8ac3fc34ccdf5c8cd59287d4a8b6f0040b7f199562208 0.1s done
#129 naming to docker.io/library/iqmalr-pedia-user-service:latest 0.1s done
#129 unpacking to docker.io/library/iqmalr-pedia-user-service:latest 0.1s done
#129 DONE 1.1s

#130 [vendor-service] exporting to image
#130 exporting layers done
#130 exporting manifest sha256:a2e56b9c73fe04107702f4b944335b5af6fced008ae5417b433155d32bb66335 0.1s done
#130 exporting config sha256:4dc0cf2f5d7d22c31732f34265d57a771ac6a14155424e69afb18ed7b43380c5 0.2s done
#130 exporting attestation manifest sha256:09855ea1a033e1b3ceea312058e20cee036ebe5ac5c90eb7cb5f39a39a2a9bc0 0.3s done
#130 exporting manifest list sha256:6b50dcacf15e4db211c8e653d10a0a4a265bdff72e5dc547aa97c8ea4675bd3f 0.1s done
#130 naming to docker.io/library/iqmalr-pedia-vendor-service:latest 0.1s done
#130 unpacking to docker.io/library/iqmalr-pedia-vendor-service:latest 0.1s done
#130 DONE 1.1s

#128 [admin-service] exporting to image
#128 naming to docker.io/library/iqmalr-pedia-admin-service:latest 0.1s done
#128 unpacking to docker.io/library/iqmalr-pedia-admin-service:latest 0.1s done
#128 DONE 0.9s

#131 [notification-service] exporting to image
#131 exporting layers done
#131 exporting manifest sha256:6e0492bd7d2d6dd816bc943bf205e2875b1d7e707b40b6bb82fd5ce6035cf243 0.1s done
#131 exporting config sha256:27362fa9e8f820638c631cb11be16036deb1f96833a11928ecd1b2d2d04c57bf 0.1s done
#131 exporting attestation manifest sha256:e4ccc902c2f55534d74680cd3b50aed16a023e9cc8b389d8c2b76831af97d5f9 0.3s done
#131 exporting manifest list sha256:baf2ceb56005d7b1e84acd044eb77f6d21e0df55de2de9def912c2c31881e670 0.1s done
#131 naming to docker.io/library/iqmalr-pedia-notification-service:latest 0.0s done
#131 unpacking to docker.io/library/iqmalr-pedia-notification-service:latest 0.1s done
#131 DONE 1.0s

#132 [promotion-service] exporting to image
#132 exporting layers done
#132 exporting manifest sha256:3c8cf007dbad3db5350005a6518737ad2a5cc4a5c1f4efeb5f70a40b05397d39 0.2s done
#132 exporting config sha256:e4d7c5a210c6b816d5610d0e6938aa01adf2eba46414732cb6bd3229f1d08502 0.1s done
#132 exporting attestation manifest sha256:0255fd03bbbac7f813c90fb3e96f626ab2fc35dd9b9872b320d846a8f8776cd6 0.3s done
#132 exporting manifest list sha256:f4119855e9d64c2e57b30c620825b8ab13d2e19e206677276a93de1da17b0582 0.1s done
#132 naming to docker.io/library/iqmalr-pedia-promotion-service:latest 0.1s done
#132 unpacking to docker.io/library/iqmalr-pedia-promotion-service:latest 0.1s done
#132 DONE 1.1s

#133 [shipping-service] exporting to image
#133 exporting layers done
#133 exporting manifest sha256:a6b4caa833f05f59434a5e0ee2862c747cfc96076a17be7f51e869fc0fb8a118 0.2s done
#133 exporting config sha256:321e3844e0f2f5a5397322232ae6609527c53a65739fce3178512ac2b0438ae1 0.1s done
#133 exporting attestation manifest sha256:fe4d7c5a0c782cb16ba103979bf4ecd4c38fab879c551f42b263dd08702f6cef 0.3s done
#133 exporting manifest list sha256:c79d711cd75bb40ebf8a477fb50a509239e3d7e6aa88d7ae4bcb2ff0696cd2e5 0.1s done
#133 naming to docker.io/library/iqmalr-pedia-shipping-service:latest 0.1s done
#133 unpacking to docker.io/library/iqmalr-pedia-shipping-service:latest 0.1s done
#133 DONE 1.0s

#134 [media-service] exporting to image
#134 exporting layers done
#134 exporting manifest sha256:d9af58faa1502a91cc193ef9ec345dc8994e4648809eee9fadc17cf7fcba62ba 0.2s done
#134 exporting config sha256:6781c8fad87da33b302b73c54163466173b9c3f9fba72780631a5b350db59e77 0.1s done
#134 exporting attestation manifest sha256:8ab35b90d62de3691cfae91f15838b6a0d6b9ad9008f8254b3022f082c079f1a 0.3s done
#134 exporting manifest list sha256:b3c0ddd29d3586342590ef32be0ed80b59e1abc6fb2f9b3a127755dff9847d6f 0.1s done
#134 naming to docker.io/library/iqmalr-pedia-media-service:latest 0.1s done
#134 unpacking to docker.io/library/iqmalr-pedia-media-service:latest 0.1s done
#134 DONE 1.1s

#135 [transaction-service] resolving provenance for metadata file
#135 DONE 0.5s

#136 [promotion-service] resolving provenance for metadata file
#136 DONE 0.0s

#137 [user-service] resolving provenance for metadata file
#137 DONE 0.4s

#138 [vendor-service] resolving provenance for metadata file
#138 DONE 0.3s

#139 [media-service] resolving provenance for metadata file
#139 DONE 0.1s

#140 [product-service] resolving provenance for metadata file
#140 DONE 0.5s

#141 [shipping-service] resolving provenance for metadata file
#141 DONE 0.2s

#142 [admin-service] resolving provenance for metadata file
#142 DONE 0.2s

#143 [notification-service] resolving provenance for metadata file
#143 DONE 0.3s

#144 [search-service] resolving provenance for metadata file
#144 DONE 0.1s

#145 [auth-service] resolving provenance for metadata file
#145 DONE 0.4s
[+] up 39/39
 ✔ Image iqmalr-pedia-admin-service             Built                                                                        6.4ss ✔ Image iqmalr-pedia-transaction-service       Built                                                                        6.4ss ✔ Image iqmalr-pedia-notification-service      Built                                                                        6.4ss ✔ Image iqmalr-pedia-media-service             Built                                                                        6.4ss ✔ Image iqmalr-pedia-shipping-service          Built                                                                        6.4ss ✔ Image iqmalr-pedia-search-service            Built                                                                        6.4ss ✔ Image iqmalr-pedia-promotion-service         Built                                                                        6.4ss ✔ Image iqmalr-pedia-auth-service              Built                                                                        6.4ss ✔ Image iqmalr-pedia-user-service              Built                                                                        6.4ss ✔ Image iqmalr-pedia-vendor-service            Built                                                                        6.4ss ✔ Image iqmalr-pedia-product-service           Built                                                                        6.4ss ✔ Network iqmalr-pedia_iqmalr                  Created                                                                      0.0ss ✔ Volume iqmalr-pedia_vendor_pgdata            Created                                                                      0.0ss ✔ Volume iqmalr-pedia_loki_data                Created                                                                      0.0ss ✔ Volume iqmalr-pedia_grafana_data             Created                                                                      0.0ss ✔ Volume iqmalr-pedia_prometheus_data          Created                                                                      0.0ss ✔ Volume iqmalr-pedia_es_data                  Created                                                                      0.0ss ✔ Volume iqmalr-pedia_rabbitmq_data            Created                                                                      0.0ss ✔ Container iqmalr-pedia-swagger-ui-1          Created                                                                      0.2ss ✔ Container iqmalr-pedia-rabbitmq-1            Healthy                                                                      8.7ss ✔ Container iqmalr-pedia-loki-1                Created                                                                      0.3ss ✔ Container iqmalr-pedia-redis-1               Healthy                                                                      6.7ss ✔ Container iqmalr-pedia-prometheus-1          Created                                                                      0.2ss ✔ Container iqmalr-pedia-kong-1                Healthy                                                                      12.7s ✔ Container iqmalr-pedia-postgres-1            Healthy                                                                      12.6s ✔ Container iqmalr-pedia-elasticsearch-1       Healthy                                                                      23.7s ✔ Container iqmalr-pedia-promtail-1            Created                                                                      0.3ss ✔ Container iqmalr-pedia-grafana-1             Created                                                                      0.4ss ✔ Container admin-service                      Created                                                                      0.5ss ✔ Container iqmalr-pedia-vendor-service-1      Created                                                                      0.5ss ✔ Container iqmalr-pedia-product-service-1     Created                                                                      0.5ss ✔ Container iqmalr-pedia-user-service-1        Created                                                                      0.5ss ✔ Container iqmalr-pedia-search-service-1      Created                                                                      0.5ss ✔ Container iqmalr-pedia-transaction-service-1 Created                                                                      0.5ss ✔ Container iqmalr-pedia-media-service-1       Created                                                                      0.4ss ... 4 more                                                                                                                       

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
  ⏱  2.4m

━━━ Step 3: Vendors ━━━
  Creating 242 vendors...
  ✓ Created/existing: 242/242
  ✓ Approved all vendors
  ✓ Mapped: 242 vendor IDs
  ⏱  4.3s

━━━ Step 4: Products ━━━
  Creating 1358 products from 27 files...
  ✓ Products: 1358 created, 1358 published (of 1358)
  ⏱  10.4s

━━━ Step 5: Variants ━━━
  Creating 5204 variants from 27 files...
  ✓ Variants: 4163/5204
  Waiting 5s for search index...
  ⏱  11.1s

━━━ Step 6: Promotions ━━━
  ✓ Promotions: 2/5
  ⏱  1.9s

━━━ Step 7: Vendor Vouchers ━━━
  Creating 84 vendor vouchers...
  ✓ Vendor vouchers: 47/84
  ⏱  1.9s

━━━ Step 8: Transactions ━━━
  Loading 3530 transactions from 27 files...
  ⚠ Skipped: 796
  ✓ Transactions: 2734/3530
  ⏱  33.5s

━━━ Step 9: Reviews ━━━
  Loaded 2700 customer user IDs
  Creating 3010 reviews from 27 files...
  ✓ Reviews: 2332/3010
  ⏱  4.7s


┌─────┬──────────────────┬──────────┬──────────┬──────────┬────────┬──────────┐
│ #   │ Step             │ Total    │ Success  │ Failed   │ Rate   │ Time     │
├─────┼──────────────────┼──────────┼──────────┼──────────┼────────┼──────────┤
│ ✓ 1 │ Categories       │       72 │       72 │        0 │ 100.0% │     9.6s │
│ ✓ 2 │ Users            │     2943 │     2943 │        0 │ 100.0% │     2.4m │
│ ✓ 3 │ Vendors          │      242 │      242 │        0 │ 100.0% │     4.3s │
│ ✓ 4 │ Products         │     1358 │     1358 │        0 │ 100.0% │    10.4s │
│ ⚠ 5 │ Variants         │     5204 │     4163 │     1041 │  80.0% │    11.1s │
│ ⚠ 6 │ Promotions       │        5 │        2 │        3 │  40.0% │     1.9s │
│ ⚠ 7 │ Vendor Vouchers  │       84 │       47 │       37 │  56.0% │     1.9s │
│ ⚠ 8 │ Transactions     │     3530 │     2734 │        0 │  77.5% │    33.5s │
│ ⚠ 9 │ Reviews          │     3010 │     2332 │      678 │  77.5% │     4.7s │
├─────┴──────────────────┴──────────┴──────────┴──────────┴────────┴──────────┤
│ Overall: PARTIAL  │  Steps: 4 pass, 5 partial, 0 fail  │  Total: 3.7m     │
└─────────────────────────────────────────────────────────────────────────────┘

  Report: ..\..\reports\seed-report-2026-04-19T12-36-12.json

iqmalr@DESKTOP-FI8O7JT MINGW64 /d/iqmalr-pedia/seed/cmd/seeder (development)
$ 