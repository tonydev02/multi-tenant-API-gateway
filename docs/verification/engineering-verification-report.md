# Engineering verification and portfolio readiness

**Historical snapshot:** Repository-local verification completed 2026-12-05. The no-push/no-deployment statement below records that snapshot; release integration and subsequent evidence are documented in this addendum and the final release record.

## Release integration addendum (2026-12-06)

### Reviewed source and identity

- Resumed `chore/verification-portfolio-readiness` from `7ef7e4b7b6b708720b5db715b2c39941257c7570`. The original checkout and its untracked files were preserved; verification and release work took place in the dedicated worktree.
- Refreshed remotes immediately before committing: `origin/main` remained at `7ef7e4b7b6b708720b5db715b2c39941257c7570`, equal to the branch base; no upstream commit needed integration.
- Before additional implementation, recomputed the report's original backend/performance fingerprint exactly: `0665213a15de720f2377439c219375f29ce5e4d01bdb52c3e1f6d3b0838f8eeb`. This confirms the originally tested source snapshot matched the report.
- PR #6 pre-follow-up source fingerprint: `1356523640faf5df7aaa566b3ebbc3bda66c6ecfdd57186c766c2cd8954b9b57`. Final follow-up source fingerprint: `5bbbe589d9806b3499c0f0b25476fe451ffbc4494b3fd9948c00294573a1bbb0`. The deterministic command hashes backend Go/modules/Dockerfiles, frontend TS/TSX/MJS/JSON/HTML (excluding `node_modules` and `dist`), performance harness files, the CI/deployment workflows, and Render service descriptor; documentation and result artifacts are not part of the fingerprint.
- Reviewed all inherited changes against this report. Confirmed: untrusted tenant-metric headers are removed before auth; tenant/admin creation is transactional; Redis `INCR` repairs missing TTL; status logging preserves `http.Flusher` via `Unwrap`. Reviewed corresponding regression/integration tests, performance harness and workflows. No live credentials or unrelated production-data changes were found in the reviewed patch.
- Credential audit: removed the public login form's hardcoded sample email/password defaults; no live account association was verified. A local browser check confirmed the email/password fields start blank. `.env.example` and backend config retain synthetic local bootstrap values. `config.Load` rejects bootstrap when `ENVIRONMENT` is staging/production, and the checked-in Render staging blueprint explicitly disables it. Live provider settings were unavailable, so the actual service bootstrap setting remains unverified.

### Build identity changes

- The Dockerfile supports embedding a supplied `RENDER_GIT_COMMIT` build argument in the Go binary. The first Render artifact returned `{"commit":"unknown"}`; local build-argument validation did not prove that Render supplies its reserved system value to Docker `ARG`. The backend now prefers Render's documented runtime `RENDER_GIT_COMMIT`, then the embedded value, then `unknown`, and exposes only that commit value.
- Frontend deployment build writes `dist/version.json` from Cloudflare Pages' build-provided `CF_PAGES_COMMIT_SHA`; local builds without it record `unknown`.
- Go tests verify the endpoint contract and fallback; local Dockerfile builds with a synthetic SHA confirmed linker injection, and a temporary frontend build confirmed static Pages metadata. PR #7's public Render `/version` check returned its exact merge SHA after deployment (details below). No build-hook success is treated as artifact identity.
- The backend deploy hook passes the successful CI source SHA as Render's `ref` (manual dispatch uses the selected workflow SHA). Cloudflare Pages build branch and hook configuration are external to this repository; see [`provider-build-mechanisms.md`](provider-build-mechanisms.md).

### Final local verification

- Go 1.25.0 (`darwin/arm64`): `go test -json -count=1 ./...` — 62 passed, 4 opt-in integration skips, 0 failures (39 top-level tests, 27 subtests; 66 executed test nodes across 22 Go test files). The four PostgreSQL/Redis integration regression tests were then run separately against ephemeral PostgreSQL 16 and Redis 7 containers; all passed.
- `go test -race -count=1 ./...`, `go vet ./...`, and `go build ./...` passed. Statement coverage was 37.3%.
- Frontend `npm test` passed (2 tests); `npm run build` passed in the temporary-copy check and generated the expected metadata, then was rerun after credential cleanup. Local Node was 24.2.0; CI's configured Node 20 build remains the authoritative provider-compatible check. A local browser check confirmed the email/password inputs are blank.
- Root and performance Docker Compose configurations validated with `.env.example` and explicit non-secret placeholders for harness-only values. The existing `.env` was not read or changed.
- Performance smoke profile `20261206T071028Z-64383` completed all seven scenarios: 89,913 total requests, all 89,913 checks passed, and zero unexpected responses.

