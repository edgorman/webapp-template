# 20. One GCP project per app, shared by its environments

## Context

Each app used to take three GCP projects (root, staging, prod). Projects are capped per account and billing account, and raising the cap is a request form, so starting a new app from the template ran out of projects fast. Staging must still not be able to reach production data by accident.

## Decision

- An app is **one project** (`gcp_project_id` in `infrastructure/config/root/terraform.tfvars`), created by hand and imported by `infrastructure/root`. Staging and prod both live in it.
- Every per-environment resource carries its environment in its name: Cloud Run services (`backend-stag`), runtime service accounts, monitoring policies and dashboards, Cloudflare Workers (`<app_name>-stag`).
- **Data.** Each environment has its own Firestore database, named after it. None is `(default)`, so the console, `gcloud` and client libraries, which default to `(default)`, never land on prod's data by accident; the backend refuses to start without `FIRESTORE_DATABASE`. A runtime service account's `roles/datastore.user` carries an IAM condition naming its own database, so staging's backend cannot read prod's data. Root creates the databases, prod's first, because a project's Firestore free tier covers only one database and env Terraform reaches staging on the first merge but prod only on promotion.
- **Shared.** `infrastructure/root` owns what is project-wide: the API enablement (env Terraform never enables an API, since two states owning one would each disable it for the other on destroy), the one Terraform state bucket (a prefix per root and environment), the artifact stores ([22](0022-artifact-stores-are-created-by-root.md)), the WIF pool and identities ([21](0021-plan-and-apply-identities.md)), the secrets, the Cloudflare Workers and their domains.
- Root's first apply is the only manual one, against local state, since nothing has credentials or state before it. State is then migrated to the bucket it created. After that root is planned on PR and applied on merge like the others.

## Consequences

- A new app costs one project. Deleting an app is deleting its project.
- The boundary between staging and prod is IAM on named resources, not a project. The apply identity can change both ([21](0021-plan-and-apply-identities.md)).
- Quotas are shared: a staging load test can use prod's Cloud Run, Firestore or API quota. Each service's `max_instances` bounds it ([25](0025-one-list-of-services.md)).
- Costs land on one bill; filter by resource name or label to split them.
