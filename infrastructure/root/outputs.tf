output "terraform_state_bucket" {
  description = "GCS bucket holding Terraform state, one prefix per root and environment"
  value       = google_storage_bucket.terraform_state.name
}

output "firestore_databases" {
  description = "Firestore database of each environment"
  value = merge(
    { prod = google_firestore_database.prod.name },
    { for k, v in google_firestore_database.other : k => v.name },
  )
}

output "workload_identity_provider" {
  description = "Full resource name of the WIF provider (also written to the WORKLOAD_IDENTITY_PROVIDER Actions variable)"
  value       = google_iam_workload_identity_pool_provider.github_provider.name
}

output "github_service_accounts" {
  description = "Emails of the GitHub Actions identities: plan (read-only), deploy (main's apply and deploy workflows) and renovate. Also written to the *_SERVICE_ACCOUNT Actions variables."
  value = {
    plan     = google_service_account.github_plan.email
    deploy   = google_service_account.github_deploy.email
    renovate = google_service_account.github_renovate.email
  }
}

output "frontend_workers_dev_urls" {
  description = "workers.dev address of each environment's Cloudflare Worker"
  value       = { for k, v in cloudflare_worker.frontend : k => v.subdomain.url }
}

output "frontend_domains" {
  description = "Custom domain bound to each environment's Cloudflare Worker, if any"
  value       = { for k, v in cloudflare_workers_custom_domain.frontend : k => v.hostname }
}

output "artifact_registry_repository" {
  description = "Full resource name of the backend Artifact Registry repository"
  value       = google_artifact_registry_repository.backend.name
}

output "frontend_bucket" {
  description = "Name of the frontend static-build bucket"
  value       = google_storage_bucket.frontend.name
}
