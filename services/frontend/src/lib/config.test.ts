import { DEFAULT_SITE_NAME, resolveConfig } from './config'

const site = { siteUrl: window.location.origin, siteName: DEFAULT_SITE_NAME }

function mockFetch(impl: () => Promise<Partial<Response>>) {
  const fetchMock = vi.fn(impl)
  globalThis.fetch = fetchMock as unknown as typeof fetch
  return fetchMock
}

const originalFetch = globalThis.fetch

afterEach(() => {
  globalThis.fetch = originalFetch
})

describe('resolveConfig', () => {
  it('uses every field from config.json when present', async () => {
    const config = {
      version: 'v1.2.3',
      environment: 'staging',
      siteUrl: 'https://staging.example.com',
      siteName: 'Example',
      githubRepo: 'owner/repo',
    }
    mockFetch(() => Promise.resolve({ ok: true, json: () => Promise.resolve(config) }))

    await expect(resolveConfig()).resolves.toEqual(config)
  })

  it('falls back to the page origin and the default name, with no version or environment, when config.json is missing (404)', async () => {
    mockFetch(() => Promise.resolve({ ok: false, status: 404 }))

    await expect(resolveConfig()).resolves.toEqual(site)
  })

  it('falls back when config.json is not valid JSON', async () => {
    mockFetch(() => Promise.resolve({ ok: true, json: () => Promise.reject(new Error('bad json')) }))

    await expect(resolveConfig()).resolves.toEqual(site)
  })

  it('falls back when config.json is empty', async () => {
    mockFetch(() => Promise.resolve({ ok: true, json: () => Promise.resolve({}) }))

    await expect(resolveConfig()).resolves.toEqual(site)
  })

  it('falls back when the fetch itself fails', async () => {
    mockFetch(() => Promise.reject(new Error('network error')))

    await expect(resolveConfig()).resolves.toEqual(site)
  })

  it('leaves version and environment undefined when they are not non-empty strings', async () => {
    mockFetch(() =>
      Promise.resolve({ ok: true, json: () => Promise.resolve({ version: '', environment: 42 }) }),
    )

    await expect(resolveConfig()).resolves.toEqual(site)
  })
})
