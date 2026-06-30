# Production-Grade API with Observability

A production-ready REST API built with Go demonstrating the three pillars of observability: metrics, logging, and health checks.

## Features

- Full CRUD REST API for products
- Prometheus metrics — request count, latency histograms, error rates
- Structured logging with request IDs (`log/slog`)
- Health checks — `/health/live` and `/health/ready` (Kubernetes-ready)
- Per-IP rate limiting with token bucket algorithm
- Grafana dashboard for real-time monitoring
- Graceful shutdown on SIGTERM/SIGINT

## Stack

- Go, PostgreSQL
- Prometheus + Grafana
- `go-chi/chi` for routing
- `prometheus/client_golang` for metrics
- `golang.org/x/time/rate` for rate limiting

## Project Structure

```
cmd/server/          — server entry point
internal/
  product/           — model, repository, HTTP handler
  middleware/        — logging, metrics, rate limiting
  health/            — liveness and readiness handlers
  metrics/           — Prometheus counter and histogram definitions
  utils/             — shared HTTP helpers
```

## Running

Start infrastructure:
```bash
docker-compose up -d
```

Start the server:
```bash
DATABASE_URL=postgres://postgres:postgres@localhost:5434/productdb?sslmode=disable \
go run ./cmd/server
```

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | /api/products | List all products |
| POST | /api/products | Create a product |
| GET | /api/products/{id} | Get product by ID |
| PATCH | /api/products/{id} | Update product |
| DELETE | /api/products/{id} | Delete product |
| GET | /health/live | Liveness check |
| GET | /health/ready | Readiness check (DB ping) |
| GET | /metrics | Prometheus metrics |

## Observability

- **Prometheus** — http://localhost:9090
- **Grafana** — http://localhost:3000 (admin/admin)

Add Prometheus data source in Grafana: `http://prometheus:9090`

Key PromQL queries:
```
# Request rate
rate(http_requests_total[1m])

# p99 latency
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[1m]))

# Error rate
rate(http_requests_total{status=~"5.."}[1m])
```
