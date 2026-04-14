# Build (Go 1.24+ per go.mod)
FROM golang:1.26-bookworm AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/transaction-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/transaction-service /app/transaction-service
COPY --from=build /src/migrations /app/migrations

ENV SERVER_PORT=8086
EXPOSE 8086
USER nonroot:nonroot
ENTRYPOINT ["/app/transaction-service"]
