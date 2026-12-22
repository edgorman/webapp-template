import { useCallback, useEffect, useRef, useState } from 'react'
import type { GoogleCredentialResponse } from '../types/google'

const SCRIPT_ELEMENT_ID = 'google-identity-services'
const STORAGE_KEY = 'app:session'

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

// The session itself is an HttpOnly cookie; this remembers only who holds it and until when.
interface StoredSession {
  user: GoogleUser
  expiresAt: string
}

function restoreSession(): StoredSession | null {
  const restored = withStorage(() => {
    const stored = JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? 'null') as StoredSession | null
    if (!stored?.user?.id || !(Date.parse(stored.expiresAt) > Date.now())) return null
    return stored
  })

  if (!restored) clearSession()
  return restored ?? null
}

function persistSession(session: StoredSession) {
  withStorage(() => sessionStorage.setItem(STORAGE_KEY, JSON.stringify(session)))
}

function clearSession() {
  withStorage(() => sessionStorage.removeItem(STORAGE_KEY))
}

export interface SessionApi {
  createSession: (body: { idToken: string }) => Promise<{ expiresAt: string }>
  deleteSession: () => Promise<void>
}

export interface UseGoogleAuthResult {
  user: GoogleUser | null
  error: string | null
  ready: boolean
  renderButton: (element: HTMLElement) => void
  signOut: () => Promise<void>
  expire: () => boolean
}

export function useGoogleAuth(sessions: SessionApi): UseGoogleAuthResult {
  const CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID
  // `moon run :dev` without a client id: the local backend's DEV_AUTH accepts the token "dev".
  const devSignIn = import.meta.env.DEV && !CLIENT_ID

  const [restored] = useState(restoreSession)
  const [session, setSession] = useState<StoredSession | null>(restored)
  const [credentialError, setCredentialError] = useState<string | null>(null)
  const [ready, setReady] = useState(devSignIn)
  const initialized = useRef(false)

  const error = CLIENT_ID || devSignIn
    ? credentialError
    : 'Google sign-in is not configured (missing VITE_GOOGLE_CLIENT_ID)'

  const startSession = useCallback(
    (idToken: string, user: GoogleUser) => {
      sessions
        .createSession({ idToken })
        .then(({ expiresAt }) => {
          const started = { user, expiresAt }
          persistSession(started)
          setSession(started)
          setCredentialError(null)
        })
        .catch(() => setCredentialError('Failed to start your session'))
    },
    [sessions],
  )

  const handleCredentialResponse = useCallback(
    (response: GoogleCredentialResponse) => {
      let user: GoogleUser
      try {
        user = decodeCredential(response.credential)
      } catch {
        setCredentialError('Failed to read the Google sign-in response')
        return
      }
      startSession(response.credential, user)
    },
    [startSession],
  )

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
    if (devSignIn) {
      const button = document.createElement('button')
      button.type = 'button'
      button.textContent = 'Sign in as a developer'
      button.onclick = () => startSession('dev', { id: 'dev', email: 'dev@localhost', name: 'Developer' })
      element.replaceChildren(button)
      return
    }
    if (!window.google || !initialized.current) return

    window.google.accounts.id.renderButton(element, {
      type: 'standard',
      theme: 'outline',
      size: 'medium',
      width: Math.min(400, Math.max(200, element.clientWidth)),
    })
  }, [devSignIn, startSession])

  const signOut = useCallback(() => {
    // Script can't clear the cookie, so nobody is signed out until the backend has. Pages also reload
    // what they show when the user goes.
    return sessions.deleteSession().then(
      () => {
        window.google?.accounts.id.disableAutoSelect()
        clearSession()
        setSession(null)
      },
      () => {
        throw new Error("Couldn't sign you out, so you're still signed in. Try again.")
      },
    )
  }, [sessions])

  const signedIn = useRef(!!restored)
  useEffect(() => {
    signedIn.current = !!session
  }, [session])

  // A 401 while signed out is the caller's to handle, so only a live session is ended here.
  const expire = useCallback(() => {
    if (!signedIn.current) return false
    signedIn.current = false
    clearSession()
    setSession(null)
    window.google?.accounts.id.prompt()
    return true
  }, [])

  const expiresAt = session?.expiresAt
  useEffect(() => {
    if (!expiresAt) return
    const timeoutId = window.setTimeout(expire, Math.max(0, Date.parse(expiresAt) - Date.now()))
    return () => window.clearTimeout(timeoutId)
  }, [expiresAt, expire])

  return { user: session?.user ?? null, error, ready, renderButton, signOut, expire }
}
