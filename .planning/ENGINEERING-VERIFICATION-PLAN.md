# Engineering Verification Plan

## Scope and baseline
- Verification branch: `chore/verification-portfolio-readiness`, created from refreshed `origin/main` at `7ef7e4b7b6b708720b5db715b2c39941257c7570`.
- Preserve the original checkout and its untracked `.DS_Store` files; all edits stay in the dedicated worktree.
- Baseline Go 1.26.0 tests, vet, build, race, coverage, Compose syntax, disposable PostgreSQL/Redis readiness, and a temporary-copy frontend build completed. Final tests, vet, build, race, coverage, and four opt-in PostgreSQL/Redis integration regressions passed on Go 1.26.0 and Go 1.25.0; the final isolated full k6 profile completed.

## Work sequence
1. Finish dependency readiness and frontend build without touching existing generated assets; record full Go test/subtest, package coverage, race, and toolchain results.
2. Verify tenant/auth/API-key isolation using two synthetic tenants against disposable PostgreSQL/Redis; inspect proxy cancellation/timeout, request logging/metrics concurrency, and Redis counter TTL failure behavior.
3. Reproduce confirmed defects with focused regression tests before implementing the smallest fixes. Prioritize atomic/recoverable rate-limit expiry and rejecting client-controlled tenant IDs from request telemetry.
4. Add a reproducible local performance harness with a configurable-latency upstream. Keep high-cap throughput/latency scenarios separate from explicit 429 enforcement; use synthetic credentials and never target public services.
5. Review CI for Go 1.25.x compatibility, race/coverage artifacts, and the opt-in performance workflow; inspect provider build semantics, bind Render deployments to the CI-tested commit, and identify Cloudflare Pages builds from provider-generated metadata.
6. After traceability and portfolio changes, rerun the requested verification suite, record the exact final source revision/fingerprint, preserve historical measurements, and update the report.

## Boundaries
- Use disposable local PostgreSQL/Redis and synthetic credentials only; never access `.env`, production data, provider secrets, or existing Docker volumes.
- Public production verification is limited to low-volume GET requests after the authorized release. Do not create public accounts/tenants/keys, run production load tests, or perform intrusive security probes.
- Commit and push the reviewed branch, open a PR to `main`, and merge only after required checks pass and the final diff is reviewed.
- Deploy only through existing hooks after merge. Do not change repository protection, provider settings, paid services, or infrastructure without separate approval.
- Investigate intermittent availability only with available provider/application evidence; do not assume cold starts or change infrastructure speculatively.

## Post-merge Render identity follow-up

- Evidence: PR #6 merged as `9fe368940c2c7135ae78b92f0523ab289ad0b635`. The Render hook workflow completed, and public `/health` plus `/readyz` returned 200, but `/version` returned `{"commit":"unknown"}`. Cloudflare `/version.json` reports the merge SHA. Do not treat the Render hook SHA or workflow success as proof of the backend artifact SHA.
- No functional health/readiness regression or schema change was observed. Stop production credential probes and further deploy attempts until the Render build-identity path is understood and verified.

## Follow-up sequence
1. Verify the official Render Docker-build and reserved-environment-variable semantics; document only claims supported by primary sources. **Complete:** provider docs confirm `RENDER_GIT_COMMIT` identifies the deployed service commit at runtime, but do not establish system-variable propagation into Docker `ARG`.
2. Implement the least-assumption backend identity path that returns the actual Render-selected source commit, retaining an explicit local `unknown` fallback; add focused tests without exposing other environment values. **Complete:** runtime `RENDER_GIT_COMMIT` takes precedence over the embedded value and explicit fallback.
3. Update build/deployment docs and the final source fingerprint; preserve the pre-deployment and first-deployment observations. **Complete:** follow-up fingerprint and both prior deployment observations are recorded in the engineering report.
4. Rerun Go, PostgreSQL/Redis, race, vet/build, coverage, frontend, Compose, and local performance verification. **Complete:** the startup-only identity fix passed the full local suite; the full performance profile was rerun and separately labeled in the report.
5. Open a focused PR from `main`, require green CI, review and merge without bypassing CI; allow the existing Render hook once. Verify `/version` equals the merge commit before safe missing/invalid-credential GETs. If health or readiness regresses, stop and assess rollback. **Complete:** PR #7 merged as `6ac86bec105b6427394c1a6ff2a5686b9152184d`; required CI passed and the public backend and frontend metadata matched that SHA.
