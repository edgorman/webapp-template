---
name: steward
description: This repo's conventions for driving a pull request to green - what each required check means, how to reproduce it locally, and which failures need the user. Use when watching, fixing CI on, or answering review on a PR in this repository.
---

# Stewarding a PR in this repo

Rules live in the root `AGENTS.md` and their reasoning in `docs/decisions/`; this is only what to do. CI: `0005-ci.md`. Wire contract: `0002-api-contract.md`. Business rules: `0008-behaviour-contract.md`.

## Before any push

Run what CI runs, from the repo root, against `origin/main` (`git fetch origin main` first):

```text
API_BREAKING=skip moon ci --base origin/main
moon ci --base origin/main packages/api:breaking
```

`moon ci` runs only what the diff affects, so a clean run on an untouched project proves nothing about it. In a cloud session two targets cannot run: `:validate` (`terraform init` needs `registry.terraform.io`) and `services/backend:image` (no Docker daemon). For those, read the CI log.

## Required checks

Six checks are required (`.github/settings.yml`): `ci` and `infrastructure` from `.github/workflows/pull-request.yaml`, `infrastructure / applied`, and `pr-title`, `api-breaking` and `behaviour-change` from `.github/workflows/conventions.yaml`. `ci` runs every affected moon task and ends with a summary of which failed.

| Check | What a failure means | Fix |
|---|---|---|
| `ci` → `:format` | `gofmt` or `terraform fmt` | `gofmt -w`, `terraform fmt -recursive infrastructure`. The PostToolUse hook already formats `.go` on edit |
| `ci` → `:lint`/`:vet`/`:typecheck`/`:build` | oxlint, `go vet`, `tsc`, `vite build` | Fix the code |
| `ci` → `:validate` | `terraform validate` | Fix the HCL. You can't reproduce it locally, so read the log |
| `ci` → `root:wire-types` | An `export interface` in `services/frontend/src/lib/api.ts`, or a `json:"..."` tag in `services/backend/internal/service` | Use the generated type from `src/gen` / `internal/api`. If the type doesn't exist yet, add the schema to `packages/api/openapi.yaml` |
| `ci` → `root:projects-covered` | A `services/*` or `packages/*` folder has no `moon.yml` | Add one, modelled on a sibling |
| `ci` → `root:markdown-lint` | A Markdown file breaks a markdownlint rule (`.markdownlint-cli2.jsonc`) | Run `npx markdownlint-cli2 "**/*.md"` and fix what it prints |
| `ci` → `root:decision-links` | A Markdown file links a `docs/decisions/NNNN-*.md` that doesn't exist | Fix the link; the records are listed at the top of `AGENTS.md` |
| `ci` → `root:go-version-sync` | `.prototools`'s `go` pin and `services/backend/go.mod`'s `go` line differ | Change both. Also bump `FROM golang:X-alpine` in `services/backend/Dockerfile` |
| `ci` → `:test` | `go test` or Vitest | A real failure. Root-cause it. If a scenario failed (`TestFeatures`, `TestEmulatorFeatures` or Vitest's `features` project), the code breaks a business rule: fix the code, not the scenario |
| `ci` → `services/backend:image` | The Docker build | Usually a Go version or a file missing from the build context |
| `ci` → `packages/api:drift` | Generated output doesn't match `packages/api/openapi.yaml` | `moon run packages/api:generate`, then commit what it changed: `services/backend/internal/api` and `services/frontend/src/gen`. **Never hand-edit either** |
| `pr-title` | The PR title isn't a Conventional Commit: `type(scope)?!?: description`, type one of `feat`, `fix`, `build`, `chore`, `ci`, `docs`, `perf`, `refactor`, `revert`, `style`, `test` (root `AGENTS.md`) | Edit the title. The check reruns on the edit, no push needed |
| `api-breaking` → `packages/api:breaking` | `oasdiff` against `origin/main`'s spec found a wire break (a property or route removed, a type changed, ...) | Make the change additive (see `docs/decisions/0002-api-contract.md`). If the break is deliberate, ask the user: marking the PR breaking (`!` in the title or a `BREAKING CHANGE:` footer in the body) skips the check and bumps major. Local repro: `moon run packages/api:breaking` |
| `behaviour-change` | The diff edits or removes a line in `services/*/features` or `features_test.go` | Put the line back, or ask the user whether the rule should change. Only once they agree, add a `Behaviour-Change: <rule ID> <why>` line to the PR body. The check reruns on the edit. Local repro: `git diff -b --merge-base origin/main -- ':(glob)services/*/features/**' 'services/*features_test.go'` |
| `infrastructure` | `moon query affected` failed because a `moon.yml` is invalid (`MOON_BASE=origin/main moon query affected` reproduces it), or `terraform init/plan` with real credentials failed | See below |
| `infrastructure / applied` | `pending` ("Planned: comment /apply"): the plan has changes nobody has applied. `failure`: the apply failed | The user comments `/apply`; it is not yours to comment. After a failure, fix the cause, push, and tell the user to comment again |

**`scan` is advisory.** It isn't a required check, but it starts from no findings, so a red one is new. Fix what the diff caused, and mention anything else in the PR (`docs/decisions/0005-ci.md`).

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
- **Approval**: one is required, plus a code owner's for what `.github/CODEOWNERS` lists. A push dismisses it (`docs/decisions/0005-ci.md`). Never approve or merge: a person does.
- **`required_conversation_resolution`**: resolve every thread you've addressed, and reply on any you're not changing.

## Dependency PRs

`build(deps)` PRs come from Mend's Renovate app, grouped per area (`backend-deps`, `frontend-deps`, `infrastructure-deps`, `ci-deps`). Minor, patch and digest updates merge themselves once green, unless they touch `.github` or `infrastructure`; the rest wait for a person (`docs/decisions/0001-repository-and-toolchain.md`). One that is still open has usually failed a check:

- Go: if the bump moves `go.mod`'s `go` line, `root:go-version-sync` fails. Bump `.prototools` and the `Dockerfile` image in the same PR. Then run `moon run packages/api:generate` and commit the output: a new Go can compress the spec embedded in `api.gen.go` differently, which fails `packages/api:drift`.
- `oapi-codegen` (a `go tool` in `go.mod`) or `openapi-typescript` (`packages/api/package.json`): run `moon run packages/api:generate` and commit the output, or `packages/api:drift` fails.
- Terraform providers: the plan comment is the review. Read it for unexpected changes.
- A pin carrying a `# renovate:` comment is bumped by Renovate's regex manager; keep the comment on the line above when you edit it.

## Never

- Hand-edit `internal/api` or `src/gen`.
- Skip, disable or loosen a test or check to get green, including editing a scenario to match the code, or `root:wire-types`'s grep or a task's `inputs` to dodge a failure.
- Add a `CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md`. Any one of them makes Claude Code stop loading `AGENTS.md`.
- Put a manifest (`go.mod`, `package.json`, ...) at the repository root.
