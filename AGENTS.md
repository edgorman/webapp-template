# AGENTS.md

Rules for coding agents and contributors. The reasons behind them are in [`docs/decisions/`](docs/decisions):

1. [Repository and toolchain](docs/decisions/0001-repository-and-toolchain.md)
2. [The API contract](docs/decisions/0002-api-contract.md)
3. [The backend](docs/decisions/0003-backend.md)
4. [The frontend](docs/decisions/0004-frontend.md)
5. [Pull request checks](docs/decisions/0005-ci.md)
6. [Releases and deploys](docs/decisions/0006-releases-and-deploys.md)
7. [Infrastructure](docs/decisions/0007-infrastructure.md)
8. [The behaviour contract](docs/decisions/0008-behaviour-contract.md)

Claude Code loads this file through its `agents-md` plugin, but only while the repository has no `CLAUDE.md`.

## Structure

| Path | What it holds |
| --- | --- |
| `services/backend` | Go API on Cloud Run: `cmd/` and `internal/{entity,repository,service}` |
| `services/frontend` | Vite/React app on a Cloudflare Worker with static assets |
| `services/*/features` | The business rules each service enforces, as scenarios its tests run |
| `packages/api` | `openapi.yaml`, the contract both services generate from |
| `infrastructure` | Terraform: `root` once per app, `env` once per environment, `config/` per root; `bootstrap.sh` |
| `.github` | Workflows, composite actions, `settings.yml` (branch protection) |
| `docs/decisions` | The decision records |

## Commands

```sh
proto install                                   # pinned toolchain
moon ci --base origin/main                      # what CI runs on this branch
moon run packages/api:generate                  # after editing openapi.yaml
moon run :dev                                   # emulator, backend and frontend on http://localhost:5173

# The local backend accepts the token "dev" (for curl, or the app's developer sign-in). Set
# VITE_GOOGLE_CLIENT_ID and GOOGLE_CLIENT_ID to the app's OAuth client to sign in with Google too.
curl -X POST localhost:5173/api/session -H 'content-type: application/json' -d '{"idToken":"dev"}' -c jar
```

Without `moon`: `go test ./... && go vet ./... && gofmt -l .` in `services/backend`, `npm test && npm run lint && npm run build` in `services/frontend`, `terraform fmt -check -recursive infrastructure`.

In a Claude Code cloud session, `.claude/hooks/session-start.sh` installs the toolchain. `infra-*:validate` (no Terraform registry) and `services/backend:image` (no Docker) can't run there.

## Rules

- Never apply or deploy by hand (`terraform apply`, `gcloud run deploy`, `wrangler`). The workflows do it, and `.claude/settings.json` denies them. The one exception is `infrastructure/bootstrap.sh` ([7](docs/decisions/0007-infrastructure.md)).
- Declare routes and wire shapes only in `packages/api/openapi.yaml`. Never hand-edit `services/backend/internal/api` or `services/frontend/src/gen`; regenerate them and commit them with the spec ([2](docs/decisions/0002-api-contract.md)).
- Business rules are the scenarios in `services/*/features`, each in the service that enforces it. Write a new rule's scenario first and agree it with the user. Never change an existing one to make code pass; a rule the user wants changed needs a `Behaviour-Change:` line in the pull request body ([8](docs/decisions/0008-behaviour-contract.md)).
- Write no wire types by hand: no `export interface` in `api.ts`, and no `json:"..."` tags in `internal/service`.
- Keep wire changes additive unless the pull request is marked breaking ([2](docs/decisions/0002-api-contract.md)).
- Add a resource by declaring it in `openapi.yaml`, generating the types, then writing each layer by hand the way `note` does ([getting started](docs/getting-started.md#4-make-it-yours) lists the files). Every resource action needs a line in `services/backend/internal/entity/access.go` ([3](docs/decisions/0003-backend.md)).
- Update the README's architecture diagram when you add a service or a Firestore collection.
- The browser reaches the backend only through the Worker's `/api`. Never make Cloud Run public or add CORS ([4](docs/decisions/0004-frontend.md)).
- Never rebuild for production; promote the commit's artifact ([6](docs/decisions/0006-releases-and-deploys.md)).
- Keep manifests with their code, never at the repository root ([1](docs/decisions/0001-repository-and-toolchain.md)).
- Never add a `CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`. Any one of them makes Claude Code ignore this file.
- Docs and comments describe the repository as it is, never how it was or what a change did.
- Comments state only what the code can't, in a line, and cite a record where one applies. A new decision gets a short record, and a changed decision is edited in its record.

## Pull requests

- Every PR title is a [Conventional Commit](https://www.conventionalcommits.org/en/v1.0.0/) subject, `type(scope)?: description`. `pr-title` enforces it, and the squash-merged subject drives release-please:
  - `feat` bumps minor.
  - `fix`, `perf`, `revert`, `build`, `chore`, `ci`, `docs` and `refactor` bump patch.
  - `style` and `test` don't release on their own.
  - `!` or a `BREAKING CHANGE:` footer bumps major.

## Claude Code

- `.claude/settings.json` enables the `ponytail`, `code-simplifier`, `feature-dev` and `google-cloud-developer` plugins.
- `.claude/skills/` has `implement-issue` (an issue to an open PR) and `steward` (a PR to green).
