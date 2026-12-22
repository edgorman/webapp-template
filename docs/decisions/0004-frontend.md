# 4. The frontend

## Context

The frontend is a single-page app that has to serve every environment from one build, be crawlable, and sign users in without a server-side session. Its Worker is also the only way to reach the backend.

## Decision

- **Hosting.** `services/frontend` builds to static `dist/`, served by a Cloudflare Worker with static assets.
  - `worker/index.js` runs first on every request except `/assets/*`, which stays free and outside the Worker's limits.
  - The Worker serves `robots.txt` and `sitemap.xml`, puts a public item's title and description in the HTML a crawler receives, and marks every host other than production `noindex` (SHARING-1 and SHARING-2, [8](0008-behaviour-contract.md)). The `resources` list at the top of the file says which resources and fields to use.
- **The Worker is the API's only ingress.** It forwards `/api/*` to `backendUrl` without the prefix, so the browser calls its own origin. That gives two things:
  - **No CORS and an HttpOnly cookie.** The session cookie never needs `SameSite=None` ([3](0003-backend.md)).
  - **Signed requests.** Each request carries `X-Serverless-Authorization`, an ID token for `backendUrl`. The Worker signs a JWT with the `worker-<env>` key in its `GCP_INVOKER_KEY` secret, exchanges it at Google's token endpoint, and caches the result per isolate. Cloud Run checks this header and leaves `Authorization` for the app. A client's own copy of the header is dropped.
- **Rate limits are the Worker's** ratelimit bindings in `wrangler.jsonc`:
  - `IP_LIMITER`: 120 requests a minute per `CF-Connecting-IP`.
  - `CALLER_LIMITER`: 40 a minute per credential, keyed by a hash of the cookie or `Authorization`.
  - They cover `/api/*` and `/sitemap.xml`, which reads every public item.
  - Keys carry the hostname, so staging and production count apart.
  - Counts are per Cloudflare location and eventually consistent. A refusal is a `429` with `Retry-After: 60`, and it never reaches Cloud Run.
  - Opening `/note/:id` counts too, because its link preview is a backend read. Over the limit, the page is served without the preview.
- **Runtime configuration.** The bundle holds nothing environment-specific. `config.json`, written next to it at deploy time, carries `backendUrl` (read only by the Worker), `siteUrl` (always production's), `siteName`, `version`, `environment` and `githubRepo`, and `src/lib/config.ts` reads it before the first render.
  - `VITE_GOOGLE_CLIENT_ID` is the one build-time value, because one OAuth client serves every environment.
  - Locally, Vite proxies `/api` to `BACKEND_URL` (default `http://localhost:8080`).
- **Sign-in uses Google Identity Services.** The ID token is handed to `POST /api/session` for the cookie and then dropped ([3](0003-backend.md)).
  - `sessionStorage` keeps only who is signed in and until when, so a reload knows without a request.
  - With nothing to restore, `prompt()` asks Google for a token; that call is also what makes `auto_select` work.
  - Signing out calls `DELETE /api/session`, then `disableAutoSelect()`. If the call fails the user stays signed in and is told, because the cookie still works.
  - A tab signs itself out when the session expires or a request comes back `401`.
  - In `vite dev` without `VITE_GOOGLE_CLIENT_ID`, a **Sign in as a developer** button uses the local backend's `dev` token.
- **Pages** live in `src/pages`, and `App.tsx` lists the routes. `src/gen` holds only the API types ([2](0002-api-contract.md)).
- **Security headers.** `public/_headers` sets a Content-Security-Policy with no inline scripts. That is why the pre-paint theme script is its own file (`public/theme.js`).
- **Smoke test.** `e2e/*.e2e.ts` is a read-only Playwright smoke test that runs against staging after each deploy. `npm test` doesn't pick it up.

## Consequences

- Anything that differs per environment goes in `config.json`, not a `VITE_` variable.
- The Worker's `GCP_INVOKER_KEY` is a long-lived key ([7](0007-infrastructure.md)). Every deploy re-sends the current one.
- An inline script needs a CSP change first.
