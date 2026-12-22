# 1. Repository and toolchain

## Context

One repository holds a Go API, a React frontend, an OpenAPI contract, Terraform and CI. It has to build the same way on a laptop, in GitHub Actions and in a Claude Code cloud session.

## Decision

- **Manifests live with their code.** `services/backend/go.mod`, `services/frontend/package.json`, `packages/api/package.json` and the Terraform roots under `infrastructure/`. The root holds only `.moon/`, `.prototools` and release-please's `CHANGELOG.md`. Shared Go code would be a second module (`packages/go`) with a relative `replace`, never a root `go.mod`.
- **moon v2 runs every task.**
  - Projects are `services/*` and `packages/*` by folder, plus `root`, `infra-root`, `infra-env` and `deploy-{root,stag,prod}`.
  - `dependsOn` is declared by hand. A project is affected only when its own files change, so a task that must react to another project lists it in `inputs` (`project://packages/api`).
  - There is no sandbox and no remote cache.
  - `.prototools` is an input of every task, so a Go or Node bump rebuilds and retests everything.
  - `root:projects-covered` fails if a `services/*` or `packages/*` folder has no `moon.yml`.
- **`.prototools` pins every tool** (moon, Go, Node, npm, Terraform), for both CI and `proto install`. `root:go-version-sync` keeps `go.mod` in step with it, and the Dockerfile's `golang` image moves with both.
- **CI installs the toolchain uncached, then runs `moon setup`.** Both avoid `proto-shim: ... Permission denied`:
  - A restored cache loses the shim's executable bit.
  - moon installing its own proto while a task is already calling a shim races it.
- **`moon run :dev` runs the whole app locally:** root's Firestore emulator, `services/backend:dev` against it with `DEV_AUTH`, and `services/frontend:dev`, whose Vite server proxies `/api` the way the Worker does ([4](0004-frontend.md)).
- **Renovate is Mend's hosted app**, configured by `.github/renovate.json5`. It opens updates on Monday mornings and security updates at once.
  - It has its own GitHub identity, so its pull requests can be told apart from a person's, and it needs no token, workflow or GCP project. The price is that Mend can write to the repository, workflows included.
  - **Minor, patch and digest updates merge themselves.** Mend's `renovate-approve` app gives the required approval, and GitHub squash-merges once the checks pass. Each merge deploys to staging and joins the open release pull request, so production waits for that one merge ([6](0006-releases-and-deploys.md)).
  - **A person merges** majors, and anything in `.github` or `infrastructure`, because those run with production's credentials ([5](0005-ci.md)).
  - A release has to be three days old, or seven for npm. Nobody reads these updates before staging, so the wait is what gives others time to report a malicious one. Security updates don't wait, nor do Docker images without a release date Renovate can read, which includes both base images.
  - It opens one grouped `build(deps):` PR per area: `backend-deps`, `frontend-deps`, `infrastructure-deps` and `ci-deps`.
  - A Go update moves `go.mod`'s `go` line and `.prototools` together, because `root:go-version-sync` fails otherwise. By default Renovate would leave `go.mod` alone.
  - A pin no package manager covers has a `# renovate:` comment on the line above.
  - Dependabot alerts stay on, because Renovate reads them. Its own pull requests are off.

## Consequences

- A tool bump is one line. Go is three files in one PR.
- `inputs` must be complete: a missing one under-tests silently.
- A new folder under `services/` or `packages/` needs a `moon.yml`.
