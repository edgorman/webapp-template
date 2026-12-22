# 7. Infrastructure

## Context

Each app needs a staging and a production environment on GCP, plus a frontend on Cloudflare, with no credentials stored in GitHub.

## Decision

- **One GCP project per app.** It holds both environments. Each environment's resources carry its name (`backend-stag`, `backend-prod`).
  - The project is created by hand and imported.
  - The cost: an environment is isolated by IAM conditions and names, not by a project boundary.
- **`infrastructure/root`** holds what exists once, or what must outlive an environment:
  - the APIs and the state bucket;
  - Artifact Registry and the frontend bucket;
  - the Firestore databases;
  - Workload Identity Federation, Secret Manager and the Actions variables;
  - the Cloudflare Workers and their domains. An environment without a hostname is served at its `workers.dev` address.
- **`infrastructure/env`** is applied once per environment (`config/stag`, `config/prod`). It holds each service's runtime account, Cloud Run service, Firestore indexes (from the generated `firestore_indexes.auto.tfvars.json`, [2](0002-api-contract.md)) and monitoring.
- **One Firestore database per environment, named after it** (`stag`, `prod`). None is `(default)`, so nothing reaches a database by accident.
  - Each database has `prevent_destroy`, delete protection and point-in-time recovery.
  - Prod's is created first, because only a project's first database gets the free tier.
  - A runtime account gets `datastore.user` conditioned on its own environment's database.
  - The backend requires `FIRESTORE_DATABASE`, and it has no default.
- **`env/services.auto.tfvars.json` lists the Cloud Run services:** `max_instances` and `firestore` for each. The same list drives the Cloud Run services, the IAM, the monitoring, root's registry cleanup policies and the CI matrices.
  - Terraform creates each service with a placeholder image and then ignores the image; CI deploys the real one.
- **Cloud Run is private.** Only `worker-<env>`, the account the Worker signs as, holds `run.invoker` on each service ([4](0004-frontend.md)).
  - Cloudflare can't federate with Google, so the account has a key. Terraform creates it and keeps it in `worker-invoker-key-<env>` in Secret Manager, readable by `github-deploy`, which sets it as the Worker's `GCP_INVOKER_KEY` on each deploy.
  - The private key is also in that environment's Terraform state. `github-plan` reads the state for every plan, and any workflow on this repository can assume it, so anyone who can run a workflow can read the key. An organization that enforces `iam.disableServiceAccountKeyCreation` must exempt the project.
  - Rotating it is `terraform apply -replace=google_service_account_key.worker` through CI, followed by a frontend deploy.
- **Three CI identities, all through Workload Identity Federation** limited to this repository:
  - `github-plan`: viewer and security reviewer, for any workflow.
  - `github-deploy`: applies and deploys, only from `push-commit`, `push-release`, `promote-release` and `apply-infrastructure` on `main`, matched on the caller's `workflow_ref` ([5](0005-ci.md)).
    - `apply-infrastructure` runs on a comment, with the pull request's commit checked out. An admin's `/apply` therefore runs that commit's Terraform with `github-deploy` and the stored tokens, so review a pull request's Terraform before applying it.
  - `github-renovate`: only `renovate.yaml` on `main`, and only for the PAT.
- **Secrets.** The GitHub PAT and the Cloudflare API token are passed once at bootstrap, then live in Secret Manager and are read by `github-deploy` (and `github-renovate` for the PAT). Terraform writes them with write-only arguments, so they never reach the state that `github-plan` reads. Rotating one is `gcloud secrets versions add`. Root writes the rest of what the workflows need as Actions variables, including each environment's frontend URL (`STAGING_URL`, `PRODUCTION_URL`), which the smoke test targets.
  - Every GCP job skips until `WORKLOAD_IDENTITY_PROVIDER` exists, so a new repository's pull request checks pass before bootstrap.
- **Monitoring** per environment:
  - a `/health` uptime check every 15 minutes on each service. It is a `cloud_run_revision` check that signs in as the Monitoring service agent, which holds `run.routes.invoke` by default. If a project's agent lacks it, grant that agent `roles/run.invoker`.
  - alerts on 5xx and 4xx counts and on p95 latency, all from Cloud Run metrics, mailed to `alert_notification_emails`. The Worker's `429`s never reach Cloud Run.
    - With no addresses the policies still exist, but nobody is told.
    - Error counts are counts, not rates, because traffic is low enough that any rate is noise.
    - The latency threshold sits above a cold start, because services scale to zero.
    - The 4xx threshold is high on purpose: stale links make 404s ordinary, so it is there to catch floods of 401s.
  - a dashboard for each service.

## Consequences

- **Adding a service** is a line in `services.auto.tfvars.json` and a binary under `services/backend/cmd/`.
- **Adding an environment** is a name in root's `environments` plus a `config/<env>`.
- **Bootstrap is one command**, `./infrastructure/bootstrap.sh`, and the only Terraform run by hand ([getting started](../getting-started.md)). It:
  1. Checks `gh`, `gcloud`, `terraform`, `jq` and `make`, and their sign-ins.
  2. Asks for the project, region, names, domain and alert address. It creates the project and links billing if the project doesn't exist.
  3. Links to the three credentials and reads them: the OAuth client id, a fine-grained PAT (read and write on Variables, Contents, Pull requests, Workflows, Issues and Commit statuses) and a Cloudflare token (Workers Scripts edit, plus zone DNS and routes edit with a domain).
  4. Writes `infrastructure/config/*`, the repository's own name, description and visibility and `is_template: false` in `.github/settings.yml`, and the owner in `CODEOWNERS`.
  5. Points the workflows at the template it was made from ([5](0005-ci.md)).
  6. Runs root's `make init`, which applies with local state through an ignored `backend_override.tf`, then migrates the state into the bucket it created. It skips this when that state is already in the bucket, so a failed run can be repeated.

  The first push then deploys staging.
