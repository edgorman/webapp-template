// The resources with a page of their own, and the fields their link previews and sitemap entries use.
// `listed` means anyone may list it, so its public entries belong in the sitemap.
const resources = [
  { segment: 'note', collection: 'notes', title: 'title', summary: 'body', visibility: 'visibility', listed: true },
]

const SITEMAP_MAX_PAGES = 50
// GET /<collection> caps a page at 50.
const SITEMAP_PAGE_SIZE = 50
const SITEMAP_TIMEOUT_MS = 10_000
const SITEMAP_LAST_GOOD_SECONDS = 7 * 24 * 60 * 60
const SHELL_TIMEOUT_MS = 1500
const STATIC_PAGES = ['/']
const TOKEN_URL = 'https://oauth2.googleapis.com/token'
// Refresh the invoker token this long before Google says it expires.
const TOKEN_MARGIN_MS = 5 * 60 * 1000

export default {
  async fetch(request, env) {
    const url = new URL(request.url)
    const config = await readConfig(env, url)
    const prod = !!config.siteUrl && url.hostname === new URL(config.siteUrl).hostname
    config.siteUrl ||= url.origin
    const response = await route(request, env, url, config, prod)
    if (prod) return response
    const marked = new Response(response.body, response)
    marked.headers.set('X-Robots-Tag', 'noindex')
    return marked
  },
}

async function route(request, env, url, config, prod) {
  if (url.pathname === '/api' || url.pathname.startsWith('/api/')) return api(request, env, url, config)
  if (url.pathname === '/robots.txt') {
    const body = prod
      ? `User-agent: *\nAllow: /\nSitemap: ${config.siteUrl}/sitemap.xml\n`
      : 'User-agent: *\nDisallow: /\n'
    return new Response(body, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } })
  }
  if (url.pathname === '/sitemap.xml') return (await rateLimited(request, env, url)) ?? sitemap(env, config, url)
  if (request.method === 'GET') {
    for (const resource of resources) {
      const id = new RegExp(`^/${resource.segment}/([^/]+)/?$`).exec(url.pathname)?.[1]
      if (id && id !== 'new') return shell(request, env, url, config, resource, id)
    }
  }
  return env.ASSETS.fetch(request)
}

// The browser reaches the backend only here: same origin, so no CORS and an HttpOnly session
// cookie, rate-limited at the edge, and signed with an invoker token because Cloud Run admits
// nobody else (docs/decisions/0004-frontend.md).
async function api(request, env, url, config) {
  const limited = await rateLimited(request, env, url)
  if (limited) return limited
  if (!config.backendUrl) return Response.json({ error: 'no backend is configured' }, { status: 503 })

  const target = config.backendUrl + (url.pathname.slice('/api'.length) || '/') + url.search
  try {
    return await backendFetch(env, config, new Request(target, request))
  } catch (e) {
    console.error(`Backend unreachable: ${e instanceof Error ? e.message : e}`)
    return Response.json({ error: 'backend unavailable' }, { status: 502 })
  }
}

async function rateLimited(request, env, url) {
  const ip = request.headers.get('CF-Connecting-IP') ?? 'unknown'
  const checks = [[env.IP_LIMITER, `${url.hostname}:${ip}`]]
  const credential = sessionCookie(request) || request.headers.get('Authorization')
  if (credential) checks.push([env.CALLER_LIMITER, `${url.hostname}:${await digest(credential)}`])

  for (const [limiter, key] of checks) {
    if (limiter && !(await limiter.limit({ key })).success) {
      return Response.json({ error: 'too many requests' }, { status: 429, headers: { 'Retry-After': '60' } })
    }
  }
  return null
}

function sessionCookie(request) {
  const cookies = request.headers.get('Cookie') ?? ''
  return /(?:^|;\s*)session=([^;]+)/.exec(cookies)?.[1] ?? ''
}

async function digest(value) {
  const hash = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(value))
  return [...new Uint8Array(hash).slice(0, 16)].map((b) => b.toString(16).padStart(2, '0')).join('')
}

