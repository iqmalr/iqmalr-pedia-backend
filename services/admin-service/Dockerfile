# ─── Stage 1: build ────────────────────────────────────────────────────────────
FROM golang:1.26-alpine AS builder
RUN apk add --no-cache git ca-certificates

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/admin-service ./cmd

# ─── Stage 2: final ────────────────────────────────────────────────────────────
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser  -S appuser -G appgroup

WORKDIR /app
COPY --from=builder /out/admin-service ./admin-service
COPY --from=builder /src/migrations ./migrations

ENV SERVER_PORT=8090
EXPOSE 8090

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost:8090/health || exit 1

USER appuser
ENTRYPOINT ["./admin-service"]
