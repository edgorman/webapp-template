---
name: steward
description: This repo's conventions for driving a pull request to green - what each required check means, how to reproduce it locally, and which failures need the user. Use when watching, fixing CI on, or answering review on a PR in this repository.
---

# Stewarding a PR in this repo

Rules live in the root `AGENTS.md` and their reasoning in `docs/decisions/`; this is only what to do. CI: `0005-ci.md`. Wire contract: `0002-api-contract.md`.

## Before any push

Run what CI runs, from the repo root, against `origin/main` (`git fetch origin main` first):

```text
moon ci --base origin/main :format :lint :vet :typecheck :build root:wire-types root:projects-covered root:go-version-sync root:decision-links root:markdown-lint
moon ci --base origin/main :test
moon ci --base origin/main packages/api:drift
moon ci --base origin/main packages/api:breaking
```

`moon ci` runs only what the diff affects, so a clean run on an untouched project proves nothing about it. In a cloud session two targets cannot run: `:validate` (`terraform init` needs `registry.terraform.io`) and `services/backend:image` (no Docker daemon). For those, read the CI log.

## Required checks

Four checks are required (`.github/settings.yml`): `pull-request / required`, the last job of `.github/workflows/reusable-pull-request.yaml`, `infrastructure / applied`, and `conventions / pr-title` and `conventions / api-breaking` from `.github/workflows/reusable-conventions.yaml`. `required` fails only when a job before it (`lint-check`, `test`, `api-drift`, `infrastructure-*`) failed or was cancelled; a job its `if:` skips reports "skipped", which counts as passing. Read the failing job's own log, not `required`'s.

| Check | What a failure means | Fix |
|---|---|---|
| `lint-check` → `:format` | `gofmt` or `terraform fmt` | `gofmt -w`, `terraform fmt -recursive infrastructure`. The PostToolUse hook already formats `.go` on edit |
| `lint-check` → `:lint`/`:vet`/`:typecheck`/`:build` | oxlint, `go vet`, `tsc`, `vite build` | Fix the code |
| `lint-check` → `:validate` | `terraform validate` | Fix the HCL. You can't reproduce it locally, so read the log |
| `lint-check` → `root:wire-types` | An `export interface` in `services/frontend/src/lib/api.ts`, or a `json:"..."` tag in `services/backend/internal/service` | Use the generated type from `src/gen` / `internal/api`. If the type doesn't exist yet, add the schema to `packages/api/openapi.yaml` |
| `lint-check` → `root:projects-covered` | A `services/*` or `packages/*` folder has no `moon.yml` | Add one, modelled on a sibling |
| `lint-check` → `root:markdown-lint` | A Markdown file breaks a markdownlint rule (`.markdownlint-cli2.jsonc`) | Run `npx markdownlint-cli2 "**/*.md"` and fix what it prints |
| `lint-check` → `root:decision-links` | A Markdown file links a `docs/decisions/NNNN-*.md` that doesn't exist | Fix the link; the records are listed at the top of `AGENTS.md` |
| `lint-check` → `root:go-version-sync` | `.prototools`'s `go` pin and `services/backend/go.mod`'s `go` line differ | Change both. Also bump `FROM golang:X-alpine` in `services/backend/Dockerfile` |
| `test` → `:test` | `go test` or Vitest | A real failure. Root-cause it |
| `test` → `services/backend:image` | The Docker build | Usually a Go version or a file missing from the build context |
| `api-drift` | Generated output doesn't match `packages/api/openapi.yaml` or `infrastructure/env/services.auto.tfvars.json` | `moon run packages/api:generate`, then commit what it changed: `services/backend/internal/api`, `internal/**/*_gen.go`, `services/frontend/src/gen`, `infrastructure/env/firestore_indexes.auto.tfvars.json` and the README diagram. **Never hand-edit any of them** |
| `pr-title` | The PR title isn't a Conventional Commit: `type(scope)?!?: description`, type one of `feat`, `fix`, `build`, `chore`, `ci`, `docs`, `perf`, `refactor`, `revert`, `style`, `test` (root `AGENTS.md`) | Edit the title. The check reruns on the edit, no push needed |
| `api-breaking` → `packages/api:breaking` | `oasdiff` against `origin/main`'s spec found a wire break (a property or route removed, a type changed, ...) | Make the change additive (see `docs/decisions/0002-api-contract.md`). If the break is deliberate, ask the user: marking the PR breaking (`!` in the title or a `BREAKING CHANGE:` footer in the body) skips the check and bumps major. Local repro: `moon run packages/api:breaking` |
| `changed` | `moon query affected` failed | A `moon.yml` is invalid. `MOON_BASE=origin/main moon query affected` reproduces it |
| `infrastructure-{root,stag,prod}` | `terraform init/fmt/validate/plan` with real credentials | See below |
| `infrastructure / applied` | `pending` ("Planned: comment /apply"): the plan has changes nobody has applied. `failure`: the apply failed | The user comments `/apply`; it is not yours to comment. After a failure, fix the cause, push, and tell the user to comment again |

