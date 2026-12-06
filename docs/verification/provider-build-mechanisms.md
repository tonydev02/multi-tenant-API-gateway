# Provider build commit identification

## Findings

### Render Docker service

The repository declares a Docker web service in `deployments/render/render.yaml` with `dockerContext: ./backend`, `dockerfilePath: ./backend/Dockerfile`, and `autoDeploy: false`. The Dockerfile builds the Go executable in its `builder` stage, but does not currently pass or embed a source revision. These files describe the checked-in Blueprint and Docker build, not the live Render service's linked repository/branch or all dashboard settings.

Render documents `RENDER_GIT_COMMIT` as the commit SHA for the service or deploy; it is available at both build time and runtime. For Docker services, Render makes configured environment variables available during image builds as Docker build arguments as well as runtime environment variables. Thus a Dockerfile can declare `ARG RENDER_GIT_COMMIT` in the stage that compiles the application, then pass its value to the compiler/linker to embed it. Use the Render-provided value for the actual Render deploy rather than assuming an Actions run's SHA is the source used by that deploy. Do not bake secrets into an image through build arguments. [Render environment variables](https://render.com/docs/environment-variables) · [Render Docker builds and environment-variable translation](https://render.com/docs/docker)

A Render deploy hook POST by itself triggers a deploy; it does not specify a commit. Render's documented hook mechanism supports selecting a specific repository commit by adding `ref=<commit SHA>` to the hook URL. Without that parameter, the deploy follows the service's configured linked-branch/latest-commit behavior (subject to its service settings). [Render deploy hooks](https://render.com/docs/deploy-hooks) · [Render deploys, including specific commits](https://render.com/docs/deploys)

### Cloudflare Pages

The repository workflow `.github/workflows/deploy-frontend-cloudflare.yml` POSTs the secret `CLOUDFLARE_PAGES_DEPLOY_HOOK_URL`; it sends no commit SHA or build inputs. Cloudflare documents a deploy hook as triggering a new build, with its target **Branch to build** configured when creating the hook. Therefore, the POST alone does not establish which source revision was built. The linked Pages project's repository, build command/output directory, hook branch and other settings are external to this repository and were not verified here. [Cloudflare Pages Deploy Hooks](https://developers.cloudflare.com/pages/configuration/deploy-hooks/) · [Cloudflare Pages build configuration](https://developers.cloudflare.com/pages/configuration/build-configuration/)

Cloudflare injects `CF_PAGES_COMMIT_SHA` (current commit SHA), `CF_PAGES_BRANCH` (deployment branch), and `CF_PAGES` during the Pages build. A build command can consume `CF_PAGES_COMMIT_SHA` to generate static metadata into the configured output directory; the app can then display/read that generated metadata at runtime. This identifies the revision Pages actually built, rather than a separate workflow's trigger SHA. [Cloudflare Pages build environment variables](https://developers.cloudflare.com/pages/configuration/build-configuration/#environment-variables)

## What a GitHub Actions SHA does—and does not—prove

The Render workflow `.github/workflows/deploy-backend-render.yml` filters successful CI runs on `main` and now includes the triggering run's `github.event.workflow_run.head_sha` as Render's documented `ref` parameter; manual dispatch uses the selected workflow revision (`github.sha`). This asks Render to build the tested/selected source, but the deployed artifact is verified by the backend's provider-injected `RENDER_GIT_COMMIT` at `/version`, not inferred from the hook response or workflow run. For `workflow_run`, GitHub exposes `head_sha` and `head_branch`; its event `GITHUB_SHA` is the last commit on the default branch. Cloudflare's hook still uses its configured branch and does not accept a commit ref in this workflow.

The Render hook is now bound to the intended CI/dispatch source using `ref`; check the runtime `/version` response to confirm the provider-built artifact. Pages deploy hooks have a configured branch rather than a commit parameter; for authoritative deployed-build identity, use `CF_PAGES_COMMIT_SHA` from inside the Pages build and publish it in generated static metadata. [GitHub `workflow_run` event](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run)

## Scope and caveats

This note verifies repository configuration and published provider documentation only. It does not verify Render dashboard state, Cloudflare Pages project settings, hook targets, account-level configuration, or any actual deployment/build record. The `CF_PAGES_*` variables are available to Pages builds only; they are not automatically present in the separate GitHub workflow that merely calls a deploy hook.
