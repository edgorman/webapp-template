resource "google_service_account" "github_plan" {
  project      = google_project.project.project_id
  account_id   = "github-plan"
  display_name = "GitHub Actions - plan (read-only)"

  depends_on = [google_project_service.services]
}

resource "google_service_account" "github_deploy" {
  project      = google_project.project.project_id
  account_id   = "github-deploy"
  display_name = "GitHub Actions - apply and deploy (main)"

  depends_on = [google_project_service.services]
}

resource "google_service_account" "github_renovate" {
  project      = google_project.project.project_id
  account_id   = "github-renovate"
  display_name = "GitHub Actions - Renovate (main)"

  depends_on = [google_project_service.services]
}

locals {
  repository = "${var.github_repository_owner}/${var.github_repository_name}"

  plan_roles = [
    "roles/viewer",
    "roles/iam.securityReviewer",
  ]

  apply_roles = [
    "roles/editor",
    "roles/resourcemanager.projectIamAdmin",
    "roles/run.admin",
    "roles/datastore.admin",
    "roles/iam.serviceAccountAdmin",
    "roles/iam.serviceAccountKeyAdmin",
    "roles/secretmanager.admin",
    "roles/artifactregistry.admin",
    "roles/storage.admin",
  ]
}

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

  depends_on = [google_project_service.services]
}

resource "google_iam_workload_identity_pool_provider" "github_provider" {
  project                            = google_project.project.project_id
  workload_identity_pool_id          = google_iam_workload_identity_pool.github_pool.workload_identity_pool_id
  workload_identity_pool_provider_id = "github-provider"
  display_name                       = "GitHub Provider"

  attribute_mapping = {
    "google.subject"         = "assertion.sub"
    "attribute.repository"   = "assertion.repository"
    "attribute.actor"        = "assertion.actor"
    "attribute.workflow_ref" = "assertion.workflow_ref"
  }

  attribute_condition = "assertion.repository == '${var.github_repository_owner}/${var.github_repository_name}'"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

resource "google_service_account_iam_member" "github_plan_wif" {
  service_account_id = google_service_account.github_plan.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github_pool.name}/attribute.repository/${local.repository}"
}

resource "google_service_account_iam_member" "github_renovate_wif" {
  service_account_id = google_service_account.github_renovate.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github_pool.name}/attribute.workflow_ref/${local.repository}/.github/workflows/renovate.yaml@refs/heads/main"
}

resource "google_service_account_iam_member" "github_deploy_wif" {
  for_each = toset([
    "push-commit.yaml",
    "push-release.yaml",
    "promote-release.yaml",
    "apply-infrastructure-prod.yaml",
  ])

  service_account_id = google_service_account.github_deploy.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github_pool.name}/attribute.workflow_ref/${local.repository}/.github/workflows/${each.key}@refs/heads/main"
}

locals {
  actions_variables = {
    WORKLOAD_IDENTITY_PROVIDER = google_iam_workload_identity_pool_provider.github_provider.name
    PLAN_SERVICE_ACCOUNT       = google_service_account.github_plan.email
    DEPLOY_SERVICE_ACCOUNT     = google_service_account.github_deploy.email
    RENOVATE_SERVICE_ACCOUNT   = google_service_account.github_renovate.email
    CLOUDFLARE_ACCOUNT_ID      = var.cloudflare_account_id
    GOOGLE_CLIENT_ID           = var.google_client_id
    GCP_PROJECT_ID             = var.gcp_project_id
    GCP_REGION                 = var.gcp_region
    APP_NAME                   = var.app_name
    SITE_NAME                  = var.site_name
    STAGING_URL                = "https://${local.frontend_hosts["stag"]}"
    PRODUCTION_URL             = "https://${local.frontend_hosts["prod"]}"
  }
}

resource "github_actions_variable" "variables" {
  for_each = local.actions_variables

  repository    = var.github_repository_name
  variable_name = each.key
  value         = each.value
}
