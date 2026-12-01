# 25. One list of services drives Terraform and CI

## Context

A second Cloud Run service meant editing the matrix in three workflows, a `changed` output, a publish marker, `cloud_run.tf`, about 500 lines of `monitoring.tf` and a registry cleanup policy, and missing one deployed it half-way. The template is meant to grow to many services.

## Decision

- `infrastructure/env/services.auto.tfvars.json` lists every Cloud Run service, keyed by the binary under `services/backend/cmd/` that is its image, with `public` (anyone may invoke it), `max_instances` and `firestore` (its runtime identity may use this environment's database). The `services` variable in `infrastructure/env/variables.tf` types and documents it.
- Terraform loads it automatically in `infrastructure/env`, which creates per service: `<name>-<environment>` on Cloud Run, its own runtime service account, the public invoker if `public`, the Firestore grant if `firestore`, and its monitoring (an uptime check and its alert if `public`, the request-count and latency alerts and a dashboard always). `infrastructure/root` reads it for one registry cleanup policy per image, and the `deploy-root` markers list it.
- The workflows read it with `jq` for their matrices: `push-commit.yaml` and `push-release.yaml` (every image plus the frontend) and `promote-release.yaml`, which reads the file at the release's commit, so a rollback deploys that release's services.
- Every image is built from the one Dockerfile with `CMD=<name>`, and all of them share `services/backend:publish`: the binaries share a Go module, so a change to it rebuilds all of them, and an unaffected merge re-tags each. A service new to the list has no image to re-tag and builds.
- Every service serves `/health` with the debug contract ([4](0004-debug-endpoint-contract.md)).

## Consequences

Adding a service is a folder under `cmd/` and a line in the list. Scheduled jobs and asynchronous workers are not modelled yet; the first one adds its kind to the list and its resources beside these. The frontend's `config.json` names one backend, `backend`.
