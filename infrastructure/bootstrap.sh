#!/usr/bin/env bash
# One-command bootstrap of a repository made from the template (docs/decisions/0007-infrastructure.md).
# Run from the repository root of your new repository: ./infrastructure/bootstrap.sh
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

for tool in git gh gcloud terraform jq make; do
  command -v "$tool" >/dev/null || { echo "Install $tool first." >&2; exit 1; }
done
gh auth status >/dev/null 2>&1 || { echo 'Run `gh auth login` first.' >&2; exit 1; }
gcloud auth application-default print-access-token >/dev/null 2>&1 \
  || { echo 'Run `gcloud auth login` and `gcloud auth application-default login` first.' >&2; exit 1; }

ask() { # ask VAR "Question" [default]
  local reply
  read -r -p "$2${3:+ [$3]}: " reply
  printf -v "$1" '%s' "${reply:-${3:-}}"
}
ask_secret() { # ask_secret VAR "Question"
  local reply
  read -r -s -p "$2: " reply
  echo
  printf -v "$1" '%s' "$reply"
}

repo_json=$(gh repo view --json owner,name,description,isPrivate)
owner=$(jq -r .owner.login <<<"$repo_json")
repo=$(jq -r .name <<<"$repo_json")
private=$(jq -r .isPrivate <<<"$repo_json")
template=$(gh api "repos/$owner/$repo" --jq '.template_repository.full_name // empty')
echo "Bootstrapping $owner/$repo${template:+, made from $template}."
echo

ask project 'GCP project id (globally unique)' "$repo"
ask region 'GCP region' 'europe-west1'
ask app_name 'App name (lowercase, hyphens; names the Workers)' "$repo"
ask site_name 'Site name (shown in titles)' "$repo"
ask alert_email 'Email for monitoring alerts (blank for none)'
ask zone 'Cloudflare zone, e.g. example.com (blank to serve on workers.dev)'
prod_host='' stag_host=''
if [ -n "$zone" ]; then
  ask prod_host 'Production hostname' "$zone"
  ask stag_host 'Staging hostname' "staging.$zone"
fi

if ! gcloud projects describe "$project" >/dev/null 2>&1; then
  echo "Project $project doesn't exist. Billing accounts you can use:"
  gcloud billing accounts list --filter=open=true --format='table(name.basename(), displayName)'
  ask billing 'Billing account id to create it with'
  gcloud projects create "$project"
  gcloud billing projects link "$project" --billing-account="$billing"
fi

cat <<EOF

Three credentials come next. Neither token is stored in the repository: Terraform puts them in Secret Manager.

1. A Google OAuth client (type Web application) with JavaScript origins http://localhost:5173 and your site URLs:
   https://console.cloud.google.com/auth/clients/create?project=$project
2. A fine-grained GitHub token for $owner/$repo with read and write on Variables, Contents, Pull requests,
   Workflows, Issues and Commit statuses:
   https://github.com/settings/personal-access-tokens/new
3. A Cloudflare API token with Workers Scripts edit${zone:+, plus Zone DNS edit and Workers Routes edit on $zone}:
   https://dash.cloudflare.com/profile/api-tokens

EOF
[ -n "$zone" ] || cat <<EOF
Without a zone, each Worker is served at <name>.<your-subdomain>.workers.dev, so the Cloudflare account needs a
workers.dev subdomain: dashboard, Workers & Pages, and set one if it has none.

EOF
ask client_id 'Google OAuth client id'
ask_secret github_token 'GitHub token'
ask_secret cloudflare_token 'Cloudflare API token'
ask cloudflare_account 'Cloudflare account id (in the dashboard URL)'

hostnames='{}'
[ -n "$prod_host" ] && hostnames=$(jq -nc --arg p "$prod_host" --arg s "$stag_host" '{prod: $p} + (if $s == "" then {} else {stag: $s} end)')
emails='[]'
[ -n "$alert_email" ] && emails=$(jq -nc --arg e "$alert_email" '[$e]')

cat >infrastructure/config/root/terraform.tfvars <<EOF
gcp_project_id          = "$project"
gcp_region              = "$region"
app_name                = "$app_name"
environments            = ["stag", "prod"]
github_repository_owner = "$owner"
github_repository_name  = "$repo"

cloudflare_account_id = "$cloudflare_account"
cloudflare_zone       = "$zone"
frontend_hostnames    = $(jq -r 'to_entries | "{" + (map("\(.key) = \"\(.value)\"") | join(", ")) + "}"' <<<"$hostnames")

site_name = "$site_name"

google_client_id = "$client_id"
EOF
for env in stag prod; do
  cat >"infrastructure/config/$env/terraform.tfvars" <<EOF
gcp_project_id = "$project"
gcp_region     = "$region"
environment    = "$env"

alert_notification_emails = $(jq -r 'map("\"\(.)\"") | "[" + join(", ") + "]"' <<<"$emails")
EOF
done
for env in root stag prod; do
  printf 'bucket = "%s-terraform-state"\nprefix = "%s"\n' "$project" "$env" >"infrastructure/config/$env/terraform.tfbackend"
done

terraform fmt -recursive infrastructure/config >/dev/null

# The Settings app enforces this file, so it has to match the repository: its visibility above all.
description=$(jq '.description // ""' <<<"$repo_json") private=$private repo=$repo awk '
  /^  name: / { print "  name: " ENVIRON["repo"]; next }
  /^  description: / { print "  description: " ENVIRON["description"]; next }
  /^  is_template: / { print "  is_template: false"; next }
  /^  private: / { print "  private: " ENVIRON["private"]; next }
  { print }
' .github/settings.yml >.github/settings.yml.new
mv .github/settings.yml.new .github/settings.yml
sed -i.bak -E "s/@[A-Za-z0-9-]+/@$owner/g" .github/CODEOWNERS
rm -f .github/CODEOWNERS.bak

if [ -n "$template" ]; then
  # Call the template's workflows and actions instead of keeping copies (docs/decisions/0005-ci.md).
  sha=$(git ls-remote "https://github.com/$template" refs/heads/main | cut -f1)
  for caller in .github/workflows/*.yaml; do
    case "$caller" in */reusable-*) continue ;; esac
    sed -i.bak -E "s#uses: \./\.github/workflows/(reusable-[^ ]+\.yaml)#uses: $template/.github/workflows/\1@$sha \# main#" "$caller"
    rm -f "$caller.bak"
  done
  git rm -rq --ignore-unmatch .github/workflows/reusable-*.yaml .github/actions .github/scripts
  echo "Workflows now call $template at $sha; Renovate keeps that pin current."
fi

echo
if gcloud storage ls "gs://$project-terraform-state/root/default.tfstate" >/dev/null 2>&1; then
  echo 'infrastructure/root is already applied and its state is in the bucket; skipping.'
else
  echo 'Applying infrastructure/root with local state, then moving the state into its bucket...'
  (cd infrastructure/root && TF_VAR_github_provider_token="$github_token" TF_VAR_cloudflare_api_token="$cloudflare_token" make init)
fi

cat <<EOF

Done. Commit and push to main, and the first push deploys staging:

  git add -u && git commit -m 'chore: bootstrap' && git push

Use -u, not -A: everything written here is already tracked, so a file you saved a token in stays out of the commit.

Install the Settings app (https://github.com/apps/settings) so .github/settings.yml protects main.
EOF
if [ "$private" = true ]; then
  echo 'This repository is private: GitHub only protects main there on a paid plan. If you make it public, set private: false in .github/settings.yml first.'
fi
