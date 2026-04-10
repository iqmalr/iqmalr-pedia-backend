FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /promotion-service ./cmd/main.go

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /promotion-service .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/.env.example .env

EXPOSE 8088

ENTRYPOINT ["./promotion-service"]
