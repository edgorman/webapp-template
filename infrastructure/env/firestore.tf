
resource "google_firestore_index" "notes_by_visibility_and_created_at" {
  project    = var.gcp_project_id
  database   = var.environment
  collection = "notes"

  fields {
    field_path = "visibility"
    order      = "ASCENDING"
  }
  fields {
    field_path = "createdAt"
    order      = "DESCENDING"
  }
}

resource "google_firestore_index" "notes_by_owner_and_created_at" {
  project    = var.gcp_project_id
  database   = var.environment
  collection = "notes"

  fields {
    field_path = "ownerId"
    order      = "ASCENDING"
  }
  fields {
    field_path = "createdAt"
    order      = "DESCENDING"
  }
}
