# 6. Releases and deploys

## Context

`main` deploys to staging on every merge, and production gets releases. What reaches production must be exactly what staging ran.

## Decision

- **Build once, promote by SHA.**
  - Merging to `main` (`push-commit.yaml`) builds and deploys each changed service. Infrastructure was applied on the pull request ([5](0005-ci.md)); a repository's first push, with no earlier commit to diff against, applies root and staging first. The backend image goes to Artifact Registry as `<service>:<sha>`; the frontend bundle goes to the frontend bucket under `<sha>/` and is deployed to `<app_name>-stag`.
  - The Playwright smoke test then runs against staging.
- **Only what changed is built.** The diff base is the previous commit if its run succeeded, otherwise the last release tag.
  - An unchanged service re-tags (backend) or re-publishes (frontend) the base commit's artifact under the new SHA, so every commit has a full set.
  - With no base at all, everything builds.
- **release-please cuts releases** from Conventional Commit subjects (types in `AGENTS.md`). It runs with the GitHub PAT, so its pull request triggers the checks.
  - The release pull request plans prod, and `infrastructure / applied` stays pending until an admin comments `/apply` to apply prod's changes ([5](0005-ci.md)). Infrastructure errors surface before the release is tagged.
  - Only `push-commit.yaml` opens pull requests (`skip-github-release`), and only `push-release.yaml` tags releases (`skip-github-pull-request`). A tag therefore always comes with a promotion, even when a release pull request merges while an earlier run is still going.
- **A release commit has its own workflow.** `push-release.yaml` runs only for `CHANGELOG.md` and the release manifest:
  - It requires the previous commit's run to have passed, waiting up to 30 minutes for one that is still running. A run that was superseded while pending counts as not passed, and re-running it would redeploy older code over staging.
  - It re-tags that commit's artifacts under the release commit's SHA, and tags the release.
  - It calls `promote-release.yaml`.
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
- Wire changes stay additive ([2](0002-api-contract.md)), because the frontend deploys after the backend.
- A rollback redeploys artifacts only; infrastructure stays as applied.
- Once retention is trusted, set `cleanup_policy_dry_run = false`.
