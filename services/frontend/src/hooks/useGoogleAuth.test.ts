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

const STORAGE_KEY = 'app:google-credential'

function credentialExpiringIn(seconds: number): string {
  return credential({
    sub: '1',
    email: 'ada@example.com',
    name: 'Ed',
    exp: Math.floor(Date.now() / 1000) + seconds,
  })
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

describe('useGoogleAuth', () => {
  afterEach(() => {
    delete process.env.VITE_GOOGLE_CLIENT_ID
    sessionStorage.clear()
    delete window.google
  })

  it('initialises with auto_select and prompts when there is nothing to restore', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    const id = stubGoogle()

    renderHook(() => useGoogleAuth())

    expect(id.initialize).toHaveBeenCalledWith(expect.objectContaining({ auto_select: true }))
    expect(id.prompt).toHaveBeenCalled()
  })

  it('renders the button at its container width, within Google\'s 200-400px range', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    const id = stubGoogle()
    const { result } = renderHook(() => useGoogleAuth())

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

  it('restores an unexpired cached credential on mount', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    sessionStorage.setItem(STORAGE_KEY, credentialExpiringIn(3600))
    const id = stubGoogle()

    const { result } = renderHook(() => useGoogleAuth())

    expect(result.current.user).toEqual({ id: '1', email: 'ada@example.com', name: 'Ed' })
    expect(result.current.authHeaders.Authorization).toMatch(/^Bearer /)
    expect(id.prompt).not.toHaveBeenCalled()
  })

  it('discards an expired cached credential and prompts instead', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    sessionStorage.setItem(STORAGE_KEY, credentialExpiringIn(-60))
    const id = stubGoogle()

    const { result } = renderHook(() => useGoogleAuth())

    expect(result.current.user).toBeNull()
    expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
    expect(id.prompt).toHaveBeenCalled()
  })

  it('discards a cached credential with no expiry', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    sessionStorage.setItem(STORAGE_KEY, credential({ sub: '1', email: 'ada@example.com' }))
    stubGoogle()

    const { result } = renderHook(() => useGoogleAuth())

    expect(result.current.user).toBeNull()
  })

  it('survives a corrupt cached credential', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    sessionStorage.setItem(STORAGE_KEY, 'not-a-jwt')
    stubGoogle()

    const { result } = renderHook(() => useGoogleAuth())

    expect(result.current.user).toBeNull()
    expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
  })

  it('caches the credential Google hands back so the next load can restore it', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    const id = stubGoogle()
    const issued = credentialExpiringIn(3600)

    const { result } = renderHook(() => useGoogleAuth())
    const config = id.initialize.mock.calls[0][0] as {
      callback: (response: { credential: string }) => void
    }
    act(() => config.callback({ credential: issued }))

    expect(sessionStorage.getItem(STORAGE_KEY)).toBe(issued)
    expect(result.current.user?.email).toBe('ada@example.com')
  })

  it('clears the cache and disables auto-select on sign out', () => {
    process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
    sessionStorage.setItem(STORAGE_KEY, credentialExpiringIn(3600))
    const id = stubGoogle()

    const { result } = renderHook(() => useGoogleAuth())
    act(() => result.current.signOut())

    expect(id.disableAutoSelect).toHaveBeenCalled()
    expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
    expect(result.current.user).toBeNull()
  })

  it('signs out and asks for a fresh credential when the restored one expires', () => {
    vi.useFakeTimers()
    try {
      process.env.VITE_GOOGLE_CLIENT_ID = 'test-client-id'
      sessionStorage.setItem(STORAGE_KEY, credentialExpiringIn(3600))
      const id = stubGoogle()

      const { result } = renderHook(() => useGoogleAuth())
      expect(result.current.user).not.toBeNull()

      act(() => vi.advanceTimersByTime(3600 * 1000))

      expect(result.current.user).toBeNull()
      expect(result.current.authHeaders).toEqual({})
      expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull()
      expect(id.disableAutoSelect).not.toHaveBeenCalled()
      expect(id.prompt).toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
    }
  })
})

