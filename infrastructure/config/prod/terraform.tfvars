# Replace every value here for a new repository (docs/new-repo.md). gcp_project_id is the app's
# one project, the same as root's, and the origin is this
# environment's URL: its entry in root's frontend_hostnames, else its workers.dev address (root's
# frontend_workers_dev_urls output).
gcp_project_id      = "myapp"
gcp_region          = "europe-west1"
environment         = "prod"
backend_cors_origin = "https://myapp-prod.your-account.workers.dev"

# Where the monitoring alerts in infrastructure/env/monitoring.tf are sent. This grants nothing -
# it is an address to notify, not an account to admit. Empty: the alerts still show in the Cloud
# Monitoring console, nobody is emailed.
alert_notification_emails = ["alerts@example.com"]
