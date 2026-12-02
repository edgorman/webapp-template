# webapp-template

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)](services/backend)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](services/frontend)
[![Vite](https://img.shields.io/badge/Vite-646CFF?logo=vite&logoColor=white)](services/frontend)
[![OpenAPI](https://img.shields.io/badge/OpenAPI-3.0-6BA539?logo=openapiinitiative&logoColor=white)](packages/api)
[![Terraform](https://img.shields.io/badge/Terraform-1.15-844FBA?logo=terraform&logoColor=white)](infrastructure)
[![Cloud Run](https://img.shields.io/badge/GCP-Cloud_Run-4285F4?logo=googlecloud&logoColor=white)](infrastructure)
[![Cloudflare Workers](https://img.shields.io/badge/Cloudflare-Workers-F38020?logo=cloudflare&logoColor=white)](infrastructure)
[![moon](https://img.shields.io/badge/moon-2.5-6F53F3)](https://moonrepo.dev)

A GitHub template for a small, cloud-deployed full-stack web app: a trunk-based monorepo with CI/CD and infrastructure-as-code already wired up, and services stripped down to sign-in, profiles and one example resource (`notes`) to copy or delete.

**Starting a new project?** Click **Use this template**, then follow the bootstrap in [`docs/decisions/0007-infrastructure.md`](docs/decisions/0007-infrastructure.md). Until then, a new repository runs only the PR checks.

## What's in here

| Path | What |
| --- | --- |
| `services/backend` | Go API (Firestore, Google sign-in), shipped as a container to GCP Cloud Run |
| `services/frontend` | Vite/React single-page app, deployed to Cloudflare Workers as static assets |
| `packages/api` | OpenAPI API contract; `moon run packages/api:generate` writes the Go server code and the TypeScript types |
| `infrastructure` | Terraform for the shared root, staging and prod environments (GCP, Cloudflare, GitHub) |
| `.github` | Workflows and composite actions: PR checks, staging deploy on merge, release PR and promotion to prod |
| `docs/decisions` | Why things are the way they are |

Every merge to `main` deploys to staging; production releases are cut by merging release-please's release PR. Nothing is ever applied or deployed by hand.

## Developing with moon

Rules and local setup are in [`AGENTS.md`](AGENTS.md).

[moon](https://moonrepo.dev) runs every task, and [proto](https://moonrepo.dev/proto) pins the toolchain (`.prototools`: Go, Node, npm, Terraform, moon itself).

```sh
proto install                                   # install the pinned toolchain

moon run services/frontend:dev                  # frontend dev server
moon run services/backend:dev-local             # backend on :8080 against the Firestore emulator, no GCP needed

moon run services/backend:test                  # one task in one project
moon run :lint                                  # one task across every project
moon ci --base origin/main                      # everything your branch affects - what CI runs on a PR

moon query projects                             # list projects
moon project services/backend                   # list a project's tasks
```

Each project's tasks live in its `moon.yml` (e.g. `services/backend/moon.yml`). If you change `packages/api/openapi.yaml`, regenerate with `moon run packages/api:generate` and commit the output alongside it.

## Contributing and licence

See [`CONTRIBUTING.md`](.github/CONTRIBUTING.md) and the [code of conduct](.github/CODE_OF_CONDUCT.md).

The code in this repository is [MIT-licensed](LICENSE).
