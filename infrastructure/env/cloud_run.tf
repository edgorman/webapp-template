# One Cloud Run service per entry in var.services (services.auto.tfvars.json), each named
# <name>-<environment> with its own runtime identity (decision 25, docs/decisions).

# A dedicated runtime identity per service, not the default compute service account. Both
# environments share the project, so its Firestore access is conditioned on this environment's
# database alone, which keeps staging out of prod's data (decision 20).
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
    expression = "resource.name == \"projects/${var.gcp_project_id}/databases/${local.firestore_database}\""
  }
}

# CI needs actAs to attach each service account below; no role in github_cicd.tf covers it.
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

# A public service is called directly from the browser, so it's deliberately open rather than
# invoker-restricted.
resource "google_cloud_run_v2_service_iam_member" "public" {
  for_each = { for name, service in var.services : name => service if service.public }

  project  = google_cloud_run_v2_service.service[each.key].project
  location = google_cloud_run_v2_service.service[each.key].location
  name     = google_cloud_run_v2_service.service[each.key].name
  role     = "roles/run.invoker"
  member   = "allUsers"
}