### New full performance profile

Run `20261206T071256Z-64940`, measured 2026-12-06 with the repository's isolated Docker/k6 harness (Darwin 27 arm64, Docker Engine 29.7.2, Compose 5.5.0, 8 host CPUs, about 7.65 GiB visible memory, k6 0.56.0). Direct/proxy runs used the harness's 10 ms synthetic upstream delay. All nine scenarios reported zero failed checks and zero unexpected responses.

| Scenario | Workload | Requests / rate | p50 | p95 | p99 |
|---|---|---:|---:|---:|---:|
| Direct upstream (2 runs) | 10 VUs × 15s | 12,472–12,555 / 831–836 req/s | 11.61–11.74 ms | 13.29 ms | 16.28–19.24 ms |
| Gateway proxy (2 runs) | 10 VUs × 15s | 12,624–12,697 / 841–846 req/s | 11.59–11.63 ms | 12.93–13.14 ms | 14.74–15.67 ms |
| Authenticated consumer | 10 VUs × 20s | 46,189 / 2,309 req/s | 1.99 ms | 11.54 ms | 39.43 ms |
| Multi-tenant | 20 VUs × 30s | 91,318 / 3,041 req/s | 4.46 ms | 19.58 ms | 33.97 ms |
| Ramp | 0→50 VUs × 50s | 61,221 / 1,224 req/s | 15.02 ms | 45.31 ms | 73.74 ms |
| Sustained | 20 VUs × 60s | 192,434 / 3,207 req/s | 4.17 ms | 17.84 ms | 30.67 ms |
| Rate limit | 1 VU × 15s | 23,347 / 1,556 req/s | 0.51 ms | 0.96 ms | 1.58 ms |

The rate-limit scenario produced 23,337 expected HTTP 429 responses; remaining responses were permitted requests. Sampled gateway container peaks were 346.25% CPU / 39.33 MiB during ramp (21 samples), 137.20% / 40.07 MiB during sustained (25 samples), and 57.65% / 12.59 MiB during rate-limit (7 samples); CPU can exceed 100% across cores. The sustained scenario's maximum observed request duration was 2,586 ms despite a 30.67 ms p99. These are isolated local measurements, not production capacity or a capacity guarantee. Historical run `20261205T161851Z-10161` remains intact in the earlier sections and must not be conflated with these rerun results.
### Follow-up verification after Render identity correction (2026-12-06)

The follow-up branch is based on merged `main` SHA `9fe368940c2c7135ae78b92f0523ab289ad0b635`; its source fingerprint is `5bbbe589d9806b3499c0f0b25476fe451ffbc4494b3fd9948c00294573a1bbb0`. The change resolves backend identity from Render's documented runtime `RENDER_GIT_COMMIT`, then the embedded build value, then `unknown`; no request-path or database behavior changed.

- Go 1.25.0 (`darwin/arm64`): full `go test -json -count=1 ./...` passed 68 test nodes (36 top-level and 32 subtests), with 4 opt-in integration tests skipped and 0 failures, across 23 test files. Four PostgreSQL/Redis regressions passed separately against disposable PostgreSQL 16 and Redis 7.
- `go test -race -count=1 ./...`, `go vet ./...`, and `go build ./...` passed. Statement coverage: 37.6%.
- Frontend `npm ci`, `npm test` (2/2), and `npm run build` passed on Node 24.2.0. A synthetic Cloudflare Pages SHA was verified in generated `dist/version.json`. CI's Node 20 build is recorded in the PR workflow.
- Root and performance Compose configurations validated. Smoke profile `20261206T081514Z-73710` completed all seven scenarios: 92,553 requests/checks, 0 failed checks, 0 unexpected responses.

The follow-up full profile `20261206T081721Z-74174` used the isolated Docker/k6 harness on Darwin 27 arm64 (8 logical CPUs, 16 GiB host memory; Docker Engine 29.7.2, Compose 5.5.0, about 7.65 GiB available to containers, k6 0.56.0). All 696,497 checks passed with 0 unexpected responses; 30,416 HTTP 429s were expected in the rate-limit scenario. Latency values are milliseconds.