async function backendFetch(env, config, request) {
  const signed = new Request(request)
  signed.headers.delete('X-Serverless-Authorization')
  if (env.GCP_INVOKER_KEY) {
    // Cloud Run checks this header instead of Authorization, which stays the app's own.
    signed.headers.set('X-Serverless-Authorization', `Bearer ${await invokerToken(env.GCP_INVOKER_KEY, config.backendUrl)}`)
  }
  return fetch(signed)
}

const tokens = new Map()

export async function invokerToken(keyJson, audience) {
  const cached = tokens.get(audience)
  if (cached && cached.expiresAt - TOKEN_MARGIN_MS > Date.now()) return cached.token

  const key = JSON.parse(keyJson)
  const now = Math.floor(Date.now() / 1000)
  const assertion = await signJwt(key, {
    iss: key.client_email,
    sub: key.client_email,
    aud: TOKEN_URL,
    target_audience: audience,
    iat: now,
    exp: now + 3600,
  })
  const response = await fetch(TOKEN_URL, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({ grant_type: 'urn:ietf:params:oauth:grant-type:jwt-bearer', assertion }),
  })
  if (!response.ok) throw new Error(`the token exchange answered ${response.status}`)
  const { id_token: token } = await response.json()
  tokens.set(audience, { token, expiresAt: (now + 3600) * 1000 })
  return token
}

export async function signJwt(key, claims) {
  const encode = (value) => base64url(new TextEncoder().encode(JSON.stringify(value)))
  const unsigned = `${encode({ alg: 'RS256', typ: 'JWT', kid: key.private_key_id })}.${encode(claims)}`
  const der = Uint8Array.from(atob(key.private_key.replace(/-----[^-]+-----|\s/g, '')), (c) => c.charCodeAt(0))
  const signer = await crypto.subtle.importKey('pkcs8', der, { name: 'RSASSA-PKCS1-v1_5', hash: 'SHA-256' }, false, ['sign'])
  const signature = await crypto.subtle.sign('RSASSA-PKCS1-v1_5', signer, new TextEncoder().encode(unsigned))
  return `${unsigned}.${base64url(new Uint8Array(signature))}`
}

