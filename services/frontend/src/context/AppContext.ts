import { createContext, useContext } from 'react'
import type { GoogleUser } from '../hooks/useGoogleAuth'
import type { Api, CurrentUser } from '../lib/api'
import type { RuntimeConfig } from '../lib/config'
import type { Theme } from '../lib/theme'

export interface AppContextValue {
  user: GoogleUser | null
  api: Api
  authError: string | null
  authReady: boolean
  renderSignInButton: (element: HTMLElement) => void
  signOut: () => Promise<void>
  theme: Theme
  toggleTheme: () => void
  profile: CurrentUser | null
  profileError: string | null
  setProfile: (profile: CurrentUser) => void
  config: RuntimeConfig
}

export const AppContext = createContext<AppContextValue | null>(null)

export function useApp(): AppContextValue {
  const ctx = useContext(AppContext)
  if (!ctx) throw new Error('useApp must be used within AppProvider')
  return ctx
}
