import { ApiError, SESSION_EXPIRED, createApi } from './api'

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function mockFetch(response: Response) {
  const fetchMock = vi.fn().mockResolvedValue(response)
  globalThis.fetch = fetchMock as unknown as typeof fetch
  return fetchMock
}

const sent = (fetchMock: ReturnType<typeof mockFetch>, call = 0) => fetchMock.mock.calls[call][0] as Request

const originalFetch = globalThis.fetch
const origin = window.location.origin

afterEach(() => {
  globalThis.fetch = originalFetch
})

describe('createApi', () => {
  it('calls the site\'s own /api, with no credential header: the session cookie carries it', async () => {
    const fetchMock = mockFetch(json({ notes: [], hasMore: false }))

    await createApi('/api').listNotes()

    const request = sent(fetchMock)
    expect(request.url).toBe(`${origin}/api/notes`)
    expect(request.method).toBe('GET')
    expect(request.headers.get('Authorization')).toBeNull()
    expect(request.credentials).toBe('same-origin')
  })

  it('carries listNotes params on the query string', async () => {
    const fetchMock = mockFetch(json({ notes: [], hasMore: false }))

    await createApi('/api').listNotes({ limit: 10, startAfter: '2026-08-01T00:00:00Z' })

    expect(sent(fetchMock).url).toBe(`${origin}/api/notes?limit=10&startAfter=2026-08-01T00%3A00%3A00Z`)
  })

  it('serialises a JSON body for writes', async () => {
    const fetchMock = mockFetch(json({ id: 'note1' }, 201))

    await createApi('/api').createNote({ title: 'Hello', body: '', visibility: 'public' })

    const request = sent(fetchMock)
    expect(request.method).toBe('POST')
    expect(request.headers.get('Content-Type')).toBe('application/json')
    expect(await request.json()).toEqual({ title: 'Hello', body: '', visibility: 'public' })
  })

  it('exchanges an ID token for a session, and ends it', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(json({ expiresAt: '2026-08-01T01:00:00Z' }))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
    globalThis.fetch = fetchMock as unknown as typeof fetch
    const api = createApi('/api')

    await expect(api.createSession({ idToken: 'token' })).resolves.toEqual({ expiresAt: '2026-08-01T01:00:00Z' })
    await api.deleteSession()

    expect(sent(fetchMock, 0).url).toBe(`${origin}/api/session`)
    expect(await sent(fetchMock, 0).json()).toEqual({ idToken: 'token' })
    expect(sent(fetchMock, 1).method).toBe('DELETE')
  })

  it('returns without parsing a body on 204', async () => {
    mockFetch(new Response(null, { status: 204 }))

    await expect(createApi('/api').deleteNote('note1')).resolves.toBeUndefined()
  })

  it('throws an ApiError carrying the status and the API error message', async () => {
    mockFetch(json({ error: 'user not found' }, 404))

    const error = await createApi('/api')
      .getUser('missing')
      .catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).status).toBe(404)
    expect((error as ApiError).message).toBe('user not found')
  })

  it('escapes an id that arrives from the API', async () => {
    const fetchMock = mockFetch(json({ id: 'a/b' }))

    await createApi('/api').getNote('a/b')

    expect(sent(fetchMock).url).toBe(`${origin}/api/notes/a%2Fb`)
  })

  it('falls back to the status when the error body is not JSON', async () => {
    mockFetch(new Response('Bad Gateway', { status: 502 }))

    const error = await createApi('/api')
      .listNotes()
      .catch((e: unknown) => e)

    expect((error as ApiError).message).toContain('502')
  })

  it('ends the session and says so when the backend refuses the credential', async () => {
    mockFetch(json({ error: 'invalid token' }, 401))
    const onUnauthorized = vi.fn().mockReturnValue(true)

    const error = await createApi('/api', onUnauthorized)
      .updateNote('note1', { title: '', body: '', visibility: 'public' })
      .catch((e: unknown) => e)

    expect(onUnauthorized).toHaveBeenCalled()
    expect(error).toEqual(new ApiError(401, SESSION_EXPIRED))
  })

  it('leaves a signed-out 401 to the caller', async () => {
    mockFetch(json({ error: 'missing credential' }, 401))
    const onUnauthorized = vi.fn().mockReturnValue(false)

    const error = await createApi('/api', onUnauthorized)
      .createNote({ title: '', body: '', visibility: 'public' })
      .catch((e: unknown) => e)

    expect((error as ApiError).message).toBe('missing credential')
  })
})