| Scenario | Workload | Requests / req/s | p50 | p95 | p99 |
|---|---|---:|---:|---:|---:|
| Direct upstream (2 runs) | 10 VUs × 15s | 12,370–12,376 / 824.4–824.6 | 11.53–11.65 | 13.40–13.84 | 18.28–18.38 |
| Gateway proxy (2 runs) | 10 VUs × 15s | 12,070–12,293 / 804.3–819.0 | 11.94–12.03 | 13.74–14.11 | 16.08–18.73 |
| Authenticated consumer | 10 VUs × 20s | 142,596 / 7,129.5 | 1.17 | 2.48 | 4.28 |
| Multi-tenant | 20 VUs × 30s | 130,879 / 4,360.7 | 3.13 | 14.10 | 23.32 |
| Ramp | 0→50 VUs × 50s | 68,252 / 1,365.1 | 14.38 | 43.72 | 70.68 |
| Sustained | 20 VUs × 60s | 275,240 / 4,586.0 | 3.01 | 13.40 | 22.50 |
| Rate limit | 1 VU × 15s | 30,421 / 2,028.0 | 0.396 | 0.671 | 1.184 |

Sampled gateway-container peaks: ramp 398.09% CPU / 41.66 MiB (23 samples); sustained 185.72% / 39.54 MiB (26); rate-limit 57.16% / 12.59 MiB (8). CPU can exceed 100% across cores. These are sampled peaks, not averages. The earlier full profile `20261206T071256Z-64940` remains above unchanged. These are distinct local observations, not a controlled comparison or production-capacity evidence.

The PR #7 production Dockerfile build was validated with a synthetic SHA; runtime Render identity, Pages metadata, public health/readiness, and missing/invalid credential responses were subsequently verified after merge (see below).



### Provider, protection, and availability findings

- Previous successful GitHub deployment-hook workflows were Render run `24612999069` (workflow source SHA `7ef7e4b7b6b708720b5db715b2c39941257c7570`) and Cloudflare Pages run `24612695740` (workflow source SHA `ca7b8eb4c59f3d55cf73584345efd86e6aba2699`). These identify workflow inputs only, not provider-built artifacts. GitHub has no corresponding deployment records; the old Render action log endpoint returned HTTP 410. Actual previously deployed backend/frontend SHAs are therefore unknown from accessible evidence.
- Branch protection lookup for `main` returned 404 and repository rulesets were empty. Proposed lightweight policy: PR required, zero mandatory approvals, require `Backend Checks` and `Frontend Build`, block force-pushes and branch deletion. No settings were changed.
- No schema/migration changes were added; existing startup migration behavior remains unchanged. Rollback procedures are documented in [`../../deployments/runbooks/rollback.md`](../../deployments/runbooks/rollback.md). No production write or load test was run.
- Intermittent 503s/timeouts remain unexplained. Render/provider logs and account settings were not accessible in this verification environment; no cold-start assumption is made. [`../../deployments/runbooks/operations.md`](../../deployments/runbooks/operations.md) records the low-volume evidence collection and correlation procedure.
- Low-volume public GETs before release first returned HTTP 503 for `/health`, `/readyz`, and `/version`. Subsequent requests returned `/health` 200 at 2026-12-06T07:47:48Z (11.25 s; `server: cloudflare`, `x-render-origin-server: Render`, `cf-cache-status: DYNAMIC`, CF-Ray `a659af468fb6eb9c-NRT`), `/version` 404 at 07:48:16Z, and `/readyz` 200 at 07:48:16Z. This confirms intermittent availability across the edge/origin path but does not identify a cause; the pre-release `/version` route could not identify the old backend artifact. No production writes or load were sent.
- First post-merge deployment: GitHub Render hook run `47625399701` completed, and `/health` plus `/readyz` returned HTTP 200 at 2026-12-06T07:58:41Z, but `/version` returned HTTP 200 with `{"commit":"unknown"}`. The backend artifact SHA therefore remained unverified; the available evidence does not establish why Render's Docker build argument was unset. Cloudflare `/version.json` returned the expected first merge SHA `9fe368940c2c7135ae78b92f0523ab289ad0b635`, and the deployed page rendered with blank login fields. PR #7 resolved the backend identity path; its deployment verification is recorded below. No production credential probes or writes were sent after the unknown response.
### PR #7 post-merge deployment verification (2026-12-06)

PR #7 source head `7cd9d2b552d3349dead388bbc1006e7f19e677cb` merged as `6ac86bec105b6427394c1a6ff2a5686b9152184d`. The final tested code fingerprint remains `5bbbe589d9806b3499c0f0b25476fe451ffbc4494b3fd9948c00294573a1bbb0`; the PR #7 and subsequent release-evidence PR changes did not alter that code fingerprint.

