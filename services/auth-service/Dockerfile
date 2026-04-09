# Build
FROM golang:1.24-bookworm AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/auth-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/auth-service /app/auth-service
COPY --from=build /src/migrations /app/migrations

ENV SERVER_PORT=8081
EXPOSE 8081
USER nonroot:nonroot
ENTRYPOINT ["/app/auth-service"]
