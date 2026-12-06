# STATE

## Current status (2026-03-19)
- Phase 01 scaffold is implemented for backend, frontend, and local infra config.
- Backend verification (`go test`, `go vet`, `go build`) is passing.
- Frontend verification (`npm run build`) is passing.
- Docker Compose configuration and runtime startup verification are passing.
- Phase 02 implementation is in place for backend auth/tenancy and frontend login shell.
- Phase 03 tenant-aware Redis-backed rate limiting is implemented and verified.
- Phase 04 tenant-safe proxying and structured request logging are implemented and verified.
- Phase 05 admin dashboard, tenant/key management, and tenant-scoped traffic visibility are implemented and verified.
- Phase 06 repository implementation is complete:
  - backend Dockerization,
  - readiness endpoint (`/readyz`),
  - deployment templates and runbooks,
  - CI + deployment trigger workflows.

## Maintenance updates (2026-03-25)
- Route normalization used by request logging and tenant-aware rate limiting now also normalizes UUID and ULID path segments (in addition to numeric IDs) to `:id`.
- Added table-driven tests for normalized route behavior to protect key cardinality assumptions.
- Added interview-focused documentation set in `/docs`: request flow, configuration reference, security model, and observability guide.

## Maintenance updates (2026-04-19)
- Added a one-time retry for transient database read errors on refresh-critical tenant/admin read endpoints (`GET /api/admin/tenants/current`, `GET /api/admin/api-keys`, and consumer `GET /api/consumer/whoami`) to reduce intermittent `500` responses during refresh bursts after login.
- Added table-driven tests for transient retry classification behavior.

## Engineering verification (2026-12-05)
- Verification is isolated in `chore/verification-portfolio-readiness`, based on refreshed `origin/main` SHA `7ef7e4b7b6b708720b5db715b2c39941257c7570`; the prior checkout, untracked files, existing environment files, and named Docker volumes are preserved.
- Baseline Go 1.26.0 tests, vet, build, race, coverage, disposable dependency readiness, Compose validation, and a temporary-copy frontend production build passed.
- Focused local Postgres/Redis integration checks verified two-tenant API-key isolation, tenant-registration rollback, and Redis rate-counter expiry recovery after a simulated ACL failure.
- Final Go 1.26.0 and Go 1.25.0 tests, vet, build, race, and coverage passed: 21 test files, 38 top-level tests, 25 subtests, 59 passed, 4 opt-in skips, 0 failures; all four disposable PostgreSQL/Redis integration regressions passed separately. Statement coverage: 36.9%.
- Final isolated k6 profile `20261205T161851Z-10161` completed with zero unexpected responses/check failures in all nine scenarios. Public probes observed intermittent timeout/503 behavior; no cause or deployed commit SHA is established. Public UAT remains pending. No public writes, public load, deployment, push, merge, or commit performed.

## Release integration (2026-12-06; pre-PR snapshot)
- Rechecked the original verification fingerprint (`0665213a15de720f2377439c219375f29ce5e4d01bdb52c3e1f6d3b0838f8eeb`) before adding release traceability; final source fingerprint is recorded in `docs/verification/engineering-verification-report.md`.
- Added backend `/version` from the Render build commit and frontend `/version.json` from the Cloudflare Pages build commit. Local tests/builds verified the endpoint contract and both injection paths.
- Removed hardcoded example login credentials from the public frontend form. The backend's synthetic local bootstrap defaults remain development-only; live Render settings are external and not verified here.
- Go 1.25.0 suite: 62 pass, 4 opt-in skips, 0 failures; separate PostgreSQL/Redis regressions 4/4 pass; race, vet, build pass; coverage 37.3%. Frontend tests 2/2 and build pass.
- New isolated local k6 full profile and smoke profile are documented with run IDs, workloads, metrics, environment, and limitations in the verification report. No schema change or production write/load was made.
- This is a pre-PR planning snapshot. PR CI, merge, provider deployment, and post-deploy public checks are not represented by these local results.

## Post-merge release observation (2026-12-06)
- PR #6 merged to `main` as `9fe368940c2c7135ae78b92f0523ab289ad0b635`. Post-merge CI run `47625296913` passed; the Cloudflare hook run `47625296905` and Render hook run `47625399701` completed successfully.
- Cloudflare `/version.json` reports the merge SHA, and the public frontend rendered with blank login fields. Render `/health` and `/readyz` returned 200, but `/version` returned `{"commit":"unknown"}`; the backend artifact SHA is not verified. No post-detection credential probes or further deploys were made.
- Low-volume pre-release probes first returned 503 for `/health`, `/readyz`, and `/version`; later `/health` and `/readyz` returned 200, while the old `/version` route returned 404. Provider logs/settings remain unavailable; no cause is established.
- Follow-up research and work plan are in `.planning/ENGINEERING-VERIFICATION-PLAN.md`; branch `fix/release-build-identity` starts at the merged `main`.

## Render identity follow-up (2026-12-06; pre-PR)
- `fix/release-build-identity` is based on merged `main` SHA `9fe368940c2c7135ae78b92f0523ab289ad0b635`. Runtime resolution now prefers Render's `RENDER_GIT_COMMIT`, then the embedded SHA, then `unknown`; the Dockerfile build-argument path was independently verified using a synthetic SHA.
- Follow-up source fingerprint: `5bbbe589d9806b3499c0f0b25476fe451ffbc4494b3fd9948c00294573a1bbb0`. Go 1.25.0: 68 passing test nodes, 4 opt-in skips, 0 failures; separate PG/Redis integrations 4/4, race/vet/build passed, coverage 37.6%. Frontend tests 2/2/build, Compose, local smoke, and full performance profile passed. Details and artifacts are in the engineering verification report.
- The first Render deployment still returned `{"commit":"unknown"}`. No further production checks, credential probes, writes, loads, or deployment triggers were made after that result. Follow-up PR, CI, merge, single existing-hook deployment, and exact public version verification remain pending.



## Assumptions
- MVP prioritizes architecture clarity over feature depth.
- Provider-native observability is sufficient for phase 06 (OpenTelemetry deferred).
- Initial internet launch uses provider-generated domains before custom domains.
- Free-tier provider terms may change; deployment docs should be revalidated at rollout time.

## Open decisions
- Whether to keep deploy-hook based frontend automation or move to direct artifact uploads via Cloudflare API.
- When to introduce persistent analytics storage beyond in-process counters.

## Known blockers
- Provider dashboard/build settings and provider logs are not accessible from this environment; use the public version endpoints after deployment to establish artifact identity and request provider access to investigate 503s.
- `main` has no branch protection or repository rulesets. Apply the proposed lightweight rules only after separate approval.

## Next actions (release checklist at this snapshot)
1. Commit and push the reviewed branch; open a PR to `main`.
2. Require `Backend Checks` and `Frontend Build` to pass; review the final PR diff and merge without bypassing CI.
3. Allow the existing deployment workflows to run, then verify frontend `/version.json` and backend `/health`, `/readyz`, `/version` plus safe missing/invalid-credential GETs.
4. If a regression appears, stop further deploy attempts and assess rollback using the deployment runbook.
5. Correlate intermittent 503s/timeouts with Render, Cloudflare, PostgreSQL, and Redis evidence when provider logs become available; do not assume cold starts.
