/**
 * @vitest-environment node
 */
import { generateKeyPairSync, createVerify } from 'node:crypto'
// @ts-expect-error -- plain JS with no declarations
import worker, { signJwt } from '../worker/index.js'
import { snippetFrom } from './lib/format'

const SHELL = '<!doctype html><html><head><title>Example App</title></head><body><div id="root"></div></body></html>'
const BACKEND = 'https://api.example.run.app'

const publicNote = {
  id: 'note1',
  title: 'Hello <world>',
  body: 'Hi\n\nSome body text.',
  visibility: 'public',
  authorUsername: 'kestrel',
  createdAt: '2026-08-01T00:00:00Z',
  updatedAt: '2026-08-02T00:00:00Z',
}

type Input = string | URL | Request
const urlOf = (input: Input) => new URL(input instanceof Request ? input.url : String(input))
const signalOf = (input: Input, init?: RequestInit) => (input instanceof Request ? input.signal : init?.signal)

function env(config: object | null = { backendUrl: BACKEND, siteUrl: 'https://example.com', siteName: 'Example App' }, extra: object = {}) {
  return {
    ...extra,
    ASSETS: {
      fetch: vi.fn(async (input: Request | URL) => {
        const path = new URL(input instanceof Request ? input.url : input).pathname
        if (path === '/config.json' && config) return Response.json(config)
        return new Response(SHELL, { headers: { 'Content-Type': 'text/html', 'Content-Security-Policy': "default-src 'self'" } })
      }),
    },
  }
}

function backend(pages: object[] = [{ notes: [publicNote], hasMore: false }]) {
  const calls: string[] = []
  global.fetch = vi.fn(async (input: Input) => {
    const url = urlOf(input)
    calls.push(url.pathname + url.search)
    if (url.pathname === `/notes/${publicNote.id}`) return Response.json(publicNote)
    if (url.pathname === '/notes') return Response.json(pages[calls.filter((c) => c.startsWith('/notes?')).length - 1])
    return Response.json({ error: 'note not found' }, { status: 404 })
  }) as typeof fetch
  return calls
}

const get = (url: string, e = env()) => worker.fetch(new Request(url), e)

function cache() {
  const store = new Map<string, Response>()
  ;(global as unknown as { caches: unknown }).caches = {
    default: {
      put: async (req: Request, res: Response) => void store.set(req.url, res),
      match: async (req: Request) => store.get(req.url)?.clone(),
    },
  }
  return store
}

const STATIC_ONLY = [
  '<?xml version="1.0" encoding="UTF-8"?>',
  '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">',
  '  <url><loc>https://example.com/</loc></url>',
  '</urlset>',
  '',
].join('\n')

