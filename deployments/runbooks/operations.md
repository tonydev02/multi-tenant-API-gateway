# Operations Runbook

## Health and readiness
- Liveness: `GET /health`
- Dependency readiness: `GET /readyz`
- Treat `readyz != 200` as a backend incident.

## Observability checks
1. Render logs:
   - Verify structured JSON entries include `tenant_id`, `route`, `status`, `latency_ms`, `request_id`.
   - Investigate bursts of `status>=500`.
2. Render metrics:
   - Watch sustained error-rate increases and high latency.
3. Cloudflare Pages deployment logs:
   - Confirm successful builds from main branch/workflow trigger.
4. Neon and Upstash dashboards:
   - Confirm connection stability and no hard-limit throttling.

## Build identity
- Compare `GET /version` with the source revision selected by Render. The backend prefers Render's runtime `RENDER_GIT_COMMIT`, then optional linker metadata, then `unknown`; a successful hook response alone does not prove artifact identity.
- Compare the deployed frontend `/version.json` `commit` with Cloudflare Pages build records. The Pages build's `CF_PAGES_COMMIT_SHA` is authoritative; the separate hook workflow SHA is not.
- If provider logs are unavailable, record the identity as unverified rather than inferring it from GitHub Actions.

## Suggested alert thresholds (free-tier friendly)
- Backend unhealthy (`/health` or `/readyz` fails for 2 consecutive checks / 5 minutes).
- `5xx` responses > 2% for 10 minutes.
- p95 latency > 1500 ms for 10 minutes.

## Incident triage flow
1. Identify affected request(s) from user report or monitor.
2. Find `request_id` in backend logs.
3. Correlate route + tenant + status + latency.
4. Check dependency health (`/readyz`, Neon, Upstash).
5. Mitigate (rollback or env fix), then verify with low-volume, read-only `/health`, `/readyz`, and `/version` checks. Do not run `smoke_public.sh` against production: it creates persistent tenant/admin/API-key data; use only disposable staging.
6. For intermittent 503s/timeouts, capture UTC time, status, `X-Request-ID`, and `CF-Ray` (when present) from a single low-volume GET. Compare `/health`, `/readyz`, and `/version` without repeatedly triggering deployments.
7. Correlate that interval and version with Render startup/shutdown, listener, restart/resource-limit, and health-check logs; compare PostgreSQL/Redis readiness with Neon/Upstash connectivity and limit events; inspect Cloudflare edge-to-origin errors using the `CF-Ray` value.
8. If provider-specific logs/account access are unavailable, leave the cause unresolved. Do not assume cold starts; if a regression is tied to the new deploy, stop further deploy attempts and follow `rollback.md`.
