resource "google_firestore_index" "index" {
  for_each = var.firestore_indexes

  project    = var.gcp_project_id
  database   = var.environment
  collection = each.value.collection

  dynamic "fields" {
    for_each = each.value.fields
    content {
      field_path = fields.value.field_path
      order      = fields.value.order
    }
  }
}

moved {
  from = google_firestore_index.notes_by_visibility_and_created_at
  to   = google_firestore_index.index["notes_by_visibility_and_created_at"]
}

moved {
  from = google_firestore_index.notes_by_owner_and_created_at
  to   = google_firestore_index.index["notes_by_owner_and_created_at"]
}
