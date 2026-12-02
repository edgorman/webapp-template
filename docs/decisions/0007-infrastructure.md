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
  - the Cloudflare Workers and their domains.
- **`infrastructure/env`** is applied once per environment (`config/staging`, `config/prod`). It holds each service's runtime account, Cloud Run service, Firestore indexes and monitoring.
- **One Firestore database per environment, named after it** (`stag`, `prod`). None is `(default)`, so nothing reaches a database by accident.
  - Each database has `prevent_destroy`, delete protection and point-in-time recovery.
  - Prod's is created first, because only a project's first database gets the free tier.
  - A runtime account gets `datastore.user` conditioned on its own environment's database.
  - The backend requires `FIRESTORE_DATABASE`, and it has no default.
- **`env/services.auto.tfvars.json` lists the Cloud Run services:** `public`, `max_instances` and `firestore` for each. The same list drives the Cloud Run services, the IAM, the monitoring, root's registry cleanup policies and the CI matrices.
  - Terraform creates each service with a placeholder image and then ignores the image; CI deploys the real one.
- **Three CI identities, all through Workload Identity Federation** limited to this repository:
  - `github-plan`: viewer and security reviewer, for any workflow.
  - `github-deploy`: applies and deploys, only from `push-commit`, `push-release`, `promote-release` and `apply-infrastructure-prod` on `main`.
  - `github-renovate`: only `renovate.yaml` on `main`, and only for the PAT.
- **Secrets.** The GitHub PAT and the Cloudflare API token are passed once at bootstrap, then live in Secret Manager and are read by `github-deploy` (and `github-renovate` for the PAT). Root writes the rest of what the workflows need as Actions variables, including each environment's frontend URL (`STAGING_URL`, `PRODUCTION_URL`), which becomes that environment's backend CORS origin and the smoke test's target.
  - Every GCP job skips until `WORKLOAD_IDENTITY_PROVIDER` exists, so a new repository's pull request checks pass before bootstrap.
- **Monitoring** per environment:
  - a `/health` uptime check every 15 minutes on each public service;
  - alerts on 5xx, 4xx and 429 counts and on p95 latency, all from Cloud Run metrics, mailed to `alert_notification_emails`;
  - a dashboard for each service.

## Consequences

- **Adding a service** is a line in `services.auto.tfvars.json` and a binary under `services/backend/cmd/`.
- **Adding an environment** is a name in root's `environments` plus a `config/<env>`.
- **Bootstrap** is the only Terraform run by hand:
  1. Create the project with billing. In the new repository, set `name` and `is_template: false` in `.github/settings.yml` and the owner in `CODEOWNERS`.
  2. Create a Google OAuth client, with origins `http://localhost:5173` and both site URLs.
  3. Create a fine-grained PAT for this repository, with read and write on Variables, Contents, Pull requests, Workflows, Issues and Commit statuses.
  4. Create a Cloudflare token with Workers Scripts edit, plus zone DNS and routes edit if there is a domain.
  5. Fill in `infrastructure/config/*`.
  6. In `infrastructure/root`, run `TF_VAR_github_provider_token=… TF_VAR_cloudflare_api_token=… make init`. It applies with local state, then migrates the state into the bucket it created.

  The first merge then deploys staging.
