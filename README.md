# go-service-observability

A small HTTP service in Go built to practice the **observability** and **reliability**
fundamentals an SRE team expects from any production service.

## What's inside

| Concept | How it's done |
|---|---|
| Liveness probe | `GET /healthz`: the process is alive |
| Readiness probe | `GET /readyz`: returns 503 during startup and shutdown |
| Metrics | `GET /metrics` in Prometheus format (request counter, latency histogram, in-flight gauge, Go runtime metrics) |
| Structured logs | JSON via `log/slog` (method, route, status, duration) |
| Graceful shutdown | On `SIGTERM` it stops being "ready", drains in-flight requests and exits |
| Alerting | Prometheus rules for error rate, p95 latency and service down |
| Container | Multi-stage build and a distroless final image running as non-root |

The `GET /api/work` endpoint simulates work with random latency and a configurable
error rate (`FAIL_RATE`), so the metrics and alerts have data to show.

## Running locally

```bash
go run .
curl localhost:8080/healthz
curl localhost:8080/api/work
curl localhost:8080/metrics | grep http_requests_total
```

## Running with Prometheus

```bash
docker compose up --build
```

- App: http://localhost:8080
- Prometheus: http://localhost:9090 (see the **Alerts** tab)

Generate some traffic to see the metrics:

```bash
for i in $(seq 200); do curl -s localhost:8080/api/work > /dev/null; done
```

Useful PromQL queries:

```promql
# requests per second
sum(rate(http_requests_total[1m]))

# error rate
sum(rate(http_requests_total{status=~"5.."}[1m])) / sum(rate(http_requests_total[1m]))

# p95 latency
histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[1m])))
```

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `FAIL_RATE` | `0.05` | Probability (0 to 1) that `/api/work` returns 500 |

## Tests

```bash
go test -race ./...
```
