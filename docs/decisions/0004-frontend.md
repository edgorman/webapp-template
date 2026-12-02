# 4. The frontend

## Context

The frontend is a single-page app that has to serve every environment from one build, be crawlable, and sign users in without a server-side session.

## Decision

- **Hosting.** `services/frontend` builds to static `dist/`, served by a Cloudflare Worker with static assets.
  - `worker/index.js` runs first on every request except `/assets/*`, which stays free and outside the Worker's limits.
  - The Worker serves `robots.txt` and `sitemap.xml`, puts a public note's title and description in the HTML a crawler receives, and marks every host other than production `noindex`.
- **Runtime configuration.** The bundle holds nothing environment-specific. `config.json`, written next to it at deploy time, carries `backendUrl`, `siteUrl` (always production's), `siteName`, `version`, `environment` and `githubRepo`, and `src/lib/config.ts` reads it before the first render.
  - `VITE_GOOGLE_CLIENT_ID` is the one build-time value, because one OAuth client serves every environment.
  - `VITE_BACKEND_URL` is a local fallback.
- **Sign-in uses Google Identity Services**, and the ID token is the bearer credential ([3](0003-backend.md)).
  - The token is cached in `sessionStorage` and restored on load if it hasn't expired.
  - Otherwise `prompt()` asks Google to reissue one; that call is also what makes `auto_select` work.
  - Signing out clears the cache and calls `disableAutoSelect()`.
  - A tab signs itself out when its token expires.
- **Security headers.** `public/_headers` sets a Content-Security-Policy with no inline scripts. That is why the pre-paint theme script is its own file (`public/theme.js`).
- **Smoke test.** `e2e/*.e2e.ts` is a read-only Playwright smoke test that runs against staging after each deploy. `npm test` doesn't pick it up.

## Consequences

- Anything that differs per environment goes in `config.json`, not a `VITE_` variable.
- An inline script needs a CSP change first.
