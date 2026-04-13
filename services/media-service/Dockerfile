FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /media-service ./cmd/main.go

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /media-service .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/.env.example .env

EXPOSE 3010

ENTRYPOINT ["./media-service"]
