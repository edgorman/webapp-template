# 1. Repository and toolchain

## Context

One repository holds a Go API, a React frontend, an OpenAPI contract, Terraform and CI. It has to build the same way on a laptop, in GitHub Actions and in a Claude Code cloud session.

## Decision

- **Manifests live with their code.** `services/backend/go.mod`, `services/frontend/package.json`, `packages/api/package.json` and the Terraform roots under `infrastructure/`. The root holds only `.moon/`, `.prototools` and release-please's `CHANGELOG.md`. Shared Go code would be a second module (`packages/go`) with a relative `replace`, never a root `go.mod`.
- **moon v2 runs every task.**
  - Projects are `services/*` and `packages/*` by folder, plus `root`, `infra-root`, `infra-env` and `deploy-{root,staging,prod}`.
  - `dependsOn` is declared by hand. A project is affected only when its own files change, so a task that must react to another project lists it in `inputs` (`project://packages/api`).
  - There is no sandbox and no remote cache.
  - `root:projects-covered` fails if a `services/*` or `packages/*` folder has no `moon.yml`.
- **`.prototools` pins every tool** (moon, Go, Node, npm, Terraform), for both CI and `proto install`. `root:go-version-sync` keeps `go.mod` in step with it, and the Dockerfile's `golang` image moves with both.
- **CI installs the toolchain uncached, then runs `moon setup`.** Both avoid `proto-shim: ... Permission denied`:
  - A restored cache loses the shim's executable bit.
  - moon installing its own proto while a task is already calling a shim races it.
- **`moon run :dev` runs the whole app locally:** root's Firestore emulator, `services/backend:dev` against it with `DEV_AUTH`, and `services/frontend:dev`, whose Vite server proxies `/api` the way the Worker does ([4](0004-frontend.md)).
- **The README's architecture diagram is generated** by `resourcegen` from `infrastructure/env/services.auto.tfvars.json` and the spec's resources ([2](0002-api-contract.md)), so `api-drift` fails when it falls behind.
- **Renovate runs from `renovate.yaml`** with the GitHub PAT, weekly.
  - It opens one grouped `build(deps):` PR per area: `backend-deps`, `frontend-deps`, `infrastructure-deps` and `ci-deps`.
  - A pin no package manager covers has a `# renovate:` comment on the line above.
  - Dependabot alerts stay on; its version updates are off.

## Consequences

- A tool bump is one line. Go is three files in one PR.
- `inputs` must be complete: a missing one under-tests silently.
- A new folder under `services/` or `packages/` needs a `moon.yml`.
