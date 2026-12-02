# 3. The backend

## Context

The API is small and has one example resource, `notes`, which is meant to be copied. It has to stay safe by default as resources are added, and run cheaply on Cloud Run.

## Decision

- **Layout.**
  - `cmd/<binary>` reads configuration and wires the adapters.
  - `internal/entity` holds types and rules, with no I/O.
  - `internal/repository` holds the interfaces plus the `firestore`, `google` and `devauth` adapters.
  - `internal/service` is the HTTP layer.

  Dependencies point inward; only `cmd` knows the concrete adapters.
- **Access is one table** (`internal/entity/access.go`).
  - Each (resource, action) pair is `public` (anyone) or `private` (the owner). A pair the table doesn't list is refused, and there are no roles.
  - A note's read access is its `visibility`, and anything unrecognised reads as private.
  - A refused read is a `404`, so a private note's existence is never confirmed. Only a visible note can produce a `403`.
- **Validation lives on the entities.** Setters trim and check each field; repositories call `Validate` before every write.
  - Usernames are generated at first sign-in (three random words) and are unique through a reservation document keyed by the case-folded name, written in the same transaction as the profile.
  - `me` is reserved.
  - `DELETE /users/me` erases the account's notes, then the profile.
- **Authentication is stateless.** The client sends Google's ID token as `Authorization: Bearer` with `Authorization-Provider: google`, and the backend verifies it on every request against `GOOGLE_CLIENT_ID`.
  - `DEV_AUTH=true` accepts the fixed token `dev` (or `dev:<uid>`), and is refused unless `ENVIRONMENT=local`.
- **Rate limits.**
  - A per-IP token bucket (60 burst, one more per second) wraps every route. It keys on the rightmost `X-Forwarded-For` entry, which is the one Cloud Run appends; a client controls the others.
  - Authenticated routes also get a per-account bucket (20 burst, one more every 3 seconds).
  - A refused request is a `429` with `Retry-After`.
  - Buckets live in memory, so each service runs on at most one instance (`max_instances`, [7](0007-infrastructure.md)).
- **Health.** `/health` and `/debug` return `status`, `timestamp`, `environment` and `commit`. The uptime check matches the literal `"status":"ok"`, and the image's `commit` is set by `-ldflags` at build time.
- **Runtime.**
  - The `http.Server` has explicit timeouts, and drains for 8 seconds on `SIGTERM`, inside Cloud Run's 10.
  - Logs are JSON with `severity` and `message`, so Cloud Logging parses them.
- **Configuration** is environment variables: `PORT`, `ENVIRONMENT`, `CORS_ALLOWED_ORIGIN`, `GOOGLE_CLIENT_ID`, `FIRESTORE_DATABASE` (required, see [7](0007-infrastructure.md)) and `DEV_AUTH`.

## Consequences

- **A new resource copies the notes slice:**
  - its paths in `openapi.yaml`, and its routes in `TestRouteAuthModes`;
  - the entity, plus its lines in `access.go`;
  - the repository interface and its Firestore adapter, plus any composite index in `infrastructure/env/firestore.tf`;
  - the handlers;
  - erasure in `DeleteUser` if accounts own it.
- **Raising `max_instances`** first needs the rate-limit counters in a shared store.
