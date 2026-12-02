import { render, screen, waitFor } from '@testing-library/react'
import { ApiError, type User } from '../lib/api'
import { useApp } from './AppContext'
import { AppProvider } from './AppProvider'

const { mockGetCurrentUser, mockPutUser } = vi.hoisted(() => ({
  mockGetCurrentUser: vi.fn(),
  mockPutUser: vi.fn(),
}))

vi.mock('../hooks/useGoogleAuth', () => ({
  useGoogleAuth: () => ({
    user: { id: 'uid-1', email: 'a@b.com', name: 'Ada' },
    authHeaders: {},
    error: null,
    ready: true,
    renderButton: () => {},
    signOut: () => {},
  }),
}))

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  createApi: () => ({ getCurrentUser: mockGetCurrentUser, putUser: mockPutUser }),
}))

const profile: User = {
  username: 'calm-smiling-kestrel',
  bio: '',
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
}

function Probe() {
  const { profile: found, profileError } = useApp()
  return (
    <>
      <span data-testid="username">{found?.username ?? 'none'}</span>
      <span data-testid="error">{profileError ?? ''}</span>
    </>
  )
}

function renderProvider() {
  return render(
    <AppProvider config={{ siteUrl: 'https://app.example.com', siteName: 'Example App', backendUrl: 'http://api.test' }}>
      <Probe />
    </AppProvider>,
  )
}

describe('AppProvider', () => {
  beforeEach(() => {
    mockGetCurrentUser.mockReset()
    mockPutUser.mockReset()
  })

  it('uses the profile the caller already holds', async () => {
    mockGetCurrentUser.mockResolvedValue(profile)
    renderProvider()

    await waitFor(() =>
      expect(screen.getByTestId('username')).toHaveTextContent('calm-smiling-kestrel'),
    )
    expect(mockPutUser).not.toHaveBeenCalled()
  })

  it('creates a profile when the caller has none', async () => {
    mockGetCurrentUser.mockRejectedValue(new ApiError(404, 'user not found'))
    mockPutUser.mockResolvedValue(profile)
    renderProvider()

    await waitFor(() =>
      expect(screen.getByTestId('username')).toHaveTextContent('calm-smiling-kestrel'),
    )
    expect(mockPutUser).toHaveBeenCalledWith({})
  })

  it('does not create a profile when the lookup fails for another reason', async () => {
    mockGetCurrentUser.mockRejectedValue(new ApiError(500, 'internal error'))
    renderProvider()

    await waitFor(() => expect(screen.getByTestId('error')).toHaveTextContent('internal error'))
    expect(screen.getByTestId('username')).toHaveTextContent('none')
    expect(mockPutUser).not.toHaveBeenCalled()
  })
})
