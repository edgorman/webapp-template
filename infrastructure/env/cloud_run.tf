# Dedicated runtime identity scoped to this environment's Firestore database alone, not the default
# compute service account. Both environments share the project, so the condition is what keeps
# staging's backend out of prod's data (decision 20).
resource "google_service_account" "backend_runtime" {
  project      = var.gcp_project_id
  account_id   = "backend-${var.environment}"
  display_name = "Backend Cloud Run runtime (${var.environment})"
}

resource "google_project_iam_member" "backend_runtime_datastore_user" {
  project = var.gcp_project_id
  role    = "roles/datastore.user"
  member  = "serviceAccount:${google_service_account.backend_runtime.email}"

  condition {
    title      = "${var.environment}-database-only"
    expression = "resource.name == \"projects/${var.gcp_project_id}/databases/${local.firestore_database}\""
  }
}

# CI needs actAs to attach this service account below; no role in github_cicd.tf covers it.
resource "google_service_account_iam_member" "backend_runtime_actas" {
  service_account_id = google_service_account.backend_runtime.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${var.ci_service_account}"
}

resource "google_cloud_run_v2_service" "backend" {
  project  = var.gcp_project_id
  name     = "backend-${var.environment}"
  location = var.gcp_region
  ingress  = "INGRESS_TRAFFIC_ALL"

  labels = {
    managed-by = "terraform"
  }

  template {
    service_account = google_service_account.backend_runtime.email

    # Capped to match the in-memory rate limiter; see var.backend_max_instances.
    scaling {
      max_instance_count = var.backend_max_instances
    }

    containers {
      image = var.backend_initial_image

      ports {
        container_port = 8080
      }

      env {
        name  = "ENVIRONMENT"
        value = var.environment
      }

      env {
        name  = "CORS_ALLOWED_ORIGIN"
        value = var.backend_cors_origin
      }

      env {
        name  = "GOOGLE_CLIENT_ID"
        value = var.google_client_id
      }

      env {
        name  = "FIRESTORE_DATABASE"
        value = local.firestore_database
      }
    }
  }

  lifecycle {
    # CI deploys the real image, and gcloud stamps client/client_version - neither is real drift.
    ignore_changes = [
      template[0].containers[0].image,
      client,
      client_version,
    ]
  }
}

# Public API called directly from the browser, so it's deliberately open rather than invoker-restricted.
resource "google_cloud_run_v2_service_iam_member" "public" {
  project  = google_cloud_run_v2_service.backend.project
  location = google_cloud_run_v2_service.backend.location
  name     = google_cloud_run_v2_service.backend.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}
