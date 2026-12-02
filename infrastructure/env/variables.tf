variable "gcp_project_id" {
  description = "The app's GCP project, shared by every environment (e.g. myapp)"
  type        = string
}

variable "gcp_region" {
  description = "The region Cloud Run and Artifact Registry resources are created in"
  type        = string
  default     = "europe-west1"
}

variable "environment" {
  description = "Short environment name used in resource naming (e.g. backend-stag) and passed to every service as its ENVIRONMENT env var"
  type        = string
}

variable "initial_image" {
  description = "Placeholder image for each Cloud Run service's initial creation; CI deploys the real image afterward (drift ignored, see cloud_run.tf)."
  type        = string
  default     = "us-docker.pkg.dev/cloudrun/container/hello"
}

variable "services" {
  description = <<-EOT
    Every Cloud Run service, keyed by the binary under services/backend/cmd/ that is its image, set in
    services.auto.tfvars.json (docs/decisions/0007-infrastructure.md). Each serves /health, and only
    the Worker may invoke it; the Worker's /api reaches the one named backend.
      max_instances most instances it may scale out to.
      firestore     its runtime identity may use this environment's Firestore database.
  EOT
  type = map(object({
    max_instances = number
    firestore     = bool
  }))

  validation {
    condition     = alltrue([for name in keys(var.services) : can(regex("^[a-z][a-z0-9-]{1,23}[a-z0-9]$", name))])
    error_message = "Service names are 3-25 lowercase letters, digits and hyphens, starting with a letter."
  }
}

variable "ci_service_account" {
  description = "Email of the CI service account infrastructure/root creates, granted what CI needs on this environment's resources. The workflows pass the DEPLOY_SERVICE_ACCOUNT Actions variable."
  type        = string
}

variable "google_client_id" {
  description = "Google OAuth 2.0 client ID the backend verifies ID tokens against. Defined once in infrastructure/root and passed in by CI as TF_VAR_google_client_id."
  type        = string
  default     = ""
}

variable "alert_notification_emails" {
  description = "Addresses the monitoring alerts in monitoring.tf are sent to. Empty leaves the policies in place but silent - they still show in the console, nobody is told. These are recipients rather than an entitlement: an address here is where a message goes, not an account admitted to anything."
  type        = list(string)
  default     = []
}

variable "alert_error_count_threshold" {
  description = "How many 5xx responses in a five minute window the backend may serve before alerting. Counted rather than expressed as a rate because traffic here is low enough that any rate reads as noise."
  type        = number
  default     = 5
}

variable "alert_latency_threshold_ms" {
  description = "The 95th percentile request latency, in milliseconds, the backend may exceed for ten minutes before alerting. Set above a cold start on purpose: the service scales to zero, so seconds-long first requests are normal and alerting under this would page for them."
  type        = number
  default     = 5000
}

variable "alert_client_error_count_threshold" {
  description = "How many 4xx responses in a five minute window the backend may serve before alerting. Deliberately high: 404s from stale or mistyped links are ordinary traffic, so this is meant to catch floods of 401s, not browsing."
  type        = number
  default     = 100
}

variable "firestore_indexes" {
  description = "Composite indexes the generated repositories query with, keyed by name. resourcegen writes them to firestore_indexes.auto.tfvars.json from packages/api/openapi.yaml."
  type = map(object({
    collection = string
    fields = list(object({
      field_path = string
      order      = string
    }))
  }))
}
