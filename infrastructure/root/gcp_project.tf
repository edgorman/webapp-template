# The app's one GCP project, created by hand and imported here. Staging and prod share it; every
# per-environment resource carries the environment in its name (decision 20, docs/decisions).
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

# Every API the project uses, for both environments. Enabled here and never in infrastructure/env:
# two env states owning one project-wide API would each disable it for the other on destroy.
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

# One bucket for every Terraform state; each root and environment has its own prefix in its
# config/<name>/terraform.tfbackend.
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
