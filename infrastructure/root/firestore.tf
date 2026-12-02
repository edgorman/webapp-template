# One Firestore database per environment. Created here rather than in infrastructure/env so prod's
# is always created first: a project's free tier covers only one database, and env Terraform
# reaches staging on the first merge but prod only on promotion (decision 20). Each is named after
# its environment, and none is (default), so a tool that defaults to (default) finds no data.
resource "google_firestore_database" "prod" {
  depends_on = [google_project_service.services]

  project     = google_project.project.project_id
  name        = "prod"
  location_id = var.gcp_region
  type        = "FIRESTORE_NATIVE"

  # Every record the app keeps lives here, so nothing a plan proposes may delete it: prevent_destroy
  # fails such a plan, delete protection stops a delete outside Terraform, ABANDON leaves the
  # database in place if it is dropped from state, and PITR keeps 7 days to restore from.
  delete_protection_state           = "DELETE_PROTECTION_ENABLED"
  point_in_time_recovery_enablement = "POINT_IN_TIME_RECOVERY_ENABLED"
  deletion_policy                   = "ABANDON"

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_firestore_database" "other" {
  for_each = toset([for env in var.environments : env if env != "prod"])
  # After prod's, for the free tier above.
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

# No security rules are deployed deliberately: the backend is the only client and decides access
# itself, and with no ruleset released the client SDKs cannot reach the databases at all.
