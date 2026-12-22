import { act, renderHook } from '@testing-library/react'
import { decodeCredential, useGoogleAuth } from './useGoogleAuth'

function credential(payload: Record<string, unknown>): string {
  const json = JSON.stringify(payload)
  const base64url = btoa(String.fromCharCode(...new TextEncoder().encode(json)))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '')
  return `header.${base64url}.signature`
}

describe('decodeCredential', () => {
  it('reads the identity claims out of the payload', () => {
    const user = decodeCredential(
      credential({ sub: '1234567890', email: 'ada@example.com', name: 'Ada Lovelace' }),
    )

    expect(user).toEqual({ id: '1234567890', email: 'ada@example.com', name: 'Ada Lovelace' })
  })

  it('falls back to the email when the token carries no name', () => {
    const user = decodeCredential(credential({ sub: '1', email: 'ada@example.com' }))

    expect(user.name).toBe('ada@example.com')
  })

  it('decodes multi-byte characters in a name correctly', () => {
    const user = decodeCredential(
      credential({ sub: '1', email: 'a@example.com', name: 'Ædwarð Gørman 東京' }),
    )

    expect(user.name).toBe('Ædwarð Gørman 東京')
  })

  it('handles a payload whose base64url encoding contains - and _', () => {
    const name = 'ÿÿÿ?>?>'
    const user = decodeCredential(credential({ sub: '1', email: 'a@b.c', name }))

    expect(user.name).toBe(name)
  })
})

const STORAGE_KEY = 'app:session'
const ada = { id: '1', email: 'ada@example.com', name: 'Ed' }

function credentialExpiringIn(seconds: number): string {
  return credential({ sub: '1', email: 'ada@example.com', name: 'Ed', exp: Math.floor(Date.now() / 1000) + seconds })
}

function storeSession(secondsLeft: number) {
  sessionStorage.setItem(STORAGE_KEY, JSON.stringify({ user: ada, expiresAt: new Date(Date.now() + secondsLeft * 1000).toISOString() }))
}

function fakeSessions(expiresInSeconds = 3600) {
  return {
    createSession: vi.fn().mockResolvedValue({ expiresAt: new Date(Date.now() + expiresInSeconds * 1000).toISOString() }),
    deleteSession: vi.fn().mockResolvedValue(undefined),
  }
}

function stubGoogle() {
  const id = {
    initialize: vi.fn(),
    renderButton: vi.fn(),
    prompt: vi.fn(),
    disableAutoSelect: vi.fn(),
  }
  window.google = { accounts: { id } }
  return id
}

function googleCallback(id: ReturnType<typeof stubGoogle>) {
  return (id.initialize.mock.calls[0][0] as { callback: (response: { credential: string }) => void }).callback
}

