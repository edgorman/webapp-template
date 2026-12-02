import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { useGoogleAuth } from '../hooks/useGoogleAuth'
import { API_BASE, ApiError, createApi, errorMessage, type CurrentUser } from '../lib/api'
import type { RuntimeConfig } from '../lib/config'
import { useTheme } from '../lib/theme'
import { AppContext, type AppContextValue } from './AppContext'

export function AppProvider({
  children,
  config,
}: {
  children: ReactNode
  config: RuntimeConfig
}) {
  // The cookie, not the client, carries the session, so one client serves before and after sign-in.
  const [sessions] = useState(() => createApi(API_BASE))
  const { user, error, ready, renderButton, signOut, expire } = useGoogleAuth(sessions)
  const api = useMemo(() => createApi(API_BASE, expire), [expire])
  const { theme, toggleTheme } = useTheme()

  const [loaded, setLoaded] = useState<{ uid: string; profile: CurrentUser | null; error: string | null } | null>(null)
  const current = user && loaded?.uid === user.id ? loaded : null

  useEffect(() => {
    if (!user) return

    let cancelled = false
    api
      .getCurrentUser()
      .catch((e: unknown) => {
        if (e instanceof ApiError && e.status === 404) return api.putUser({})
        throw e
      })
      .then(
        (found) => {
          if (!cancelled) setLoaded({ uid: user.id, profile: found, error: null })
        },
        (e: unknown) => {
          if (!cancelled) setLoaded({ uid: user.id, profile: null, error: errorMessage(e, 'Failed to load your profile') })
        },
      )
    return () => {
      cancelled = true
    }
  }, [api, user])

  const setProfile = (profile: CurrentUser) => {
    if (user) setLoaded({ uid: user.id, profile, error: null })
  }

  const value: AppContextValue = {
    user,
    api,
    authError: error,
    authReady: ready,
    renderSignInButton: renderButton,
    signOut,
    theme,
    toggleTheme,
    profile: current?.profile ?? null,
    profileError: current?.error ?? null,
    setProfile,
    config,
  }

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>
}
