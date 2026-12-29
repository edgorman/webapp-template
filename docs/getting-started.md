# Getting started

From **Use this template** to a deployed staging site in about fifteen minutes, most of it spent creating three credentials.

## 1. Run it locally (2 minutes)

You need [proto](https://moonrepo.dev/proto) and the [gcloud CLI](https://cloud.google.com/sdk/docs/install) with Java 21 or later, for the Firestore emulator.

```sh
export MOON_BUILTIN_REGISTRY_NAMESPACE=titon PROTO_BUILTIN_REGISTRY_NAMESPACE=titon
proto install       # the pinned Go, Node, Terraform and moon
moon run :dev       # Firestore emulator, backend on :8080, frontend on :5173
```

The `export` is needed until moon looks for its plugins at [their new address](https://moonrepo.dev/blog/titon-github-rename) by default.

Open <http://localhost:5173>. Without `VITE_GOOGLE_CLIENT_ID`, the account panel offers **Sign in as a developer**, which the local backend accepts. Your data lives in the emulator and is gone when you stop it.

## 2. Deploy it (about 13 minutes)

You need `gh`, `gcloud`, `terraform`, `jq` and `make`, signed in with `gh auth login`, `gcloud auth login` and `gcloud auth application-default login`. You also need a Cloudflare account, with a workers.dev subdomain if you won't use a domain (Cloudflare dashboard, **Workers & Pages**), and a GCP billing account if the project doesn't exist yet.

From your new repository's root:

```sh
./infrastructure/bootstrap.sh
```

The script asks for the project, region, names and an optional domain. If the project doesn't exist, it creates it and links billing. It then prints a link for each of the three credentials it needs:

| Credential | Where | Kept in |
| --- | --- | --- |
| Google OAuth client id | Google Cloud console, **Auth clients** | `infrastructure/config/root/terraform.tfvars` (not a secret) |
| GitHub fine-grained token | GitHub, **Personal access tokens** | Secret Manager |
| Cloudflare API token | Cloudflare, **API tokens** | Secret Manager |

The script then:

1. Writes `infrastructure/config/*`, `.github/settings.yml` and `CODEOWNERS`.
2. Applies `infrastructure/root` with local state, then moves the state into the bucket it created ([7](decisions/0007-infrastructure.md)).

Commit and push the result with `git add -u`, as the script prints. Everything it writes is already tracked, so a file you saved a token in stays out of the commit. The push applies staging's infrastructure, deploys both services and runs the smoke test. On a private repository, protecting `main` needs a paid GitHub plan ([5](decisions/0005-ci.md)).

Then install three GitHub apps, choosing **Only select repositories** and this repository each time:

| App | What it does |
| --- | --- |
| [Settings](https://github.com/apps/settings) | Applies `.github/settings.yml`, which protects `main` |
| [Renovate](https://github.com/apps/renovate) | Opens dependency updates ([1](decisions/0001-repository-and-toolchain.md)) |
| [Renovate Approve](https://github.com/apps/renovate-approve) | Approves the updates Renovate may merge by itself |

Every pull request needs an approval from someone other than its author. Working alone, merge your own with the admin override. When someone joins, give them write access and add a second person to `.github/CODEOWNERS`.

## 3. Ship to production

Merging to `main` keeps staging current and keeps a release PR open. Merging that PR tags a release and promotes the same images and bundle to production ([6](decisions/0006-releases-and-deploys.md)).

A PR that changes infrastructure holds the `infrastructure / applied` check until an admin comments `/apply`, which applies root and then staging. The release PR does the same for production, so its infrastructure is applied before the release is tagged ([5](decisions/0005-ci.md)).

## 4. Make it yours

- **Add a resource.** Declare its schemas and paths in `packages/api/openapi.yaml`, run `moon run packages/api:generate`, then write each layer the way `note` does:
  - `services/backend/internal`: `entity/note.go` and its lines in `entity/access.go`; `repository/note.go` and `repository/firestore/note.go`, each with its line in the `repositories.go` beside it; `service/note.go`; and its routes in `service/routes_test.go`.
  - `services/*/features`: its rules as scenarios, in the service that enforces each, agreed before the code is written ([8](decisions/0008-behaviour-contract.md)).
  - `services/frontend`: the calls in `src/lib/api.ts`, the pages in `src/pages`, the routes in `src/App.tsx`, the link in `src/components/AccountPanel.tsx`, and the `resources` list in `worker/index.js`.
  - `infrastructure/env/firestore.tf`: an index for each query that filters and sorts.
- **Remove notes.** Delete the same files and lines. The compiler and `tsc` find what's left.
- **Add a Cloud Run service.** Add a line to `infrastructure/env/services.auto.tfvars.json` and a binary under `services/backend/cmd/`, and draw it in the README's diagram.
