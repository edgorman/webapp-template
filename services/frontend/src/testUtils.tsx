import { render } from '@testing-library/react'
import type { ReactElement } from 'react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { AppContext, type AppContextValue } from './context/AppContext'
import type { Api, Note } from './lib/api'

export function fakeAppContext(overrides: Partial<AppContextValue> = {}): AppContextValue {
  return {
    user: null,
    api: {} as Api,
    authError: null,
    authReady: true,
    renderSignInButton: () => {},
    signOut: async () => {},
    theme: 'light',
    toggleTheme: () => {},
    profile: null,
    profileError: null,
    setProfile: () => {},
    config: { siteUrl: 'https://app.example.com', siteName: 'Example App' },
    ...overrides,
  }
}

interface Options {
  context?: Partial<AppContextValue>
  route?: string
  path?: string
}

export function renderWithApp(ui: ReactElement, { context, route = '/', path = route }: Options = {}) {
  return render(
    <MemoryRouter initialEntries={[route]}>
      <AppContext.Provider value={fakeAppContext(context)}>
        <Routes>
          <Route path={path} element={ui} />
        </Routes>
      </AppContext.Provider>
    </MemoryRouter>,
  )
}

export function note(overrides: Partial<Note> = {}): Note {
  return {
    id: 'note1',
    authorUsername: 'calm-smiling-kestrel',
    title: 'Untitled',
    body: 'hello',
    visibility: 'public',
    createdAt: '2026-08-01T00:00:00Z',
    updatedAt: '2026-08-01T00:00:00Z',
    ...overrides,
  }
}
