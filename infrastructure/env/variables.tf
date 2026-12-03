variable "gcp_project_id" {
  description = "The app's GCP project"
  type        = string
}

variable "gcp_region" {
  description = "Region of every regional resource"
  type        = string
  default     = "europe-west1"
}

variable "environment" {
  description = "Environment name, suffixing every resource"
  type        = string
}

variable "initial_image" {
  description = "Placeholder image a Cloud Run service is created with"
  type        = string
  default     = "us-docker.pkg.dev/cloudrun/container/hello"
}

variable "services" {
  description = "Cloud Run services, keyed by the binary under services/backend/cmd/"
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
  description = "Email of the deploy service account"
  type        = string
}

variable "google_client_id" {
  description = "Google OAuth client id the backend verifies ID tokens against"
  type        = string
  default     = ""
}

variable "alert_notification_emails" {
  description = "Addresses monitoring alerts are mailed to"
  type        = list(string)
  default     = []
}

variable "alert_error_count_threshold" {
  description = "5xx responses in five minutes before alerting"
  type        = number
  default     = 5
}

variable "alert_latency_threshold_ms" {
  description = "p95 latency in milliseconds, held for ten minutes, before alerting"
  type        = number
  default     = 5000
}

variable "alert_client_error_count_threshold" {
  description = "4xx responses in five minutes before alerting"
  type        = number
  default     = 100
}

variable "firestore_indexes" {
  description = "Composite Firestore indexes, keyed by name"
  type = map(object({
    collection = string
    fields = list(object({
      field_path = string
      order      = string
    }))
  }))
}
