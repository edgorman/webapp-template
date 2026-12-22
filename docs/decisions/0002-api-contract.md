# 2. The API contract

## Context

The backend and frontend speak REST/JSON. Hand-written routes, types and clients on each side would agree only by convention.

## Decision

- **`packages/api/openapi.yaml` is the only place a route, parameter, body or status is declared.**
  - `oapi-codegen` (a `go tool` in `services/backend/go.mod`) generates `services/backend/internal/api`: the models, a `ServerInterface` and the embedded spec.
  - `openapi-typescript` (pinned in `packages/api`, which needs the TypeScript 5 compiler API) generates `services/frontend/src/gen`, and `openapi-fetch` makes typed calls.
  - Both outputs are committed and never hand-edited. `moon run packages/api:generate` rewrites them, and `packages/api:drift` fails on any difference.
- **No hand-written wire types.** `root:wire-types` fails on an `export interface` in `api.ts` or a `json:"..."` tag in `internal/service`.
- **Each operation's `security` decides authentication**, read from the embedded spec at startup:
  - None: no credential is looked at.
  - `- {}` alongside a scheme: a credential is verified if one is sent.
  - A scheme alone: a verified caller is required.

  Each secured operation lists `bearerAuth` and `cookieAuth` as alternatives: the browser holds a session cookie ([3](0003-backend.md)), and scripts send a token. `TestRouteAuthModes` lists every route.
- **Response properties.** A property the server always sends is `required`. An optional one means "absent" differs from "empty" (`UpdateCurrentUserRequest.username`), and becomes a pointer in Go.
- **Errors and types.** Every non-2xx response is `ErrorResponse`. Closed sets are `enum`s, and timestamps are `date-time`.
- **Wire changes are additive.** A release deploys the backend before the frontend ([6](0006-releases-and-deploys.md)), so for a moment a new backend serves the old bundle.
  - Unknown request fields are ignored.
  - `api-breaking` runs `oasdiff` against `origin/main`'s spec. A deliberate break is marked `!` or `BREAKING CHANGE:`, which skips the check and bumps major.
- **Only the contract is generated.** Everything behind it (entity, access, repository, handlers, pages, Worker previews, indexes) is ordinary code, with `note` as the example to follow. A generator for whole resources was tried and removed: it was twice the size of the one resource it wrote, and its output couldn't be edited.

## Consequences

Every API change starts in `openapi.yaml`, followed by `generate`, and commits the generated code with it. The compiler and `tsc` reject a route either side gets wrong.
