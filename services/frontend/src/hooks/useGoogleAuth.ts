import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { GoogleCredentialResponse } from '../types/google'

const SCRIPT_ELEMENT_ID = 'google-identity-services'
const AUTH_PROVIDER = 'google'
const STORAGE_KEY = 'app:google-credential'

export interface GoogleUser {
  id: string
  email: string
  name: string
}

interface CredentialPayload {
  sub: string
  email: string
  name?: string
  exp?: number
}

function parseCredential(credential: string): CredentialPayload {
  const base64 = credential.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
  const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0))
  return JSON.parse(new TextDecoder().decode(bytes)) as CredentialPayload
}

function toUser(payload: CredentialPayload): GoogleUser {
  return { id: payload.sub, email: payload.email, name: payload.name ?? payload.email }
}

export function decodeCredential(credential: string): GoogleUser {
  return toUser(parseCredential(credential))
}

function withStorage<T>(fn: () => T): T | undefined {
  try {
    return fn()
  } catch {
    return undefined
  }
}

function restoreCredential(): { credential: string; user: GoogleUser } | null {
  const restored = withStorage(() => {
    const credential = sessionStorage.getItem(STORAGE_KEY)
    if (!credential) return null

    const payload = parseCredential(credential)
    if (!payload.exp || payload.exp * 1000 <= Date.now()) return null
    return { credential, user: toUser(payload) }
  })

  if (!restored) clearCredential()
  return restored ?? null
}

function persistCredential(credential: string) {
  withStorage(() => sessionStorage.setItem(STORAGE_KEY, credential))
}

function clearCredential() {
  withStorage(() => sessionStorage.removeItem(STORAGE_KEY))
}

export interface UseGoogleAuthResult {
  user: GoogleUser | null
  authHeaders: Record<string, string>
  error: string | null
  ready: boolean
  renderButton: (element: HTMLElement) => void
  signOut: () => void
  expire: () => void
}

export function useGoogleAuth(): UseGoogleAuthResult {
  const CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID

  const [restored] = useState(restoreCredential)
  const [user, setUser] = useState<GoogleUser | null>(restored?.user ?? null)
  const [token, setToken] = useState<string | null>(restored?.credential ?? null)
  const [credentialError, setCredentialError] = useState<string | null>(null)
  const [ready, setReady] = useState(false)
  const initialized = useRef(false)

  const error = CLIENT_ID
    ? credentialError
    : 'Google sign-in is not configured (missing VITE_GOOGLE_CLIENT_ID)'

  const handleCredentialResponse = useCallback((response: GoogleCredentialResponse) => {
    try {
      setUser(decodeCredential(response.credential))
      setToken(response.credential)
      setCredentialError(null)
      persistCredential(response.credential)
    } catch {
      setCredentialError('Failed to read the Google sign-in response')
    }
  }, [])

  useEffect(() => {
    if (!CLIENT_ID) return

    const initialize = () => {
      if (initialized.current || !window.google) return

      window.google.accounts.id.initialize({
        client_id: CLIENT_ID,
        callback: handleCredentialResponse,
        auto_select: true,
      })
      initialized.current = true
      setReady(true)

      if (!restored) {
        // prompt() is also what makes auto_select sign a returning user in.
        window.google.accounts.id.prompt()
      }
    }

    if (window.google) {
      initialize()
      return
    }

    const script = document.getElementById(SCRIPT_ELEMENT_ID)
    script?.addEventListener('load', initialize)
    return () => script?.removeEventListener('load', initialize)
  }, [CLIENT_ID, handleCredentialResponse, restored])

  const renderButton = useCallback((element: HTMLElement) => {
    if (!window.google || !initialized.current) return

    window.google.accounts.id.renderButton(element, {
      type: 'standard',
      theme: 'outline',
      size: 'medium',
      width: Math.min(400, Math.max(200, element.clientWidth)),
    })
  }, [])

  const signOut = useCallback(() => {
    window.google?.accounts.id.disableAutoSelect()
    clearCredential()
    setUser(null)
    setToken(null)
  }, [])

  const expire = useCallback(() => {
    clearCredential()
    setUser(null)
    setToken(null)
    window.google?.accounts.id.prompt()
  }, [])

  useEffect(() => {
    if (!token) return
    let exp: number | undefined
    try {
      exp = parseCredential(token).exp
    } catch {
      return
    }
    if (!exp) return
    const timeoutId = window.setTimeout(expire, Math.max(0, exp * 1000 - Date.now()))
    return () => window.clearTimeout(timeoutId)
  }, [token, expire])

  const authHeaders = useMemo(
    (): Record<string, string> =>
      token ? { Authorization: `Bearer ${token}`, 'Authorization-Provider': AUTH_PROVIDER } : {},
    [token],
  )

  return { user, authHeaders, error, ready, renderButton, signOut, expire }
}
