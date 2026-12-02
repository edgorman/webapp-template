
locals {
  services = jsondecode(file("${path.module}/../env/services.auto.tfvars.json")).services
}

resource "google_artifact_registry_repository" "backend" {
  depends_on = [google_project_service.services]

  project       = google_project.project.project_id
  location      = var.gcp_region
  repository_id = "backend"
  format        = "DOCKER"

  cleanup_policy_dry_run = true

  dynamic "cleanup_policies" {
    for_each = local.services

    content {
      id     = "keep-${cleanup_policies.key}"
      action = "KEEP"

      most_recent_versions {
        package_name_prefixes = [cleanup_policies.key]
        keep_count            = var.backend_registry_keep_count
      }
    }
  }

  cleanup_policies {
    id     = "keep-releases"
    action = "KEEP"

    condition {
      tag_state    = "TAGGED"
      tag_prefixes = ["release-"]
    }
  }

  cleanup_policies {
    id     = "delete-the-rest"
    action = "DELETE"

    condition {
      tag_state = "ANY"
    }
  }
}

resource "google_artifact_registry_repository_iam_member" "backend_github_actions_writer" {
  project    = google_artifact_registry_repository.backend.project
  location   = google_artifact_registry_repository.backend.location
  repository = google_artifact_registry_repository.backend.name
  role       = "roles/artifactregistry.writer"
  member     = "serviceAccount:${google_service_account.github_deploy.email}"
}

resource "google_storage_bucket" "frontend" {
  depends_on = [google_project_service.services]

  project                     = google_project.project.project_id
  name                        = "${var.gcp_project_id}-frontend"
  location                    = var.gcp_region
  force_destroy               = false
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  lifecycle_rule {
    condition {
      age = var.frontend_retention_days
    }

    action {
      type = "Delete"
    }
  }
}

resource "google_storage_bucket_iam_member" "frontend_github_actions_writer" {
  bucket = google_storage_bucket.frontend.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${google_service_account.github_deploy.email}"
}