describe('_worker.js', () => {
  afterEach(() => {
    delete (global as unknown as { caches?: unknown }).caches
    vi.restoreAllMocks()
  })

  it('injects the note title, description, Open Graph and canonical tags into the shell', async () => {
    backend()
    const response = await get('https://example.com/note/note1')
    const html = await response.text()

    expect(html).toContain('<title>Hello &lt;world&gt; · Example App</title>')
    expect(html).not.toContain('<title>Example App</title>')
    expect(html).toContain('<meta name="description" content="Hi Some body text." />')
    expect(html).toContain('<meta property="og:title" content="Hello &lt;world&gt;" />')
    expect(html).toContain('<meta property="og:type" content="article" />')
    expect(html).toContain('<meta property="og:url" content="https://example.com/note/note1" />')
    expect(html).toContain('<link rel="canonical" href="https://example.com/note/note1" />')
    expect(html).toContain('"@type":"Article"')
    expect(response.headers.get('Content-Security-Policy')).toBe("default-src 'self'")
    expect(response.headers.get('X-Robots-Tag')).toBeNull()
  })

  it('leaves the shell untouched for a private or missing note, so nothing about it leaks', async () => {
    backend()
    const html = await (await get('https://example.com/note/secret')).text()
    expect(html).toBe(SHELL)
  })

  it('leaves the shell untouched when the deployment has no backend', async () => {
    backend()
    const html = await (await get('https://example.com/note/note1', env(null))).text()
    expect(html).toBe(SHELL)
  })

  it('serves the plain shell without asking the backend once the address runs out, or the limiter fails', async () => {
    for (const limit of [async () => ({ success: false }), async () => { throw new Error('limiter down') }]) {
      const calls = backend()
      const response = await get('https://example.com/note/note1', env(undefined, { IP_LIMITER: { limit } }))
      expect(response.status).toBe(200)
      expect(await response.text()).toBe(SHELL)
      expect(calls).toEqual([])
    }
  })

  it("keeps $' and $& in a title literal", async () => {
    backend()
    global.fetch = vi.fn(async () => Response.json({ ...publicNote, title: "What $' and $& mean in sed" })) as typeof fetch
    const html = await (await get('https://example.com/note/note1')).text()
    expect(html).toContain("<title>What $&#39; and $&amp; mean in sed · Example App</title>")
    expect(html.match(/<body>/g)).toHaveLength(1)
  })

  it('serves the plain shell once the note lookup misses its deadline', async () => {
    const deadline = new AbortController()
    const timeout = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(deadline.signal)
    global.fetch = vi.fn(
      (input: Input, init?: RequestInit) =>
        new Promise((_resolve, reject) => {
          const signal = signalOf(input, init)
          signal?.addEventListener('abort', () => reject(signal.reason))
        }),
    ) as typeof fetch
    const pending = get('https://example.com/note/note1')
    await new Promise((resolve) => setTimeout(resolve, 0))
    deadline.abort(new DOMException('timed out', 'TimeoutError'))
    expect(await (await pending).text()).toBe(SHELL)
    expect(timeout).toHaveBeenCalledWith(1500)
  })

  it('allows crawling on prod and names the sitemap', async () => {
    const response = await get('https://example.com/robots.txt')
    expect(await response.text()).toBe('User-agent: *\nAllow: /\nSitemap: https://example.com/sitemap.xml\n')
  })

  it('marks every staging response noindex and disallows everything in its robots.txt', async () => {
    backend()
    const robots = await get('https://staging.example.com/robots.txt')
    expect(await robots.text()).toBe('User-agent: *\nDisallow: /\n')
    expect(robots.headers.get('X-Robots-Tag')).toBe('noindex')

    const asset = await get('https://staging.example.com/assets/index.js')
    expect(asset.headers.get('X-Robots-Tag')).toBe('noindex')
    expect(asset.headers.get('Content-Security-Policy')).toBe("default-src 'self'")
  })

  it('lists every public note, across pages, with its lastmod', async () => {
    const second = { ...publicNote, id: 'older', updatedAt: '2026-07-01T00:00:00Z', createdAt: '2026-07-01T00:00:00Z' }
    const calls = backend([
      { notes: [publicNote], hasMore: true },
      { notes: [second, { ...second, id: 'mine', visibility: 'private' }], hasMore: false },
    ])
    const response = await get('https://example.com/sitemap.xml')
    const xml = await response.text()

    expect(response.headers.get('Content-Type')).toBe('application/xml; charset=utf-8')
    expect(calls).toEqual([
      '/notes?limit=50',
      `/notes?limit=50&startAfter=${encodeURIComponent(publicNote.createdAt)}&startAfterId=${publicNote.id}`,
    ])
    expect(xml).toBe(
      [
        '<?xml version="1.0" encoding="UTF-8"?>',
        '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">',
        '  <url><loc>https://example.com/</loc></url>',
        '  <url><loc>https://example.com/note/note1</loc><lastmod>2026-08-02T00:00:00Z</lastmod></url>',
        '  <url><loc>https://example.com/note/older</loc><lastmod>2026-07-01T00:00:00Z</lastmod></url>',
        '</urlset>',
        '',
      ].join('\n'),
    )
  })

  it('serves the last good sitemap when the backend fails', async () => {
    const store = cache()
    backend()
    const good = await (await get('https://example.com/sitemap.xml')).text()
    expect(good).toContain('/note/note1')
    expect(await store.get('https://example.com/sitemap.xml?last-good')?.clone().text()).toBe(good)
    expect(store.get('https://example.com/sitemap.xml?last-good')?.headers.get('Cache-Control')).toBe('public, max-age=604800')

    global.fetch = vi.fn(async () => new Response('boom', { status: 500 })) as typeof fetch
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const response = await get('https://example.com/sitemap.xml')
    expect(response.status).toBe(200)
    expect(response.headers.get('Content-Type')).toBe('application/xml; charset=utf-8')
    expect(response.headers.get('Cache-Control')).toBe('public, max-age=300')
    expect(await response.text()).toBe(good)
  })

  it('serves the static pages when the backend fails and nothing is cached', async () => {
    cache()
    global.fetch = vi.fn(async () => { throw new TypeError('fetch failed') }) as typeof fetch
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const response = await get('https://example.com/sitemap.xml')
    expect(response.status).toBe(200)
    expect(response.headers.get('Content-Type')).toBe('application/xml; charset=utf-8')
    expect(await response.text()).toBe(STATIC_ONLY)
  })

  it('serves the static pages without a backend or a Cache API', async () => {
    backend()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const response = await get('https://example.com/sitemap.xml', env(null))
    expect(response.status).toBe(200)
    expect(await response.text()).toBe(STATIC_ONLY)
  })

  it('falls back once the backend misses its deadline', async () => {
    cache()
    const deadline = new AbortController()
    const timeout = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(deadline.signal)
    global.fetch = vi.fn(
      (input: Input, init?: RequestInit) =>
        new Promise((_resolve, reject) => {
          const signal = signalOf(input, init)
          signal?.addEventListener('abort', () => reject(signal.reason))
        }),
    ) as typeof fetch
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const pending = get('https://example.com/sitemap.xml')
    await new Promise((resolve) => setTimeout(resolve, 0))
    deadline.abort(new DOMException('timed out', 'TimeoutError'))
    const response = await pending
    expect(timeout).toHaveBeenCalledWith(10_000)
    expect(response.status).toBe(200)
    expect(await response.text()).toBe(STATIC_ONLY)
  })

  it('describes a note the same way the SPA does', async () => {
    for (const body of [`line one\n\n  line two ${'word '.repeat(60)}`, `${'a'.repeat(158)}😀 cut inside the emoji`]) {
      global.fetch = vi.fn(async () => Response.json({ ...publicNote, body })) as typeof fetch
      const html = await (await get('https://example.com/note/note1')).text()
      expect(html).toContain(`<meta name="description" content="${snippetFrom(body)}" />`)
      expect(snippetFrom(body).length).toBeLessThanOrEqual(160)
    }
  })

  it('rate-limits the sitemap, which reads every public note', async () => {
    const calls = backend()
    const refused = { limit: async () => ({ success: false }) }
    const response = await get('https://example.com/sitemap.xml', env(undefined, { IP_LIMITER: refused }))
    expect(response.status).toBe(429)
    expect(calls).toEqual([])
  })

  describe('/api', () => {
    function recorder(response: () => Response = () => Response.json({ ok: true })) {
      const seen: Request[] = []
      global.fetch = vi.fn(async (input: Input, init?: RequestInit) => {
        const request = new Request(input, init)
        seen.push(request)
        if (request.url === 'https://oauth2.googleapis.com/token') return Response.json({ id_token: 'invoker-token' })
        return response()
      }) as typeof fetch
      return seen
    }

    const limiter = (success = true) => ({ limit: vi.fn(async () => ({ success })) })

    it('forwards the request to the backend without the prefix', async () => {
      const seen = recorder()
      const request = new Request('https://example.com/api/notes?limit=5', {
        method: 'POST',
        body: '{"title":"x"}',
        headers: { Cookie: 'session=abc', 'X-Serverless-Authorization': 'Bearer forged' },
      })
      const response = await worker.fetch(request, env())

      expect(await response.json()).toEqual({ ok: true })
      expect(seen[0].url).toBe(`${BACKEND}/notes?limit=5`)
      expect(seen[0].method).toBe('POST')
      expect(await seen[0].text()).toBe('{"title":"x"}')
      expect(seen[0].headers.get('Cookie')).toBe('session=abc')
      expect(seen[0].headers.get('X-Serverless-Authorization')).toBeNull()
    })

    it('signs the request for Cloud Run when it holds an invoker key, and reuses the token', async () => {
      const { privateKey } = generateKeyPairSync('rsa', { modulusLength: 2048 })
      const key = JSON.stringify({
        client_email: 'worker@example.iam.gserviceaccount.com',
        private_key_id: 'k1',
        private_key: privateKey.export({ type: 'pkcs8', format: 'pem' }),
      })
      const seen = recorder()
      const e = env({ backendUrl: 'https://signed.example.run.app' }, { GCP_INVOKER_KEY: key })
      await worker.fetch(new Request('https://example.com/api/notes'), e)
      await worker.fetch(new Request('https://example.com/api/notes'), e)

      const exchanges = seen.filter((r) => r.url === 'https://oauth2.googleapis.com/token')
      expect(exchanges).toHaveLength(1)
      const form = new URLSearchParams(await exchanges[0].text())
      expect(form.get('grant_type')).toBe('urn:ietf:params:oauth:grant-type:jwt-bearer')
      const claims = JSON.parse(Buffer.from(form.get('assertion')!.split('.')[1], 'base64url').toString())
      expect(claims).toMatchObject({ iss: 'worker@example.iam.gserviceaccount.com', target_audience: 'https://signed.example.run.app' })
      const proxied = seen.filter((r) => r.url !== 'https://oauth2.googleapis.com/token')
      expect(proxied.map((r) => r.headers.get('X-Serverless-Authorization'))).toEqual(['Bearer invoker-token', 'Bearer invoker-token'])
    })

    it('answers 429 once a caller or an address runs out', async () => {
      recorder()
      const byIp = await worker.fetch(new Request('https://example.com/api/notes'), env(undefined, { IP_LIMITER: limiter(false) }))
      expect(byIp.status).toBe(429)
      expect(byIp.headers.get('Retry-After')).toBe('60')

      const caller = limiter(false)
      const request = new Request('https://example.com/api/notes', { headers: { Cookie: 'a=b; session=abc', 'CF-Connecting-IP': '203.0.113.9' } })
      const ip = limiter()
      const byCaller = await worker.fetch(request, env(undefined, { IP_LIMITER: ip, CALLER_LIMITER: caller }))
      expect(byCaller.status).toBe(429)
      expect(ip.limit).toHaveBeenCalledWith({ key: 'example.com:203.0.113.9' })
      const callerKey = caller.limit.mock.calls[0] as unknown as [{ key: string }]
      expect(callerKey[0].key).toMatch(/^example\.com:[0-9a-f]{32}$/)
      expect(callerKey[0].key).not.toContain('abc')
    })

    it('answers 503 without a backend and 502 when it is unreachable', async () => {
      recorder()
      expect((await worker.fetch(new Request('https://example.com/api/notes'), env(null))).status).toBe(503)

      global.fetch = vi.fn(async () => { throw new TypeError('fetch failed') }) as typeof fetch
      vi.spyOn(console, 'error').mockImplementation(() => {})
      expect((await worker.fetch(new Request('https://example.com/api/notes'), env())).status).toBe(502)
    })
  })

  it('signs a JWT that the public key verifies', async () => {
    const { privateKey, publicKey } = generateKeyPairSync('rsa', { modulusLength: 2048 })
    const jwt: string = await signJwt(
      { client_email: 'a@b', private_key_id: 'k', private_key: privateKey.export({ type: 'pkcs8', format: 'pem' }) },
      { sub: 'a@b' },
    )
    const [header, payload, signature] = jwt.split('.')
    expect(JSON.parse(Buffer.from(header, 'base64url').toString())).toEqual({ alg: 'RS256', typ: 'JWT', kid: 'k' })
    expect(createVerify('RSA-SHA256').update(`${header}.${payload}`).verify(publicKey, signature, 'base64url')).toBe(true)
  })
})
