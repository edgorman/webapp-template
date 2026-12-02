
resource "google_service_account" "runtime" {
  for_each = var.services

  project      = var.gcp_project_id
  account_id   = "${each.key}-${var.environment}"
  display_name = "${each.key} Cloud Run runtime (${var.environment})"
}

resource "google_project_iam_member" "runtime_datastore_user" {
  for_each = { for name, service in var.services : name => service if service.firestore }

  project = var.gcp_project_id
  role    = "roles/datastore.user"
  member  = "serviceAccount:${google_service_account.runtime[each.key].email}"

  condition {
    title      = "${var.environment}-database-only"
    expression = "resource.name == \"projects/${var.gcp_project_id}/databases/${var.environment}\""
  }
}

resource "google_service_account_iam_member" "runtime_actas" {
  for_each = var.services

  service_account_id = google_service_account.runtime[each.key].name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${var.ci_service_account}"
}

resource "google_cloud_run_v2_service" "service" {
  for_each = var.services

  project  = var.gcp_project_id
  name     = "${each.key}-${var.environment}"
  location = var.gcp_region
  ingress  = "INGRESS_TRAFFIC_ALL"

  labels = {
    managed-by = "terraform"
  }

  template {
    service_account = google_service_account.runtime[each.key].email

    scaling {
      max_instance_count = each.value.max_instances
    }

    containers {
      image = var.initial_image

      ports {
        container_port = 8080
      }

      env {
        name  = "ENVIRONMENT"
        value = var.environment
      }

      env {
        name  = "GOOGLE_CLIENT_ID"
        value = var.google_client_id
      }

      env {
        name  = "FIRESTORE_DATABASE"
        value = var.environment
      }
    }
  }

  lifecycle {
    ignore_changes = [
      template[0].containers[0].image,
      client,
      client_version,
    ]
  }
}

# Only the Worker may invoke the services; the browser reaches them through its /api
# (docs/decisions/0004-frontend.md).
resource "google_service_account" "worker" {
  project      = var.gcp_project_id
  account_id   = "worker-${var.environment}"
  display_name = "Cloudflare Worker invoking Cloud Run (${var.environment})"
}

resource "google_cloud_run_v2_service_iam_member" "worker" {
  for_each = var.services

  project  = google_cloud_run_v2_service.service[each.key].project
  location = google_cloud_run_v2_service.service[each.key].location
  name     = google_cloud_run_v2_service.service[each.key].name
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.worker.email}"
}

# Cloudflare can't federate with Google, so the Worker signs with a key. It lives in this
# state and in Secret Manager, where the deploy reads it into a Worker secret.
resource "google_service_account_key" "worker" {
  service_account_id = google_service_account.worker.name
}

resource "google_secret_manager_secret" "worker_key" {
  project   = var.gcp_project_id
  secret_id = "worker-invoker-key-${var.environment}"

  replication {
    auto {}
  }
}

resource "google_secret_manager_secret_version" "worker_key" {
  secret      = google_secret_manager_secret.worker_key.id
  secret_data = base64decode(google_service_account_key.worker.private_key)
}

resource "google_secret_manager_secret_iam_member" "worker_key_ci" {
  project   = var.gcp_project_id
  secret_id = google_secret_manager_secret.worker_key.secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${var.ci_service_account}"
}