describe('useGoogleAuth', () => {
  beforeEach(() => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
  })

  afterEach(() => {
    delete process.env.VITE_GOOGLE_CLIENT_ID
    sessionStorage.clear()
    delete window.google
  })

  it('initialises with auto_select and prompts when there is nothing to restore', () => {
    const id = stubGoogle()

    renderHook(() => useGoogleAuth(fakeSessions()))

    expect(id.initialize).toHaveBeenCalledWith(expect.objectContaining({ auto_select: true }))
    expect(id.prompt).toHaveBeenCalled()
  })

  it('renders the button at its container width, within Google\'s 200-400px range', () => {
    const id = stubGoogle()
    const { result } = renderHook(() => useGoogleAuth(fakeSessions()))

    const widthFor = (clientWidth: number) => {
      const element = document.createElement('div')
      Object.defineProperty(element, 'clientWidth', { value: clientWidth })
      result.current.renderButton(element)
      return id.renderButton.mock.lastCall![1].width
    }

    expect(widthFor(288)).toBe(288)
    expect(widthFor(0)).toBe(200)
    expect(widthFor(900)).toBe(400)
  })

  it('restores an unexpired session on mount without prompting', () => {
    storeSession(3600)
    const id = stubGoogle()

    const { result } = renderHook(() => useGoogleAuth(fakeSessions()))

    expect(result.current.user).toEqual(ada)
    expect(id.prompt).not.toHaveBeenCalled()
  })

  it('discards an expired session and prompts instead', () => {
    storeSession(-60)
    const id = stubGoogle()

    const { result } = renderHook(() => useGoogleAuth(fakeSessions()))

    expect(result.current.user).toBeNull()
    expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
    expect(id.prompt).toHaveBeenCalled()
  })

  it('survives corrupt storage', () => {
    sessionStorage.setItem(STORAGE_KEY, 'not json')
    stubGoogle()

    const { result } = renderHook(() => useGoogleAuth(fakeSessions()))

    expect(result.current.user).toBeNull()
    expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
  })

  it('hands the credential to the backend for a cookie and never stores the token', async () => {
    const id = stubGoogle()
    const sessions = fakeSessions()
    const issued = credentialExpiringIn(3600)

    const { result } = renderHook(() => useGoogleAuth(sessions))
    await act(async () => googleCallback(id)({ credential: issued }))

    expect(sessions.createSession).toHaveBeenCalledWith({ idToken: issued })
    expect(result.current.user?.email).toBe('ada@example.com')
    expect(sessionStorage.getItem(STORAGE_KEY)).not.toContain(issued)
  })

  it('offers a developer sign-in in dev mode when no client id is set', async () => {
    delete process.env.VITE_GOOGLE_CLIENT_ID
    const sessions = fakeSessions()
    const { result } = renderHook(() => useGoogleAuth(sessions))
    expect(result.current.error).toBeNull()
    expect(result.current.ready).toBe(true)

    const element = document.createElement('div')
    result.current.renderButton(element)
    await act(async () => element.querySelector('button')!.click())

    expect(sessions.createSession).toHaveBeenCalledWith({ idToken: 'dev' })
    expect(result.current.user?.name).toBe('Developer')
  })

  it('stays signed out and says so when the backend refuses the credential', async () => {
    const id = stubGoogle()
    const sessions = fakeSessions()
    sessions.createSession.mockRejectedValue(new Error('invalid token'))

    const { result } = renderHook(() => useGoogleAuth(sessions))
    await act(async () => googleCallback(id)({ credential: credentialExpiringIn(3600) }))

    expect(result.current.user).toBeNull()
    expect(result.current.error).toBe('Failed to start your session')
  })

  it('ends the session, clears storage and disables auto-select on sign out', async () => {
    storeSession(3600)
    const id = stubGoogle()
    const sessions = fakeSessions()

    const { result } = renderHook(() => useGoogleAuth(sessions))
    await act(async () => result.current.signOut())

    expect(sessions.deleteSession).toHaveBeenCalled()
    expect(id.disableAutoSelect).toHaveBeenCalled()
    expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
    expect(result.current.user).toBeNull()
  })

  it('keeps the user until the cookie is cleared, so nothing reloads with the old one', async () => {
    storeSession(3600)
    let cleared = () => {}
    const sessions = { ...fakeSessions(), deleteSession: () => new Promise<void>((resolve) => { cleared = resolve }) }

    const { result } = renderHook(() => useGoogleAuth(sessions))
    act(() => void result.current.signOut())
    expect(result.current.user).not.toBeNull()

    await act(async () => cleared())
    expect(result.current.user).toBeNull()
  })

  it('stays signed in when the cookie could not be cleared', async () => {
    storeSession(3600)
    const id = stubGoogle()
    const sessions = { ...fakeSessions(), deleteSession: vi.fn().mockRejectedValue(new Error('offline')) }

    const { result } = renderHook(() => useGoogleAuth(sessions))
    await act(() => expect(result.current.signOut()).rejects.toThrow("still signed in"))

    expect(result.current.user).not.toBeNull()
    expect(sessionStorage.getItem(STORAGE_KEY)).not.toBeNull()
    expect(id.disableAutoSelect).not.toHaveBeenCalled()
  })

  it('signs out and asks for a fresh credential when the session expires', () => {
    vi.useFakeTimers()
    try {
      storeSession(3600)
      const id = stubGoogle()

      const { result } = renderHook(() => useGoogleAuth(fakeSessions()))
      expect(result.current.user).not.toBeNull()

      act(() => vi.advanceTimersByTime(3600 * 1000))

      expect(result.current.user).toBeNull()
      expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
      expect(id.disableAutoSelect).not.toHaveBeenCalled()
      expect(id.prompt).toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
    }
  })

  it('reports whether expire ended a session, so a signed-out 401 is left alone', () => {
    storeSession(3600)
    stubGoogle()
    const { result } = renderHook(() => useGoogleAuth(fakeSessions()))

    let first = false
    let second = true
    act(() => {
      first = result.current.expire()
    })
    act(() => {
      second = result.current.expire()
    })

    expect(first).toBe(true)
    expect(second).toBe(false)
  })
})
