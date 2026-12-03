# go-service-observability

Serviço HTTP pequeno em Go para praticar os fundamentos de **observabilidade** e
**confiabilidade** que um time de SRE espera de qualquer serviço em produção.

## O que tem aqui

| Conceito | Como foi feito |
|---|---|
| Liveness probe | `GET /healthz`: o processo está vivo |
| Readiness probe | `GET /readyz`: retorna 503 durante o startup e o shutdown |
| Métricas | `GET /metrics` no formato Prometheus (contador, histograma de latência, gauge de requisições em andamento, métricas de runtime do Go) |
| Logs estruturados | JSON com `log/slog` (método, rota, status, duração) |
| Graceful shutdown | Ao receber `SIGTERM`, sai do "ready", termina as requisições em andamento e encerra |
| Alertas | Regras do Prometheus para taxa de erro, latência p95 e serviço fora do ar |
| Container | Build multi-stage e imagem final distroless rodando como usuário não-root |

O endpoint `GET /api/work` simula trabalho com latência aleatória e uma taxa de erro
configurável (`FAIL_RATE`), para que as métricas e os alertas tenham dados para mostrar.

## Rodando localmente

```bash
go run .
curl localhost:8080/healthz
curl localhost:8080/api/work
curl localhost:8080/metrics | grep http_requests_total
```

## Rodando com Prometheus

```bash
docker compose up --build
```

- App: http://localhost:8080
- Prometheus: http://localhost:9090 (veja a aba **Alerts**)

Gerando tráfego para ver as métricas:

```bash
for i in $(seq 200); do curl -s localhost:8080/api/work > /dev/null; done
```

Algumas consultas PromQL úteis:

```promql
# requisições por segundo
sum(rate(http_requests_total[1m]))

# taxa de erro
sum(rate(http_requests_total{status=~"5.."}[1m])) / sum(rate(http_requests_total[1m]))

# latência p95
histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[1m])))
```

## Variáveis de ambiente

| Variável | Padrão | Descrição |
|---|---|---|
| `PORT` | `8080` | Porta HTTP |
| `FAIL_RATE` | `0.05` | Probabilidade (0 a 1) de `/api/work` retornar 500 |

## Testes

```bash
go test -race ./...
```
