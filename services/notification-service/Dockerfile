FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /notification-service ./cmd/main.go

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /notification-service .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/.env.example .env

EXPOSE 8089

ENTRYPOINT ["./notification-service"]
