# 22. Artifact stores are created by root, one set for every environment

## Context

Every merge publishes its artifacts ([11](0011-build-once-promote-by-sha.md)), while env Terraform only reaches prod on promotion, so stores created by env Terraform could be missing when the first merge, or the first merge after a store is added, writes to them.

## Decision

- The app's project ([20](0020-one-gcp-project-per-app.md)) has one Artifact Registry `backend` repository and one `<gcp-project-id>-frontend` bucket (bucket names are global, so it is named after the project). Each artifact is written once, by the job that builds and validates it, and every environment deploys from it.
- `infrastructure/root/artifact_stores.tf` creates them, with the CI deploy identity's writer grants on both. Retention ([23](0023-artifact-retention.md)) and its variables live there too, so a change to retention shows in root's plan.
- Root applies before staging on every merge it is affected by, and on a repository's first, so the stores exist before anything publishes into them. The service jobs wait on root's apply having succeeded or skipped.
- The rule: anything every merge writes to belongs in root. Env Terraform keeps what only its own environment's apply, deploy or promotion touches (Cloud Run, Firestore indexes, monitoring).

## Consequences

A merge never depends on prod having been promoted, so the manual prod apply ([15](0015-manual-prod-infrastructure-apply.md)) is left for per-environment resources that aren't stores. Promotion deploys the bytes staging ran from the same store, with nothing to copy.
