locals {
  # Every query that filters and sorts needs one; Firestore refuses the query without it.
  firestore_indexes = {
    notes_by_owner_and_created_at = {
      collection = "notes"
      fields = [
        { field_path = "ownerId", order = "ASCENDING" },
        { field_path = "createdAt", order = "DESCENDING" },
      ]
    }
    notes_by_visibility_and_created_at = {
      collection = "notes"
      fields = [
        { field_path = "visibility", order = "ASCENDING" },
        { field_path = "createdAt", order = "DESCENDING" },
      ]
    }
  }
}

resource "google_firestore_index" "index" {
  for_each = local.firestore_indexes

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
