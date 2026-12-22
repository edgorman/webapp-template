# 3. The backend

## Context

The API is small and has one example resource, `notes`. It has to stay safe by default as resources are added, and run cheaply on Cloud Run.

## Decision

- **Layout.**
  - `cmd/<binary>` reads configuration and wires the adapters.
  - `internal/entity` holds types and rules, with no I/O.
  - `internal/repository` holds the interfaces plus the `firestore`, `google` and `devauth` adapters.
  - `internal/service` is the HTTP layer.

  Dependencies point inward; only `cmd` knows the concrete adapters, apart from the scenario tests ([8](0008-behaviour-contract.md)).
- **Access is one table** (`internal/entity/access.go`).
  - Each (resource, action) pair is `public` (anyone) or `owner`. A pair the table doesn't list is refused, and there are no roles.
  - An item can narrow its own access: a note that isn't `public` is readable only by its owner (`Note.Permission`).
  - What a refused caller sees is NOTES-1, NOTES-2 and NOTES-3 in `features/notes.feature` ([8](0008-behaviour-contract.md)).
  - Profiles aren't in the table: every profile write acts on the caller's own uid, and every profile read is public.
- **Validation lives on the entities.** Setters trim and check each field, and repositories validate before every write.
  - Usernames are generated at first sign-in (three random words). They are unique (ACCOUNTS-1) through a reservation document keyed by the case-folded name, written in the same transaction as the profile.
  - `DELETE /users/me` (ACCOUNTS-2, the account panel's "Delete account") goes resource by resource, then the profile, so a failed erasure can be retried.
- **Listing.** Every list is newest first, with `(createdAt, id)` as the cursor, so items sharing a timestamp page cleanly. A page holds at most 50 items. Authors' usernames are resolved in one batched read.
- **Authentication is stateless.** A Google ID token is verified on every request against `GOOGLE_CLIENT_ID`. It arrives in one of two ways:
  - **The browser's cookie.** `POST /session` verifies the token and sets it as the `session` cookie: `HttpOnly`, `SameSite=Strict`, `Secure` outside `ENVIRONMENT=local`, and expiring with the token. `DELETE /session` clears it. Script can't read it, and `SameSite=Strict` keeps other sites from sending it. `POST /session` accepts only `application/json`, which another site's form can't send, so no other site can sign a visitor in to an account of its choosing.
  - **A bearer token** in `Authorization: Bearer`, with `Authorization-Provider: google`, for scripts.
  - `DEV_AUTH=true` also accepts the fixed token `dev` (or `dev:<uid>`), and is refused unless `ENVIRONMENT=local`. Google tokens still work beside it when `GOOGLE_CLIENT_ID` is set, so the frontend can sign in locally.
- **No CORS and no rate limiting here.** Only the Worker can invoke the service ([7](0007-infrastructure.md)), and it serves the browser from the site's own origin and rate-limits at the edge ([4](0004-frontend.md)). With no per-instance state, the service scales out (`max_instances`).
- **Health.** `/health` returns `status`, `timestamp`, `environment` and `commit`. The uptime check matches the literal `"status":"ok"`, and the image's `commit` is set by `-ldflags` at build time.
- **Runtime.**
  - The `http.Server` has explicit timeouts, and drains for 8 seconds on `SIGTERM`, inside Cloud Run's 10.
  - Logs are JSON with `severity` and `message`, so Cloud Logging parses them. A failed repository call answers `500` with no detail, and its route and cause are logged.
- **Configuration** is environment variables: `PORT`, `ENVIRONMENT`, `GOOGLE_CLIENT_ID`, `FIRESTORE_DATABASE` (required, see [7](0007-infrastructure.md)) and `DEV_AUTH`.

## Consequences

- **A new resource** follows `note` through each layer, with a line in the access table and its routes in `TestRouteAuthModes`. It also joins `Repositories` and its `DeleteOwned`, so that deleting an account erases its items; `TestRepositories_DeleteOwnedReachesEveryResource` fails if it is missed.
- **A credential's lifetime is the ID token's** (about an hour). The frontend signs in again when it lapses; a longer session needs a server-side session store.
