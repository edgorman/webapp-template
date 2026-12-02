# 3. The backend

## Context

The API is small and has one example resource, `notes`, generated from the spec ([2](0002-api-contract.md)). It has to stay safe by default as resources are added, and run cheaply on Cloud Run.

## Decision

- **Layout.**
  - `cmd/<binary>` reads configuration and wires the adapters.
  - `internal/entity` holds types and rules, with no I/O.
  - `internal/repository` holds the interfaces plus the `firestore`, `google` and `devauth` adapters.
  - `internal/service` is the HTTP layer.

  Dependencies point inward; only `cmd` knows the concrete adapters. Each layer's `resources_gen.go` is generated; the rest is written by hand.
- **Access is one table** (`internal/entity/access.go`).
  - Each (resource, action) pair is `public` (anyone) or `owner`. A pair the table doesn't list is refused, and there are no roles.
  - A generated resource's pairs come from its operations' `x-access`. Its read access narrows to `owner` unless its `visibility` field is `public`.
  - A refused read is a `404`, so a private note's existence is never confirmed. Only a visible note can produce a `403`.
  - Profiles aren't in the table: every profile write acts on the caller's own uid, and every profile read is public.
- **Validation lives on the entities.** Setters trim and check each field, and repositories validate before every write.
  - Usernames are generated at first sign-in (three random words) and are unique through a reservation document keyed by the case-folded name, written in the same transaction as the profile.
  - `me` is reserved.
  - `PUT /users/me` leaves an omitted field as it is.
  - `DELETE /users/me` (the account panel's "Delete account") erases everything the account owns, resource by resource, then the profile.
- **Listing.** Every list is newest first, with `(createdAt, id)` as the cursor, so items sharing a timestamp page cleanly. A page holds at most 50 items. Authors' usernames are resolved in one batched read.
- **Authentication is stateless.** A Google ID token is verified on every request against `GOOGLE_CLIENT_ID`. It arrives in one of two ways:
  - **The browser's cookie.** `POST /session` verifies the token and sets it as the `session` cookie: `HttpOnly`, `SameSite=Strict`, `Secure` outside `ENVIRONMENT=local`, and expiring with the token. `DELETE /session` clears it. Script can't read it, and `SameSite=Strict` keeps other sites from sending it.
  - **A bearer token** in `Authorization: Bearer`, with `Authorization-Provider: google`, for scripts.
  - `DEV_AUTH=true` also accepts the fixed token `dev` (or `dev:<uid>`), and is refused unless `ENVIRONMENT=local`. Google tokens still work beside it when `GOOGLE_CLIENT_ID` is set, so the frontend can sign in locally.
- **No CORS and no rate limiting here.** Only the Worker can invoke the service ([7](0007-infrastructure.md)), and it serves the browser from the site's own origin and rate-limits at the edge ([4](0004-frontend.md)). With no per-instance state, the service scales out (`max_instances`).
- **Health.** `/health` returns `status`, `timestamp`, `environment` and `commit`. The uptime check matches the literal `"status":"ok"`, and the image's `commit` is set by `-ldflags` at build time.
- **Runtime.**
  - The `http.Server` has explicit timeouts, and drains for 8 seconds on `SIGTERM`, inside Cloud Run's 10.
  - Logs are JSON with `severity` and `message`, so Cloud Logging parses them.
- **Configuration** is environment variables: `PORT`, `ENVIRONMENT`, `GOOGLE_CLIENT_ID`, `FIRESTORE_DATABASE` (required, see [7](0007-infrastructure.md)) and `DEV_AUTH`.

## Consequences

- **A new resource** is its schemas and paths in `openapi.yaml`, then `generate`, then its routes in `TestRouteAuthModes`. `DeleteUser` erases it with the rest of the account.
- **A credential's lifetime is the ID token's** (about an hour). The frontend signs in again when it lapses; a longer session needs a server-side session store.
