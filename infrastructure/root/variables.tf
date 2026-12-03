variable "gcp_project_id" {
  description = "The app's GCP project"
  type        = string
}

variable "gcp_region" {
  description = "Region of every regional resource"
  type        = string
  default     = "europe-west1"
}

variable "app_name" {
  description = "Short name of the app, prefixing the Cloudflare Workers"
  type        = string
}

variable "environments" {
  description = "Environment names, each with a Firestore database and a Worker"
  type        = list(string)
  default     = ["stag", "prod"]

  validation {
    condition     = contains(var.environments, "prod")
    error_message = "environments must include prod."
  }
}

variable "github_provider_token" {
  description = "GitHub token for the github provider"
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
  description = "The id of the Cloudflare account"
  type        = string
}

variable "cloudflare_api_token" {
  description = "Cloudflare API token for the cloudflare provider and deploys"
  type        = string
  sensitive   = true
}

variable "google_client_id" {
  description = "Google OAuth client id for sign-in"
  type        = string
  default     = ""
}

variable "site_name" {
  description = "Display name of the site"
  type        = string
}

variable "cloudflare_zone" {
  description = "Cloudflare zone the frontend hostnames live in"
  type        = string
  default     = ""
}

variable "frontend_hostnames" {
  description = "Frontend hostname of each environment"
  type        = map(string)
  default     = {}
}

variable "backend_registry_keep_count" {
  description = "Image versions the backend repository keeps"
  type        = number
  default     = 30
}

variable "frontend_retention_days" {
  description = "Days a commit's folder stays in the frontend bucket"
  type        = number
  default     = 90
}
