# UzRailpass Proxy API

A lightweight Go Fiber v2 backend API that proxies train search requests to `eticket.uzrailpass.uz` with thread-safe, automatic CSRF token management and interactive Swagger UI documentation.

## Features

- **Train Search Proxy (`POST /api/trains/search`)**: Forwards search payloads to UzRailpass and returns the upstream JSON response directly.
- **Automatic CSRF Management**: Persists cookies to `session/csrf.json` and uses a mutex-protected `TokenManager` to safely refresh expired tokens (`400`, `401`, `403`, `419`) across concurrent requests.
- **Swagger UI (`/swagger/index.html`)**: Interactive API documentation generated with Swaggo.
- **Health Check (`GET /health`)**: Simple readiness/liveness endpoint for container orchestration.
- **Docker Ready**: Multi-stage `Dockerfile` and `docker-compose.yml` with persistent session volume and healthcheck.

## Project Structure

| File | Purpose |
| :--- | :--- |
| `main.go` | Fiber server setup, `TokenManager`, Swagger annotations, and HTTP handlers |
| `get_csrf.go` | Fetches and persists CSRF cookies from `eticket.uzrailpass.uz` |
| `fetch_data.go` | `Payload` structs and upstream `POST` request helper |
| `main_test.go` | Unit and endpoint tests using `app.Test` and mocked HTTP transport |
| `Dockerfile` | Multi-stage Alpine build (`golang:1.27-alpine` -> `alpine:3.20`) |
| `docker-compose.yml` | Service definition, port mapping, `./session` volume, and healthcheck |

## Prerequisites

- Go `1.27.4` or newer (or adjust `go.mod` if using an earlier version)
- [Swag CLI](https://www.google.com/search?q=https%3A%2F%2Fgithub.com%2Fswaggo%2Fswag) (for regenerating Swagger docs)
- Docker & Docker Compose (for containerized runs)

## Local Setup

1. **Initialize the Go module and install dependencies**:
   ```bash
   go mod init uzrail-api
   go get github.com/gofiber/fiber/v2 github.com/gofiber/swagger
   go install github.com/swaggo/swag/cmd/swag@latest
   ```

2. **Generate Swagger documentation**:
   ```bash
   $(go env GOPATH)/bin/swag init
   ```

3. **Run the server**:
   ```bash
   go run .
   ```

The server listens on `:3000` by default (configurable via the `PORT` environment variable).

## Running with Docker Compose

Build and start the container in the background:

```bash
docker compose up -d --build
```

Useful commands:

```bash
# View logs
docker compose logs -f

# Stop and remove containers
docker compose down
```

The `./session` directory is mounted to `/app/session` inside the container so `csrf.json` persists across restarts.

## API Reference

Interactive documentation is available at `http://localhost:3000/swagger/index.html` once the server is running.

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Returns `{"status": "ok"}` |
| `POST` | `/api/trains/search` | Searches available trains for the given route and date |
| `GET` | `/swagger/*` | Serves Swagger UI and OpenAPI spec |

### Example Request

```bash
curl -X POST http://localhost:3000/api/trains/search \
  -H "Content-Type: application/json" \
  -d '{
    "directions": {
      "forward": {
        "date": "2026-12-22",
        "depStationCode": "2900700",
        "arvStationCode": "2900000"
      }
    },
    "routeType": "INTERCITY"
  }'
```

- `directions.forward.date`, `depStationCode`, and `arvStationCode` are required.
- `routeType` defaults to `"INTERCITY"` if omitted.

## Testing

Run the test suite (uses a mocked HTTP client so no external network calls are made):

```bash
go test -v ./...
```
