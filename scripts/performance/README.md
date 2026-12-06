# Local performance verification

`run-local.sh` runs the gateway, configurable-latency upstream, PostgreSQL, Redis, and k6 in a unique Docker Compose project and private bridge network. PostgreSQL and Redis store state on tmpfs; there are no named volumes. Only two loopback-bound gateway ports are published, for readiness checks and synthetic-account setup. k6 traffic stays on the Compose network; the runner never reads `.env`, attaches to the application's existing Compose project, or contacts public services.

## Prerequisites

- Docker Engine / Docker Desktop with Docker Compose v2.
- `curl`, `jq`, `python3`, and Bash on the host.
- Docker access to `golang:1.25.0-alpine`, `alpine:3.21`, and `grafana/k6:0.56.0`.

Go builds happen inside the pinned Go 1.25.0 container image; the host Go installation is not used by the harness.

## Run

```bash
scripts/performance/run-local.sh smoke
scripts/performance/run-local.sh full
```

`smoke` uses short workloads to validate setup. `full` repeats direct-upstream and gateway-proxy comparisons, runs authenticated consumer and two-tenant traffic, ramps up to 50 virtual users, sustains 20 VUs for 60 seconds, and separately verifies expected HTTP 429 responses. k6 JSON summaries include request rate, median/p50, p90, p95, p99 latency, unexpected response counts, and expected 429 counts. Timestamped summaries, k6 logs, and periodic gateway CPU/memory samples are written under `docs/verification/performance-results/`.

`UPSTREAM_DELAY` controls the controlled upstream response delay (default `10ms`). `RESULTS_DIR` can point to another output directory. Each invocation creates a unique Compose project, private DB/Redis state, synthetic tenant/API-key data, and cleans up only its own containers and network, including on interruption. Failure logs are retained in the results directory.

The primary gateway has a 1,000,000-request fixed-window limit so rate limiting does not constrain throughput scenarios. Rate-limit enforcement targets a second gateway using Redis database 1 and a five-request/minute limit; only that scenario accepts HTTP 429 as expected. Direct upstream and gateway-proxy modes use the same upstream service and delay. Their latency difference includes API-key authentication, PostgreSQL, Redis rate limiting, proxying, and container/network effects—not only Go handler overhead.

Docker `stats` values are approximate samples, not a profiler; the measured run produced about two-second sample intervals. CPU percentages can exceed 100% when multiple cores are used. Results depend on host and Docker resource allocation; they are local measurements, not production capacity or a language comparison. The full workflow is manually triggered and intentionally excluded from pull-request CI.
