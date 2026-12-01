variable "gcp_project_id" {
  description = "The id of the app's GCP project, created by hand before the first apply (docs/new-repo.md). Both environments live in it."
  type        = string
}

variable "gcp_region" {
  description = "The region every regional resource is created in"
  type        = string
  default     = "europe-west1"
}

variable "app_name" {
  description = "Short name of the app (lowercase, hyphens). The Cloudflare Workers are <app_name>-<environment>."
  type        = string
}

variable "environments" {
  description = "The environments sharing the project. prod is the one whose Firestore database is (default) (firestore.tf)."
  type        = list(string)
  default     = ["stag", "prod"]

  validation {
    condition     = contains(var.environments, "prod")
    error_message = "environments must include prod."
  }
}

variable "github_provider_token" {
  description = "GitHub PAT (repo scope) for the `github` provider. Passed by hand at bootstrap only; CI sources it from Secret Manager after (see gcp_secret.tf)."
  type        = string
  sensitive   = true
}

variable "github_repository_owner" {
  description = "The owner of the GitHub repository"
  type        = string
}

variable "github_repository_name" {
  description = "The name of the GitHub repository"
  type        = string
}

variable "cloudflare_account_id" {
  description = "The id of the Cloudflare account. Not a secret (it is in the dashboard's URLs), so it is set in terraform.tfvars and written to the CLOUDFLARE_ACCOUNT_ID Actions variable."
  type        = string
}

variable "cloudflare_api_token" {
  description = "API token granting CI/CD access to the Cloudflare account. Passed by hand at bootstrap only; deploy sources it from Secret Manager after (see gcp_secret.tf)."
  type        = string
  sensitive   = true
}

variable "google_client_id" {
  description = "Google OAuth 2.0 client ID for Google Sign-In, propagated to both services via the GOOGLE_CLIENT_ID Actions variable. Not a secret - it identifies the app."
  type        = string
  default     = ""
}

variable "site_name" {
  description = "Display name of the site, shown in page titles and link previews (the SITE_NAME Actions variable)"
  type        = string
}

variable "cloudflare_zone" {
  description = "The Cloudflare zone (domain) the frontend hostnames live in, e.g. example.com. Empty when there is no domain: the frontends are then served only at their workers.dev addresses."
  type        = string
  default     = ""
}

variable "frontend_hostnames" {
  description = "Full hostname of each environment's frontend, inside cloudflare_zone, e.g. { stag = \"staging.example.com\", prod = \"example.com\" }. An environment left out is served at its workers.dev address."
  type        = map(string)
  default     = {}
}

variable "backend_registry_keep_count" {
  description = "How many of the most recent Artifact Registry versions the backend repository keeps; everything older is deleted by the repository's cleanup_policies. See the Artifact Stores section of infrastructure/AGENTS.md for how this number was chosen."
  type        = number
  default     = 30
}

variable "frontend_retention_days" {
  description = "How many days a commit-SHA folder survives in the frontend bucket before the bucket's lifecycle rule deletes it. See the Artifact Stores section of infrastructure/AGENTS.md for how this number was chosen."
  type        = number
  default     = 90
}
