# Rollback and Secrets Runbook

## Secrets management
- Store production secrets only in provider secret managers / GitHub Secrets.
- Never place secrets in repo-tracked files.
- Rotate at minimum:
  - `JWT_SECRET` when credentials leak is suspected.
  - Database and Redis credentials after compromise events.

## Backend rollback (Render)
1. Open Render service deploy history.
2. Roll back to last known healthy deploy.
3. Verify low-volume `GET /health` and `GET /readyz`; if available, compare `GET /version` with the selected rollback revision.
4. Do not run `deployments/scripts/smoke_public.sh` against production; it creates persistent tenant/admin/API-key state. Use it only against disposable staging with approved synthetic values.

## Frontend rollback (Cloudflare Pages)
1. Promote the previous successful deployment.
2. Verify the public page and `/version.json`; only test authenticated UI flows with pre-existing, explicitly approved credentials. Do not create public accounts, tenants, or keys for rollback verification.

## Database safety
- Since migrations run on startup, use backward-compatible schema changes for future phases.
- If rollback is blocked by schema drift, deploy a compatibility patch before full rollback.
