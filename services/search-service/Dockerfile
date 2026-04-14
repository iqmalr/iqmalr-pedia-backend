# Build
FROM golang:1.26-bookworm AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/search-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/search-service /app/search-service
COPY --from=build /src/migrations /app/migrations

ENV SERVER_PORT=8085
EXPOSE 8085
USER nonroot:nonroot
ENTRYPOINT ["/app/search-service"]