function base64url(bytes) {
  return btoa(String.fromCharCode(...bytes)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

async function shell(request, env, url, config, resource, encodedId) {
  const [page, item] = await Promise.all([env.ASSETS.fetch(request), fetchPublic(request, env, url, config, resource, encodedId)])
  if (!item || page.status !== 200) return page
  const headers = new Headers(page.headers)
  headers.delete('Content-Length')
  headers.delete('ETag')
  const html = (await page.text()).replace(/<title>[^<]*<\/title>/, () => shellTags(config, resource, item))
  return new Response(html, { status: 200, headers })
}

async function fetchPublic(request, env, url, config, resource, encodedId) {
  if (!config.backendUrl) return null
  try {
    // Over the limit, the page still loads, without its preview.
    if (await rateLimited(request, env, url)) return null
    const id = decodeURIComponent(encodedId)
    const signal = AbortSignal.timeout(SHELL_TIMEOUT_MS)
    const response = await backendFetch(env, config, new Request(`${config.backendUrl}/${resource.collection}/${encodeURIComponent(id)}`, { signal }))
    if (!response.ok) return null
    const item = await response.json()
    return isPublic(resource, item) ? item : null
  } catch {
    return null
  }
}

function isPublic(resource, item) {
  return !resource.visibility || item[resource.visibility] === 'public'
}

async function sitemap(env, config, url) {
  const cache = typeof caches === 'undefined' ? null : caches.default
  const lastGood = new Request(new URL('/sitemap.xml?last-good', url))
  try {
    const xml = sitemapXml(await sitemapEntries(env, config))
    const response = xmlResponse(xml, 3600)
    await cache?.put(lastGood, xmlResponse(xml, SITEMAP_LAST_GOOD_SECONDS)).catch(() => {})
    return response
  } catch (e) {
    console.error(`Sitemap falling back: ${e instanceof Error ? e.message : e}`)
    const cached = await cache?.match(lastGood).catch(() => undefined)
    if (cached) return xmlResponse(await cached.text(), 300)
    return xmlResponse(sitemapXml(STATIC_PAGES.map((path) => staticEntry(config, path))), 300)
  }
}

async function sitemapEntries(env, config) {
  if (!config.backendUrl) throw new Error('no backend configured')
  const entries = STATIC_PAGES.map((path) => staticEntry(config, path))
  const signal = AbortSignal.timeout(SITEMAP_TIMEOUT_MS)
  for (const resource of resources.filter((r) => r.listed)) {
    let last = null
    for (let i = 0; i < SITEMAP_MAX_PAGES; i++) {
      const query = new URLSearchParams({ limit: String(SITEMAP_PAGE_SIZE) })
      if (last) {
        query.set('startAfter', last.createdAt)
        query.set('startAfterId', last.id)
      }
      const path = `/${resource.collection}`
      const response = await backendFetch(env, config, new Request(`${config.backendUrl}${path}?${query}`, { signal }))
      if (!response.ok) throw new Error(`GET ${path} answered ${response.status}`)
      const page = await response.json()
      const items = page[resource.collection] ?? []
      for (const item of items) {
        if (!isPublic(resource, item)) continue
        const lastmod = item.updatedAt ? `<lastmod>${escapeHtml(item.updatedAt)}</lastmod>` : ''
        entries.push(`  <url><loc>${escapeHtml(itemUrl(config, resource, item))}</loc>${lastmod}</url>`)
      }
      if (!page.hasMore || items.length === 0) break
      last = items.at(-1)
    }
  }
  return entries
}

function staticEntry(config, path) {
  return `  <url><loc>${escapeHtml(config.siteUrl + path)}</loc></url>`
}

function sitemapXml(entries) {
  return [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">',
    ...entries,
    '</urlset>',
    '',
  ].join('\n')
}

function xmlResponse(xml, maxAge) {
  return new Response(xml, {
    headers: { 'Content-Type': 'application/xml; charset=utf-8', 'Cache-Control': `public, max-age=${maxAge}` },
  })
}

async function readConfig(env, url) {
  let config = {}
  try {
    const response = await env.ASSETS.fetch(new URL('/config.json', url))
    if (response.ok) config = await response.json()
  } catch {
  }
  const text = (value) => (typeof value === 'string' ? value.replace(/\/$/, '') : '')
  return { backendUrl: text(config.backendUrl), siteUrl: text(config.siteUrl), siteName: text(config.siteName) }
}

function itemUrl(config, resource, item) {
  return `${config.siteUrl}/${resource.segment}/${encodeURIComponent(item.id)}`
}

function shellTags(config, resource, item) {
  const title = item[resource.title] || '(untitled)'
  const description = resource.summary ? excerpt(String(item[resource.summary] ?? '')) : config.siteName
  const href = itemUrl(config, resource, item)
  const siteName = escapeHtml(config.siteName)
  const jsonLd = JSON.stringify({
    '@context': 'https://schema.org',
    '@type': 'Article',
    headline: title,
    description,
    url: href,
    ...(item.createdAt ? { datePublished: item.createdAt } : {}),
    ...(item.updatedAt ? { dateModified: item.updatedAt } : {}),
    ...(item.authorUsername ? { author: { '@type': 'Person', name: item.authorUsername } } : {}),
  }).replace(/</g, '\\u003c')
  return [
    `<title>${escapeHtml(title)}${siteName ? ` · ${siteName}` : ''}</title>`,
    `<meta name="description" content="${escapeHtml(description)}" />`,
    `<link rel="canonical" href="${escapeHtml(href)}" />`,
    `<meta property="og:type" content="article" />`,
    `<meta property="og:site_name" content="${siteName}" />`,
    `<meta property="og:title" content="${escapeHtml(title)}" />`,
    `<meta property="og:description" content="${escapeHtml(description)}" />`,
    `<meta property="og:url" content="${escapeHtml(href)}" />`,
    `<meta name="twitter:card" content="summary" />`,
    `<script type="application/ld+json">${jsonLd}</script>`,
  ].join('\n    ')
}

function escapeHtml(value) {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function excerpt(body, max = 160) {
  const plain = body.replace(/\s+/g, ' ').trim()
  if (plain.length <= max) return plain
  // The cut may fall inside an emoji, leaving half of it.
  return `${plain.slice(0, max - 1).replace(/[\uD800-\uDBFF]$/, '').trimEnd()}…`
}