**The `security.yaml` scanners are advisory.** They never fail a run and are not required checks. Read their job summaries (and warning annotations) for what they found, and mention anything relevant to the diff in the PR; don't treat a finding as a CI failure (`docs/decisions/0005-ci.md`).

**Toolchain errors are not test failures.** `proto-shim: ... Permission denied (os error 13)` is the known toolchain bug that `cache: false` and `moon setup` work around in every job (`docs/decisions/0001-repository-and-toolchain.md`). If it shows up anyway, it failed before any task ran, so one re-run is allowed.

## Infrastructure plans

The plan job posts its output as a PR comment. Read it:

- Check that every change in the plan is one the diff meant. Flag any `destroy` or `replace` to the user, even when CI is green.
- `fmt`/`validate` errors: fix them.
- Plan errors (permissions, API not enabled, provider errors, state): stop and comment on the PR with the error. These need the user.
- **Never** run `terraform apply`, `gcloud run deploy`, `wrangler` or anything else that mutates an environment. `.claude/settings.json` denies them anyway.
- A PR with infrastructure changes waits on `infrastructure / applied`. Say in the PR body that the user must comment `/apply`; on the release PR it applies prod.

## Branch and merge rules

- **Title**: a Conventional Commit (`feat(backend): ...`, `fix(ci): ...`). PRs are squash-merged with the PR title as the commit subject, and versioning is computed from that subject. Fix a non-conforming title on a PR you opened.
- **Body**: follow `.github/PULL_REQUEST_TEMPLATE.md` (Summary, `Closes #`, Area checkboxes, Testing).
- **`strict: true`**: the branch must be up to date with `main`. When it's behind, merge `origin/main` in. Never rebase or force-push; `allow_force_pushes: false` and squash merge keep `main` linear anyway.
- **Approval**: one code-owner approval (see `.github/CODEOWNERS`), and `dismiss_stale_reviews` is on, so any push drops it. Don't hold back a needed fix because of this. Once CI is green with no open threads, the PR is waiting on the owner and nothing else is yours to do.
- **`mergeable_state: blocked` on a green PR is expected.** Claude Code pushes and opens PRs as the repository owner, and GitHub never lets an author approve their own PR, so the owner merges with the admin override (`enforce_admins: false`). Don't investigate it, and never propose dropping `required_pull_request_reviews`.
- **`required_conversation_resolution`**: resolve every thread you've addressed, and reply on any you're not changing.

## Dependency PRs

`build(deps)` PRs come from self-hosted Renovate, grouped per area (`backend-deps`, `frontend-deps`, `infrastructure-deps`, `ci-deps`):

- Go: if the bump moves `go.mod`'s `go` line, `root:go-version-sync` fails. Bump `.prototools` and the `Dockerfile` image in the same PR. Then run `moon run packages/api:generate` and commit the output: a new Go can compress the spec embedded in `api.gen.go` differently, which fails `api-drift`.
- `oapi-codegen` (a `go tool` in `go.mod`) or `openapi-typescript` (`packages/api/package.json`): run `moon run packages/api:generate` and commit the output, or `api-drift` fails.
- Terraform providers: the plan comment is the review. Read it for unexpected changes.
- A pin carrying a `# renovate:` comment is bumped by Renovate's regex manager; keep the comment on the line above when you edit it.

## Never

- Hand-edit `internal/api` or `src/gen`.
- Skip, disable or loosen a test or check to get green, including editing `root:wire-types`'s grep or a task's `inputs` to dodge a failure.
- Add a `CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`. Any one of them makes Claude Code stop loading `AGENTS.md`.
- Put a manifest (`go.mod`, `package.json`, ...) at the repository root.
