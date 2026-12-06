# Multi-Tenant API Gateway

A portfolio MVP exploring Go for concurrent, network-heavy services and explicit multi-tenant isolation. Not enterprise-grade or production-proven.

**Public demo:** [multi-tenant-api-gateway.pages.dev](https://multi-tenant-api-gateway.pages.dev/)

## Architecture

```mermaid
flowchart LR
  Admin[React admin UI] -->|JWT| Gateway[Go API gateway]
  Consumer[API consumers] -->|API key| Gateway
  Gateway -->|tenant-scoped records| PostgreSQL[(PostgreSQL)]
  Gateway -->|tenant-aware counters| Redis[(Redis)]
  Gateway -->|authorized proxy routes| Upstream[Configured upstreams]
```

## Capabilities

- Tenant registration and admin JWT authentication.
- Tenant-scoped API key creation, listing, authentication, and revocation.
- Redis-backed tenant-aware fixed-window rate limiting.
- Per-tenant upstream proxying, request IDs, structured logs, and in-memory traffic summaries.
- Separate liveness (`/health`) and PostgreSQL/Redis readiness (`/readyz`) checks.
- Build identity via backend `/version` and frontend `/version.json`.

## Tenant isolation and security

- Tenant identity comes from validated JWT claims or API-key records; request-supplied tenant IDs are not trusted.
- API-key list/revoke queries are tenant-scoped; cross-tenant revocation is covered by PostgreSQL integration tests.
- Rate-limit keys include tenant, normalized route, and window; upstream routing is resolved from trusted tenant configuration.
- Rejected unauthenticated requests cannot attribute traffic to a client-selected tenant.
- Secrets belong in environment variables/provider secret stores. Local and performance tests use synthetic credentials.

## Technology

Go `net/http`, PostgreSQL, Redis, React, TypeScript, Vite, Docker Compose, GitHub Actions; deployment hooks target Render and Cloudflare Pages (with Neon and Upstash in the documented topology).

## Local development

Prerequisites: Go 1.25+, Node.js 20+, npm, Docker and Docker Compose.

```bash
cp .env.example .env       # use local-only values; never production secrets
set -a; source .env; set +a
make compose-up
make backend-run
```

In another terminal:

```bash
make frontend-install
cd frontend && npm run dev
```

Open `http://localhost:5173`. `make backend-test`, `make backend-vet`, `make backend-build`, `make frontend-build`, and `make compose-config` run the focused local checks. PostgreSQL/Redis integration test setup is documented in the [verification report](docs/verification/engineering-verification-report.md).

## Verification and local performance

CI runs Go tests, PostgreSQL/Redis integration regressions, the race detector, vet, build, statement coverage, frontend tests, and the frontend build. The detailed [engineering verification report](docs/verification/engineering-verification-report.md) records test counts, caveats, historical runs, and reproduction details.

Run the isolated k6 harness locally:

```bash
scripts/performance/run-local.sh smoke
scripts/performance/run-local.sh full
```

The full k6 profile (`20261206T081721Z-74174`) ran in an isolated local Docker network on Darwin arm64 (8 logical CPUs, 16 GiB host memory; Docker Engine 29.7.2 / Compose 5.5.0, about 7.65 GiB available to containers) with k6 0.56.0. It completed 696,497 requests/checks with zero failed checks or unexpected responses; 30,416 rate-limit responses were expected HTTP 429s.

| Scenario | Workload | Requests/s | p95 | p99 | Unexpected responses |
|---|---|---:|---:|---:|---:|
| Ramp | 0→50 VUs, 50s | 1,365 | 43.72 ms | 70.68 ms | 0 |
| Sustained | 20 VUs, 60s | 4,586 | 13.40 ms | 22.50 ms | 0 |

These are isolated local measurements, not production capacity. The report preserves the earlier profile; runs are separate observations, not a controlled comparison.

## Deployment identity

Backend `/version` returns only Render's deployed `RENDER_GIT_COMMIT` when available, then falls back to an embedded build-time SHA or `unknown`. Cloudflare Pages emits `/version.json` from `CF_PAGES_COMMIT_SHA`. Verify these provider-built values; a successful deployment hook alone does not identify the artifact. Provider project settings remain external; see the [deployment guide](deployments/README.md).

## Known limitations and future improvements

- Traffic metrics are in-memory and reset on restart; fixed-window limits can admit boundary bursts.
- No persistent metrics backend, distributed tracing exporter, alerting, or frontend end-to-end test suite.
- Intermittent public 503/timeouts have not been attributed; provider logs/account configuration are not available in this repository.
- No production load testing or production-capacity claim. Only low-volume read-only public health/version checks and missing/invalid credential responses have been verified; valid authenticated flows and production write workflows remain untested.
- Future improvements: add persistent metrics/alerting and distributed tracing, expand frontend end-to-end coverage, and investigate intermittent availability when provider evidence is available.

## Technical review

- [Architecture](docs/architecture.md) · [Request flow](docs/request-flow.md) · [API overview](docs/api-overview.md)
- [Security model](docs/security-model.md) · [Configuration](docs/config-reference.md) · [Observability](docs/observability.md)
- [Engineering verification evidence](docs/verification/engineering-verification-report.md)
