# Three identities for GitHub Actions to authenticate to GCP as, with no long-lived JSON key
# (decision 21, docs/decisions):
#
#   plan     read-only; assumable by any run in this repository, which is what the PR checks use.
#   deploy   the workflows that apply and deploy, as they exist on main: every Terraform apply,
#            builds, staging and prod deploys, and the tokens release-please and Cloudflare need.
#   renovate renovate.yaml as it exists on main: it reads the GitHub PAT and nothing else, because
#            it runs a third-party action.
#
# The deploy and renovate identities are bound on the workflow file and the ref it is loaded from
# (the job_workflow_ref claim). A pull request's runs carry refs/pull/<n>/merge and match none.
resource "google_service_account" "github_plan" {
  project      = google_project.project.project_id
  account_id   = "github-plan"
  display_name = "GitHub Actions - plan (read-only)"
}

resource "google_service_account" "github_deploy" {
  project      = google_project.project.project_id
  account_id   = "github-deploy"
  display_name = "GitHub Actions - apply and deploy (main)"
}

resource "google_service_account" "github_renovate" {
  project      = google_project.project.project_id
  account_id   = "github-renovate"
  display_name = "GitHub Actions - Renovate (main)"
}

locals {
  repository = "${var.github_repository_owner}/${var.github_repository_name}"

  # What a plan reads: viewer (resources and state) and securityReviewer (IAM policies).
  plan_roles = [
    "roles/viewer",
    "roles/iam.securityReviewer",
  ]

  # What an apply manages with, and why each is needed beyond roles/editor:
  #   projectIamAdmin     editor excludes IAM management, which this root's own applies need.
  #   run.admin           the public-invoker binding in env/cloud_run.tf needs run.services.setIamPolicy.
  #   datastore.admin     google_firestore_database needs datastore.databases.create.
  #   serviceAccountAdmin backend_runtime_actas in env/cloud_run.tf needs iam.serviceAccounts.setIamPolicy.
  #   artifactregistry.admin / storage.admin  the repository and bucket bindings in artifact_stores.tf
  #                       need setIamPolicy, which editor excludes (repoAdmin is not enough).
  apply_roles = [
    "roles/editor",
    "roles/resourcemanager.projectIamAdmin",
    "roles/run.admin",
    "roles/datastore.admin",
    "roles/iam.serviceAccountAdmin",
    "roles/artifactregistry.admin",
    "roles/storage.admin",
  ]
}

# Granted on the project, never org- or folder-wide.
resource "google_project_iam_member" "github_plan" {
  for_each = toset(local.plan_roles)

  project = google_project.project.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.github_plan.email}"
}

resource "google_project_iam_member" "github_deploy" {
  for_each = toset(local.apply_roles)

  project = google_project.project.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.github_deploy.email}"
}

resource "google_iam_workload_identity_pool" "github_pool" {
  project                   = google_project.project.project_id
  workload_identity_pool_id = "github-pool"
  display_name              = "GitHub Pool"
}

resource "google_iam_workload_identity_pool_provider" "github_provider" {
  project                            = google_project.project.project_id
  workload_identity_pool_id          = google_iam_workload_identity_pool.github_pool.workload_identity_pool_id
  workload_identity_pool_provider_id = "github-provider"
  display_name                       = "GitHub Provider"

  attribute_mapping = {
    "google.subject"             = "assertion.sub"
    "attribute.repository"       = "assertion.repository"
    "attribute.actor"            = "assertion.actor"
    "attribute.job_workflow_ref" = "assertion.job_workflow_ref"
  }

  # Admits only OIDC tokens asserting this repository.
  attribute_condition = "assertion.repository == '${var.github_repository_owner}/${var.github_repository_name}'"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

# Plan: any run in this repository.
resource "google_service_account_iam_member" "github_plan_wif" {
  service_account_id = google_service_account.github_plan.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github_pool.name}/attribute.repository/${local.repository}"
}

# Deploy and Renovate: only the named workflow files as they exist on main.
resource "google_service_account_iam_member" "github_renovate_wif" {
  service_account_id = google_service_account.github_renovate.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github_pool.name}/attribute.job_workflow_ref/${local.repository}/.github/workflows/renovate.yaml@refs/heads/main"
}

# promote-release.yaml is also called from push-release.yaml; a called workflow's job_workflow_ref
# is its own file, so both bindings are needed.
resource "google_service_account_iam_member" "github_deploy_wif" {
  for_each = toset([
    "push-commit.yaml",
    "push-release.yaml",
    "promote-release.yaml",
    "apply-infrastructure-prod.yaml",
  ])

  service_account_id = google_service_account.github_deploy.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github_pool.name}/attribute.job_workflow_ref/${local.repository}/.github/workflows/${each.key}@refs/heads/main"
}

# Actions repository variables. Their presence enables the infrastructure jobs; until the root apply
# writes them, workflows run only the PR checks (see the `changed` jobs).
locals {
  actions_variables = {
    WORKLOAD_IDENTITY_PROVIDER = google_iam_workload_identity_pool_provider.github_provider.name
    PLAN_SERVICE_ACCOUNT       = google_service_account.github_plan.email
    DEPLOY_SERVICE_ACCOUNT     = google_service_account.github_deploy.email
    RENOVATE_SERVICE_ACCOUNT   = google_service_account.github_renovate.email
    # Not a secret: it appears in the Cloudflare dashboard's URLs. frontend-deploy passes it to wrangler.
    CLOUDFLARE_ACCOUNT_ID = var.cloudflare_account_id
    # One client ID for every environment: passed to infrastructure/env as TF_VAR_google_client_id
    # and baked into the frontend build as VITE_GOOGLE_CLIENT_ID.
    GOOGLE_CLIENT_ID = var.google_client_id
    GCP_PROJECT_ID   = var.gcp_project_id
    GCP_REGION       = var.gcp_region
    # The Cloudflare Workers are <APP_NAME>-<environment> (cloudflare_workers.tf).
    APP_NAME       = var.app_name
    SITE_NAME      = var.site_name
    STAGING_URL    = "https://${local.frontend_hosts["stag"]}"
    PRODUCTION_URL = "https://${local.frontend_hosts["prod"]}"
  }
}

resource "github_actions_variable" "variables" {
  for_each = local.actions_variables

  repository    = var.github_repository_name
  variable_name = each.key
  value         = each.value
}