- [PR #7](https://github.com/tonydev02/multi-tenant-API-gateway/pull/7) checks run `47629114964` passed: Backend Checks, Frontend Build, and Cloudflare Pages check. Post-merge main CI run `47629351327` passed; Render hook run `47629472469` completed.
- At 2026-12-06 08:47 UTC, all public GET checks passed through Cloudflare to Render:

| GET | Result | Duration | Request ID | CF-Ray |
|---|---|---:|---|---|
| `/health` | 200 | 0.323 s | `b8d573dfe61e3b759a20933f` | `a65a06239b005af8-NRT` |
| `/readyz` | 200 | 0.511 s | `0c920fb66363fb9153f2d73e` | `a65a0624ad44db13-NRT` |
| `/version` | 200, `{"commit":"6ac86bec105b6427394c1a6ff2a5686b9152184d"}` | 0.342 s | `cc578cc2b3419257b7a4e9b4` | `a65a06280dd7ddfe-NRT` |

- Cloudflare Pages `/version.json` returned the same merge SHA. The public login page loaded with email and password inputs blank.
- Safe missing/invalid credential GETs returned 401: consumer `whoami` reported `missing api key` / `invalid api key`; admin `tenants/current` reported `missing bearer token` / `invalid token`. No valid credentials, accounts, tenants, API keys, production writes, or load tests were used.
- This is a low-volume point-in-time verification, not evidence of continuous availability. The intermittent 503/timeouts remain unexplained because provider logs, account settings, and database/cache dashboards were unavailable.


## 1. Repository and deployment audit

- The isolated branch `chore/verification-portfolio-readiness` was created from refreshed `origin/main` at **`7ef7e4b7b6b708720b5db715b2c39941257c7570`**. The original checkout and its untracked `.DS_Store` files were preserved; work was not built on the previously merged `fix/tenant-refresh-error-diagnostics` branch. PR #5 (`924789a…`) is the latest development fix observed and is merged into `main`.
- GitHub reports `main` as the default branch. Its branch metadata has `protected=false`; the repository rulesets endpoint, including parent rulesets, returned an empty list. No repository settings were changed. Required CI checks therefore are not enforced by visible branch protection.
- Repository workflows configure deployment hooks from `main`. GitHub exposed no deployment records proving the running artifact. The last successful frontend hook workflow was triggered from short SHA `ca7b8eb`; this does **not** identify the Pages artifact actually deployed. The backend hook workflow can report success while its hook step is skipped when the secret is unavailable. **Deployed API and Pages commit SHAs remain unknown.** The static bundle fingerprint is not a Git SHA.
- The documented topology is a Render API, Neon PostgreSQL, Upstash Redis, and Cloudflare Pages frontend. Public responses included Cloudflare headers, but provider-account metadata and the live database/Redis identities were not available without credentials. Public provider status pages showed general Render operation and Cloudflare Pages operation; those are not per-service health evidence.
- The public smoke script was inspected but not run: it uses default credentials, creates persistent tenant/admin/key state, and can issue up to 120 requests. No UAT checklist was changed; authenticated public UAT remains pending.

### Public, read-only observations

Earlier probes returned HTTP 503 from `/health` and `/readyz`; later probes returned 200. No response body or origin trace was retained for those 503s. In a later low-volume sample around 2026-12-05 15:50 UTC:

| Request | Observation |
|---|---|
| Frontend `/` | HTTP 200 |
| Backend `/health` | curl timed out after 15.004 s; HTTP 000, zero bytes |
| Backend `/readyz` | HTTP 200 after 13.711 s |
| `GET /api/consumer/whoami` without API key | HTTP 401 in 0.173 s |
| `GET /api/admin/tenants/current` without JWT | HTTP 401 in 0.354 s |

The mixed observations do not establish a cause. Plausible layers include edge-to-origin connectivity, a gateway process/listener or deployment transition, and dependency readiness. The application’s `/readyz` checks PostgreSQL and Redis; the local fault test confirmed `/health` remains 200 while `/readyz` returns 503 when Redis is unavailable. Provider status pages and a later `/readyz` 200 do not prove the state of a particular origin instance. **Cold starts are not established as the cause.** No valid public credentials were used, so authenticated frontend-to-backend behavior remains unverified.

## 2. Tested revision, environment, and reproduction

The tests ran on the isolated branch above, with uncommitted changes based on the exact base SHA. No commit was created before review. The SHA-256 fingerprint of the sorted per-file hash manifest for backend Go sources/tests and module files, performance harness inputs, Dockerfiles, and CI/performance workflows is:

`0665213a15de720f2377439c219375f29ce5e4d01bdb52c3e1f6d3b0838f8eeb`

This is a source-input fingerprint, **not** a Git commit. It identifies the original 2026-12-05 source snapshot, excludes planning/report files and generated results, and must not be conflated with the release fingerprint in the addendum. The historical final k6 run ID is `20261205T161851Z-10161`.

- Host: Darwin 27.0.0, arm64; Docker Engine 29.7.2, Compose 5.5.0; Docker Desktop reported 8 CPUs and 8,215,117,824 bytes of memory (~7.65 GiB).
- Backend toolchains: Go 1.26.0 and CI-compatible Go 1.25.0 (`GOTOOLCHAIN=go1.25.0`). Performance images built with `golang:1.25.0-alpine`; k6 image `grafana/k6:0.56.0` (reported k6 v0.56.0).
- Performance dependencies: PostgreSQL 16 Alpine and Redis 7 Alpine, private Compose network, DB/Redis data on tmpfs, no named volumes. Only loopback gateway ports were published for readiness/account setup; k6 traffic stayed inside the Compose network. Synthetic credentials were created per run. The harness does not read `.env` or join the application's Compose project.
- Backend result artifacts: [`backend-results/go1.26.0-3qJSsI/`](backend-results/go1.26.0-3qJSsI/) and [`backend-results/go1.25.0-BxaAQq/`](backend-results/go1.25.0-BxaAQq/). Each retains sanitized `go test -json`, test-count summary, coverage profile/package/function output, integration output, and verification log.
- Performance scripts and results: [`scripts/performance/README.md`](../../scripts/performance/README.md) and [`performance-results/`](performance-results/). Re-run the load scenarios with `scripts/performance/run-local.sh smoke|full`. The manually triggered workflow is `.github/workflows/performance.yml`.

The four opt-in PostgreSQL/Redis tests require `GATEWAY_TEST_DATABASE_URL` and `GATEWAY_TEST_REDIS_ADDR`. Their service images, health checks, synthetic credentials, and exact test selector are in `.github/workflows/ci.yml`; local disposable services can use the same images and environment variables. Without these variables the four integration tests skip in the general suite, and were run separately against disposable local PostgreSQL/Redis.

## 3. Backend baseline and final verification (historical 2026-12-05 snapshot)

| Measurement | Baseline at `origin/main` | Final snapshot (2026-12-05) |
|---|---:|---:|
| Go test files | 14 | 21 |
| Top-level `Test` functions | 28 | 38 |
| Executed subtests | 26 | 25 |
| Executed test nodes | 54 | 63 |
| Passed / failed / skipped | 54 / 0 / 0 | 59 / 0 / 4 |
| Statement coverage | 37.0% | 36.9% |

The final Go JSON run counted 38 top-level tests plus 25 subtests. Four opt-in integration tests skipped in the general suite because service environment variables were absent; all four passed in the explicit integration run. No package was excluded from coverage. Coverage is evidence, not a target; the small overall change does not imply broad coverage.

| Package | Baseline | Final |
|---|---:|---:|
| `internal/auth` | 24.8% | 22.3% |
| `internal/http` | 44.9% | 47.7% |
| `internal/metrics` | 100.0% | 100.0% |
| `internal/proxy` | 78.7% | 76.9% |
| `internal/ratelimit` | 39.6% | 35.4% |
| `cmd/server`, `internal/config`, `internal/db`, `internal/tenant` | 0.0% each | 0.0% each |

For the historical 2026-12-05 source snapshot, Go 1.26.0 and CI-compatible Go 1.25.0 both passed `go test -count=1 ./...` (captured with `-json` for counts), `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, and coverage; `go tool cover -func` reported 36.9% total coverage on both. Compose configuration and local dependency readiness passed. A frontend `npm run build` passed in a temporary copy before backend-only changes. At that point `frontend/package.json` had no test script and no frontend source was changed; release integration added frontend tests and build metadata, documented in the 2026-12-06 addendum.

## 4. Security and tenant-isolation verification

**Verified implementation and tests:**

- Tenant identity comes from validated JWT/API-key records and request context, not a client tenant ID. A two-tenant local PostgreSQL/Redis exercise verified API-key listing and revocation boundaries; cross-tenant revocation was denied and the other tenant’s key remained usable. Missing, invalid, and revoked API keys and missing/invalid JWTs were rejected. Existing JWT tests cover expired-token rejection.
- Added PostgreSQL integration coverage for `TestPostgresAPIKeysRemainTenantScoped` and `TestRegisterTenantRollsBackWhenAdminEmailAlreadyExists`; both ran against disposable PostgreSQL. The latter verifies rollback of the newly created tenant when the admin email conflicts.
- Added unit and real-Redis coverage for tenant-scoped rate-limit counters (`TestAllowCountersAreTenantScoped`, `TestRedisStoreCountersRemainTenantScoped`). Keys include tenant, normalized route, and fixed-window start.
- Reproduced and fixed an unauthenticated metrics-spoofing issue: an inbound `X-Gateway-Tenant-ID` could attribute rejected traffic to another tenant. Request-ID middleware now deletes the client-supplied internal header before authentication; auth middleware can then set the trusted value. `TestUnauthenticatedRequestCannotSpoofTenantMetrics` protects this boundary.
- Proxy tests cover per-tenant upstream resolution, removal of untrusted tenant/upstream routing hints, and non-forwarding of internal headers.

These tests use isolated synthetic tenants. They do not establish isolation against managed Neon/Upstash or the public deployment; no intrusive public testing was performed.

## 5. Reliability and concurrency findings

- **Redis expiry partial failure (fixed):** the previous `INCR`, followed by `EXPIRE` only for count 1, could leave a permanent counter if expiry failed; later increments skipped expiry. `RedisStore.Increment` now uses one Lua call to increment, inspect PTTL, and set/repair expiry when missing. `TestRedisStoreRepairsExpiryAfterPermissionFailure` creates a restricted ACL user, confirms the counter remains without TTL when `PEXPIRE` is denied, then restores permission and verifies the next increment repairs TTL. This ran against real disposable Redis.
- **Tenant registration rollback (fixed):** creating the tenant and admin in separate operations could leave an orphan tenant after duplicate-email failure. `CreateTenantWithAdmin` now wraps both inserts in a PostgreSQL transaction; the integration regression confirms rollback.
- **Streaming flush (fixed):** the logging `statusRecorder` did not unwrap the underlying `ResponseWriter`, so `http.NewResponseController` could not flush proxied streaming data. `Unwrap` and a streaming regression test restore flush behavior.
- **Request metrics concurrency/cancellation:** a race test records 32,000 metrics updates across two tenants using 16 workers; the full race suite passed. Proxy cancellation propagates through the request context and is covered by a targeted test.
- **Readiness and cleanup:** `/health` is liveness-only; `/readyz` checks PostgreSQL then Redis with bounded ping contexts. Local Redis outage behavior matched those semantics. Server shutdown uses a five-second context; DB and Redis clients are closed on exit. `http.Server` configures `ReadHeaderTimeout` (5s) but not read, write, or idle timeouts; streaming-safe connection limits remain an operational consideration.

## 6. Performance methodology and measurements (historical 2026-12-05 profile)

For the original verification snapshot, the controlled upstream used `UPSTREAM_DELAY=10ms`. Direct and gateway-proxy modes hit the same upstream; consumer and two-tenant modes exercised authenticated gateway requests; the ramp peaked at 50 VUs; sustained traffic ran 20 VUs for 60 seconds. The primary gateway's limit was 1,000,000 requests/minute, and no throughput scenario recorded a 429. A second gateway on Redis DB 1 used a five-request/minute limit for the separate enforcement scenario. k6 recorded request rate, p50/p95/p99, checks, unexpected responses, and expected 429s. That historical profile completed with zero unexpected responses and zero failed checks in all nine runs.

Historical final run `20261205T161851Z-10161` (all latency values in milliseconds):

| Scenario | Load | Requests / req/s | p50 | p95 | p99 | Unexpected | Expected 429 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Direct upstream (two 15s runs) | 10 VUs | 11,610–11,747 / 774–783 | 12.27–12.33 | 15.03–15.31 | 17.00–18.49 | 0 | 0 |
| Gateway proxy (two 15s runs) | 10 VUs | 11,955–11,992 / 796–799 | 12.13–12.14 | 14.31–14.54 | 17.99–19.15 | 0 | 0 |
| Authenticated consumer | 10 VUs, 20s | 95,764 / 4,788 | 1.63 | 4.20 | 8.65 | 0 | 0 |
| Two tenants | 20 VUs, 30s | 104,940 / 3,497 | 4.07 | 16.87 | 27.53 | 0 | 0 |
| Ramp | 0→50 VUs, 50s | 68,572 / 1,371 | 14.99 | 41.69 | 62.54 | 0 | 0 |
| Sustained | 20 VUs, 60s | 224,589 / 3,743 | 3.84 | 15.69 | 25.64 | 0 | 0 |
| Rate-limit enforcement | 1 VU, 15s | 25,851 / 1,723 | 0.468 | 0.851 | 1.340 | 0 | 25,841 |

The rate-limit run returned 10 HTTP 200s and 25,841 expected HTTP 429s. Its 15-second duration can overlap a fixed-window boundary; the run did not record window timestamps, so the exact per-window allowance is not inferred. Latency percentiles for this scenario combine the 200/429 response mix.

Direct and proxy measurements are end-to-end observations with different paths. Proxy requests additionally use API-key authentication, PostgreSQL, Redis, and reverse proxying; the observed difference is not an isolated Go handler-overhead measurement. No production capacity or language-performance claim follows from these numbers.

`docker stats --no-stream` sampled the gateway container approximately every two seconds. In the historical run, peak samples were: ramp 340.02% CPU / 41.33 MiB (21 samples), sustained 155.56% / 39.00 MiB (26), and the limited gateway 59.41% / 13.12 MiB (7). CPU percentages can exceed 100% across cores. These are sampled peaks, not averages or profiles; PostgreSQL/Redis/upstream resource use was not profiled.

**Historical harness investigation:** an earlier host-native gateway run routed k6 through `host.docker.internal`; at 50 VUs it recorded 8,487 unexpected responses among 41,062 requests, with connection-refused errors to the published host port. That run is excluded from all measurements; the old runner did not retain its service logs, so the refusal's root cause is unknown. The harness now puts k6, gateway, upstream, PostgreSQL, and Redis on one private Compose network and retains failure logs. A later successful historical run initially sampled the wrong gateway for rate-limit CPU; the sampler was corrected to observe `gateway-limited`. The original report's resource and CV claims used only run `20261205T161851Z-10161`; release rerun measurements are in the addendum.

## 7. Deployment verification and 503 assessment (historical 2026-12-05 audit)

In the 2026-12-05 audit, only low-volume GETs were sent publicly. No public writes, valid-credential login attempts, load tests, security probes, or deployment actions occurred. The public smoke script remained unsuitable for safe verification because it creates persistent state. No UAT checklist was marked complete at that time; post-merge release checks are a separate step.

The 2026-12-05 observations of 503s and timeouts could arise at the edge/origin path, gateway process, or dependency readiness; the responses could not distinguish those layers. Root cause and previously deployed commit remained unknown. The pre-release report proposed build SHA metadata; release integration has since added the backend `/version` endpoint and frontend `/version.json` described above. No provider dashboard or historical artifact records are available in this environment.

## 8. CI/CD review (historical 2026-12-05 state)

At the historical review point, `.github/workflows/ci.yml` provided disposable PostgreSQL/Redis services and ran four focused integration regressions, backend tests, race detector, vet, build, coverage, and a 30-day coverage artifact; `.github/workflows/performance.yml` was manual (`smoke` or `full`) and kept load testing out of PR CI. GitHub Actions had not yet run for that snapshot. Release integration subsequently adds frontend tests and updates the Render hook to pass the tested SHA; see the addendum. The `main` branch still has no visible protection/rulesets; requiring checks is an unapplied repository-settings proposal.

## 9. Known limitations and next steps

- Actual provider-built/deployed SHAs, Cloudflare Pages project settings, provider account/resource logs, production dependency health, and the cause of intermittent 503/timeout observations were not available in this pre-release audit.
- Frontend unit/build-metadata tests and production bundle generation passed locally; the authenticated end-to-end user flow against a deployed backend was not exercised in this pre-release audit.
- Traffic metrics are in-process and reset on restart. Rate limiting uses fixed windows and can admit boundary bursts. No managed-database/cache integration or production load test was performed.
- Only `ReadHeaderTimeout` is configured at the HTTP server layer; any broader timeout policy must preserve streaming and cancellation semantics.
- Remaining actions: verify actual provider build SHAs after deployment; investigate 503s using provider origin/dependency logs and request identifiers; consider durable storage for traffic metrics. Applying the proposed main-branch rules requires separate approval.

## 10. Files changed and retained evidence

- Backend fixes: `backend/internal/auth/store_postgres.go`; `backend/internal/http/tenant_handlers.go`, `router.go`, `middleware_request_id.go`, `middleware_logging.go`; `backend/internal/ratelimit/redis_store.go`; build identity in `backend/cmd/server/main.go`, `build_version.go`, `build_version_test.go`, `backend/internal/http/version.go`.
- Backend regressions/integration tests: `backend/internal/auth/apikey_postgres_integration_test.go`; `backend/internal/http/router_tenant_metrics_test.go`, `tenant_registration_integration_test.go`, `middleware_logging_stream_test.go`, `middleware_proxy_authz_test.go`, `version_test.go`; `backend/internal/metrics/service_test.go`; `backend/internal/proxy/handler_test.go`, `service_test.go`, `cancellation_test.go`; `backend/internal/ratelimit/redis_store_test.go`, `redis_store_integration_test.go`, `service_test.go`.
- Frontend/deployment identity and credential hygiene: `frontend/scripts/build-version.mjs`, its test, `frontend/src/features/auth/AuthShell.tsx`, `frontend/package.json`; `backend/Dockerfile`; `.github/workflows/deploy-backend-render.yml`; deployment and observability docs.
- Verification/CI: `backend/Dockerfile.performance`; `.github/workflows/ci.yml`, `.github/workflows/performance.yml`, `.github/workflows/deploy-frontend-cloudflare.yml`; `scripts/performance/`; README and planning documents.
- Sanitized Go logs/coverage artifacts and timestamped k6 JSON/log/CSV outputs are retained under `docs/verification/`. No new Go dependency, database migration, provider setting, production write, or production resource change was made. The original checkout's `.env` and unrelated untracked files were preserved.

## 11. CV-ready engineering achievements

These statements are supported by the final implementation fingerprint and the local verification recorded above. Performance figures are from isolated local Docker runs, not production.

**English**

- Hardened multi-tenant gateway behavior by preventing spoofed tenant-metric attribution, making tenant/admin registration transactional, repairing Redis rate-limit TTL loss, and preserving streaming flush semantics; added regression and PostgreSQL/Redis integration coverage.
- Verified the Go 1.25.0 backend with 68 passing test nodes (36 top-level tests and 32 subtests), 4 opt-in integration skips, and 0 failures; separately passed four PostgreSQL/Redis integration regressions, race detection, `go vet`, and build. Statement coverage: 37.6%.
- Added backend commit identity resolution using Render's runtime commit, then embedded build SHA or `unknown`; added Cloudflare Pages-generated `/version.json`. Verified synthetic backend Docker linker injection and frontend metadata generation locally; live identity remains a post-deployment check.
- In isolated local Docker/k6 run `20261206T081721Z-74174`, measured 20 VUs for 60 seconds at 4,586 req/s (p95 13.40 ms, p99 22.50 ms) and a 0→50 VU ramp at 1,365 req/s (p95 43.72 ms, p99 70.68 ms), with zero unexpected responses. Not a production-capacity claim.

**日本語**

- テナント指標ヘッダーの偽装防止、テナント／管理者登録のトランザクション化、Redis レート制限カウンターの TTL 復旧、ストリーミング時の flush 保持を実装し、回帰テストと PostgreSQL／Redis 統合テストを追加。
- Go 1.25.0 バックエンドで 68 テストノード（トップレベル 36 件、サブテスト 32 件）が成功し、オプトイン統合テスト 4 件をスキップ、失敗 0 件を確認。PostgreSQL／Redis 統合回帰テスト 4 件、race detector、`go vet`、ビルドも成功。ステートメントカバレッジは 37.6%。
- Render の実行時コミット SHA を優先し、埋め込みビルド SHA、未指定時の `unknown` の順で解決するバックエンド識別機能と、Cloudflare Pages の `/version.json` を追加。合成 SHA による Docker linker 注入とフロントエンド metadata 生成をローカルで検証。実デプロイの識別は別途確認。
- 隔離されたローカル Docker／k6 試験 `20261206T081721Z-74174` で、20 VU・60 秒において 4,586 req/s（p95 13.40 ms、p99 22.50 ms）、0→50 VU のランプで 1,365 req/s（p95 43.72 ms、p99 70.68 ms）を計測。予期しない応答は 0 件。本番処理能力を示す結果ではない。
