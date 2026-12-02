resource "google_project" "project" {
  name       = var.gcp_project_id
  project_id = var.gcp_project_id

  lifecycle {
    ignore_changes = [billing_account, name]
  }
}

import {
  id = var.gcp_project_id
  to = google_project.project
}

resource "google_project_service" "services" {
  for_each = toset([
    "artifactregistry.googleapis.com",
    "cloudresourcemanager.googleapis.com",
    "firestore.googleapis.com",
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "monitoring.googleapis.com",
    "run.googleapis.com",
    "secretmanager.googleapis.com",
    "storage.googleapis.com",
    "sts.googleapis.com",
  ])

  project = google_project.project.project_id
  service = each.value
}

resource "google_storage_bucket" "terraform_state" {
  depends_on = [google_project_service.services]

  project                     = google_project.project.project_id
  name                        = "${var.gcp_project_id}-terraform-state"
  location                    = var.gcp_region
  force_destroy               = false
  public_access_prevention    = "enforced"
  uniform_bucket_level_access = true

  versioning {
    enabled = true
  }
}
