# Replace every value here for a new repository (docs/new-repo.md). The bucket in the three
# terraform.tfbackend files is <gcp_project_id>-terraform-state and must match.
gcp_project_id          = "myapp"
gcp_region              = "europe-west1"
app_name                = "myapp"
environments            = ["stag", "prod"]
github_repository_owner = "your-github-user"
github_repository_name  = "your-repo"

# Cloudflare dashboard > Workers & Pages, in the sidebar or the URL. Not a secret.
cloudflare_account_id = "your-cloudflare-account-id"

site_name = "My App"
# No custom domain: the frontends are served at https://myapp-stag.<your-account>.workers.dev and
# https://myapp-prod.<your-account>.workers.dev. To add one, set cloudflare_zone and frontend_hostnames, e.g.
# cloudflare_zone    = "example.com"
# frontend_hostnames = { stag = "staging.example.com", prod = "example.com" }

# Created by hand once (Google Cloud Console > Credentials > OAuth client ID, in the project) and set here; see services/frontend/README.md. Not a secret - the ID-token flow this
# app uses has no client secret, and the ID itself ships in the frontend bundle and every
# browser's network tab regardless.
google_client_id = ""

# The following are sensitive and have no default
# github_provider_token
# cloudflare_api_token
# — pass them at apply time, e.g.:
#   TF_VAR_github_provider_token=<PAT> TF_VAR_cloudflare_api_token=<TOK> make init
