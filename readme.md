# Holidays API

A simple Go API built with Gin to fetch and filter holidays (feriados) from [api.victorsanmartin.com/feriados/en.json](https://api.victorsanmartin.com/feriados/en.json). Data is loaded once on initialization with retries. Supports type (case-insensitive) and date range filtering, JSON/XML responses, logging, rate limiting, and Docker containerization.

## Features
- **Data Fetching**: Single load with `sync.Once`, exponential backoff retries on failure.
- **Filtering**: By `type` (e.g., "civil"/"Civil", "religioso"/"Religioso") and date range (`start_date`, `end_date` in YYYY-MM-DD).
- **Responses**: JSON (default) or XML via `Accept` header.
- **Middlewares**: CORS, request ID (UUID in headers/context), rate limiting (token bucket: 1 req/sec).
- **Logging**: Structured with logrus, including request IDs for traceability.
- **Validation**: 400 Bad Request on invalid dates.
- **Health Check**: `/health` endpoint for Docker probes.
- **Testing**: Unit tests for service (init, filtering) with mocks.
- **Docker**: Multi-stage build (builder/prod/dev). Prod: Slim Alpine image. Dev: Hot reload with Air, code volume mount.

## Requirements
- Go 1.24
- Docker (for containerization)

## Setup and Run Locally
1. Clone the repo.
2. Install deps: `go mod tidy`.
3. Run: `go run main.go`.
    - Server starts on `:8080` (or `$PORT` env).
4. Test: `curl "http://localhost:8080/api/v1/holidays?type=civil&start_date=2024-01-01&end_date=2024-12-31"`.

For XML: Add `-H "Accept: application/xml"`.

## Docker Setup
### Dev Mode (Hot Reload)
- Build and run: `docker compose up --build`.
- Edits to `.go` files auto-rebuild/restart via Air.
- Probes `/health` every 7s.

### Prod Mode
- Build: `docker build --target prod -t holidays-api-prod .`.
- Run: `docker run -p 8080:8080 holidays-api-prod`.
- Slim image, no reload. Probes `/health` every 30s.

## Testing
- Run: `go test -v ./... -cover`.
- Covers service init (happy/error), filtering (edges/case-insensitivity).

## API Endpoints
- **GET /api/v1/holidays**
    - Query Params:
        - `type`: Filter by holiday type (case-insensitive, e.g., "civil").
        - `start_date`: Start date (YYYY-MM-DD).
        - `end_date`: End date (YYYY-MM-DD).
    - Example Response (JSON): `[{"date":"2024-01-01","title":"Año Nuevo","type":"Civil","inalienable":true,"extra":"Civil e Irrenunciable"}, ...]`.

## Notes
- Rate limited to 1 req/sec (configurable).
- Logs include request IDs for debugging.
- No external deps installable in Docker—pre-built binary.