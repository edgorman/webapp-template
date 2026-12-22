# 6. Releases and deploys

## Context

`main` deploys to staging on every merge, and production gets releases. What reaches production must be exactly what staging ran.

## Decision

- **Build once, promote by SHA.** Merging to `main` runs `push-commit.yaml`:
  1. Builds and deploys every service to staging. The backend image goes to Artifact Registry as `<service>:<sha>`; the frontend bundle goes to the frontend bucket under `<sha>/` and is deployed to `<app_name>-stag`.
  2. Runs the Playwright smoke test against staging.
  3. Runs release-please, which opens or updates the release pull request.
- **The frontend's npm packages never run beside credentials.** Their updates can merge themselves ([1](0001-repository-and-toolchain.md)), and a package's code runs when it is installed and when it builds.
  - `frontend-build` has no cloud access and hands the bundle to the deploy job as a workflow artifact.
  - The deploy jobs install only `wrangler`, from the repository root. Inside `services/frontend`, npm would install every frontend package too.
  - A hostile package could still change the bundle itself. Before staging only the wait on new releases guards against that ([1](0001-repository-and-toolchain.md)), and security updates skip it. Before production there is also the release pull request, which gives time to hear of a bad package but doesn't show one.
- **Every merge builds everything.** Building only what changed would need a diff base, artifacts copied from commit to commit and a separate release workflow, to save a short rebuild.
- **Infrastructure is applied on the pull request** ([5](0005-ci.md)), except on a repository's first deploy. When no `push-commit.yaml` run has succeeded yet, the run applies root and staging first.
- **release-please cuts releases** from Conventional Commit subjects (types in `AGENTS.md`). It runs with the GitHub PAT, so its pull request triggers the checks.
  - The release pull request plans prod, and `infrastructure / applied` stays pending until an admin comments `/apply` to apply prod's changes ([5](0005-ci.md)). Infrastructure errors surface before the release is tagged.
- **Merging the release pull request releases it.** Its commit goes through the same workflow: it is built, staged and smoke-tested, and then release-please tags it and `promote-release.yaml` is called.
  - Only the commit that changes the release manifest can tag. A run for an earlier commit would otherwise find the merged pull request and promote a commit that isn't built yet.
  - Runs queue (`queue: max`) and none is replaced, so a merge after the release can't drop it. If the release's run fails, re-run its failed jobs; release-please opens no new release until that one is tagged.
- **Promotion** (`promote-release.yaml`), all from the tagged commit:
  1. Adds `release-<tag>` to each image and deploys it to `<service>-prod`.
  2. Fetches the bundle and deploys it to `<app_name>-prod` with prod's `config.json`, and with the `worker-prod` key as its `GCP_INVOKER_KEY` secret ([4](0004-frontend.md)).
- **Rollback** is running Promote Release by hand with an earlier tag, which redeploys that release's images and bundle.
- **Retention.**
  - Artifact Registry keeps the newest 30 versions of each image plus every `release-*` tag, and starts with its cleanup in dry-run.
  - The frontend bucket deletes a SHA folder after 90 days.
  - Both are root variables.

## Consequences

- Production never runs an artifact that staging didn't run first.
- Merging a release takes a staging deploy and smoke test before production changes. Promoting by hand skips both.
- Wire changes stay additive ([2](0002-api-contract.md)), because the frontend deploys after the backend.
- A rollback redeploys artifacts only; infrastructure stays as applied.
- Once retention is trusted, set `cleanup_policy_dry_run = false`.
