# webapp-template

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](services/backend)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](services/frontend)
[![Vite](https://img.shields.io/badge/Vite-646CFF?logo=vite&logoColor=white)](services/frontend)
[![OpenAPI](https://img.shields.io/badge/OpenAPI-3.0-6BA539?logo=openapiinitiative&logoColor=white)](packages/api)
[![Terraform](https://img.shields.io/badge/Terraform-1.17-844FBA?logo=terraform&logoColor=white)](infrastructure)
[![Cloud Run](https://img.shields.io/badge/GCP-Cloud_Run-4285F4?logo=googlecloud&logoColor=white)](infrastructure)
[![Cloudflare Workers](https://img.shields.io/badge/Cloudflare-Workers-F38020?logo=cloudflare&logoColor=white)](infrastructure)
[![moon](https://img.shields.io/badge/moon-2.6-6F53F3)](https://moonrepo.dev)

A GitHub template for a cloud-deployed full-stack web app, from a blog to a small business: a trunk-based monorepo with CI/CD and infrastructure-as-code already wired up, sign-in and profiles, and one example resource (`notes`) to copy, with its API types generated from the OpenAPI spec.

**Starting a new project?** Click **Use this template**, then follow [getting started](docs/getting-started.md): `moon run :dev` locally, and `./infrastructure/bootstrap.sh` to deploy. Until you bootstrap, a new repository runs only the PR checks.

## Architecture

```mermaid
flowchart LR
  browser(["Browser"])
  subgraph cloudflare["Cloudflare"]
    worker["Worker (services/frontend)<br/>SPA, link previews, sitemap,<br/>rate limits"]
  end
  subgraph gcp["GCP project, holding every environment"]
    backend["Cloud Run: backend-{env}<br/>(services/backend/cmd/backend)"]
    firestore[("Firestore<br/>users, usernames, notes")]
  end
  ci["GitHub Actions"]
  browser -->|"/, /note/:id, /api/*"| worker
  worker -->|"/api/* signed as worker-{env}"| backend
  backend --> firestore
  ci -.->|"deploy via Workload Identity"| gcp
  ci -.->|"wrangler deploy"| cloudflare
```

## What's in here

| Path | What |
| --- | --- |
| `services/backend` | Go API (Firestore, Google sign-in), shipped as a container to GCP Cloud Run |
| `services/frontend` | Vite/React single-page app on a Cloudflare Worker, which is also the API's only ingress |
| `packages/api` | OpenAPI contract; `moon run packages/api:generate` writes the Go server interface and the TypeScript types |
| `infrastructure` | Terraform for the shared root, staging and prod environments (GCP, Cloudflare, GitHub) |
| `.github` | Workflows and composite actions: PR checks, staging deploy on merge, release PR and promotion to prod |
| `docs/decisions` | Why things are the way they are |

Every merge to `main` deploys to staging, except release-please's release PR: merging that cuts a production release from what staging already ran. Infrastructure is applied by an admin commenting `/apply` on the PR that changes it, and on the release PR for production. Nothing is ever applied or deployed by hand.

## Developing with moon

Rules and local setup are in [`AGENTS.md`](AGENTS.md).

[moon](https://moonrepo.dev) runs every task, and [proto](https://moonrepo.dev/proto) pins the toolchain (`.prototools`: Go, Node, npm, Terraform, moon itself).

```sh
proto install                                   # install the pinned toolchain

moon run services/backend:test                  # one task in one project
moon run :lint                                  # one task across every project
moon ci --base origin/main                      # everything your branch affects - what CI runs on a PR
moon run :dev                                   # the whole app locally, on http://localhost:5173

moon query projects                             # list projects
moon project services/backend                   # list a project's tasks
```

Each project's tasks live in its `moon.yml` (e.g. `services/backend/moon.yml`). If you change `packages/api/openapi.yaml`, regenerate with `moon run packages/api:generate` and commit the output alongside it.

## Contributing and licence

See [`CONTRIBUTING.md`](.github/CONTRIBUTING.md) and the [code of conduct](.github/CODE_OF_CONDUCT.md).

The code in this repository is [MIT-licensed](LICENSE).
