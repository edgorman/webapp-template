resource "google_firestore_database" "prod" {
  depends_on = [google_project_service.services]

  project     = google_project.project.project_id
  name        = "prod"
  location_id = var.gcp_region
  type        = "FIRESTORE_NATIVE"

  delete_protection_state           = "DELETE_PROTECTION_ENABLED"
  point_in_time_recovery_enablement = "POINT_IN_TIME_RECOVERY_ENABLED"
  deletion_policy                   = "ABANDON"

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_firestore_database" "other" {
  for_each   = toset([for env in var.environments : env if env != "prod"])
  depends_on = [google_firestore_database.prod]

  project     = google_project.project.project_id
  name        = each.key
  location_id = var.gcp_region
  type        = "FIRESTORE_NATIVE"

  delete_protection_state           = "DELETE_PROTECTION_ENABLED"
  point_in_time_recovery_enablement = "POINT_IN_TIME_RECOVERY_ENABLED"
  deletion_policy                   = "ABANDON"

  lifecycle {
    prevent_destroy = true
  }
}

