import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { ApiError, type Api, type CurrentUser } from '../lib/api'
import { fakeAppContext, renderWithApp } from '../testUtils'
import { AccountPanel } from './AccountPanel'

const user = { id: 'uid-1', email: 'a@b.com', name: 'Ada Lovelace' }
const profile: CurrentUser = {
  id: 'uid-1',
  username: 'calm-smiling-kestrel',
  bio: '',
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
}
const site = fakeAppContext().config

describe('AccountPanel', () => {
  it('still offers the sign-in button after a failed sign-in', () => {
    const renderSignInButton = vi.fn()
    renderWithApp(<AccountPanel onClose={() => {}} />, { context: { authError: 'Failed to start your session', renderSignInButton } })
    expect(screen.getByRole('alert')).toHaveTextContent('Failed to start your session')
    expect(renderSignInButton).toHaveBeenCalled()
  })

  it('renders neither a version link nor a staging badge when neither is set', () => {
    renderWithApp(<AccountPanel onClose={() => {}} />)
    expect(screen.queryByText('staging')).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /^v/ })).not.toBeInTheDocument()
  })

  it('shows a staging badge and a version link to the GitHub release on staging', () => {
    const config = { ...site, version: 'v1.2.3', environment: 'staging', githubRepo: 'owner/repo' }
    renderWithApp(<AccountPanel onClose={() => {}} />, { context: { config } })
    expect(screen.getByText('staging')).toBeInTheDocument()
    const link = screen.getByRole('link', { name: 'v1.2.3' })
    expect(link).toHaveAttribute('href', 'https://github.com/owner/repo/releases/tag/v1.2.3')
    expect(link).toHaveAttribute('target', '_blank')
  })

  it('shows the version link but no staging badge on production', () => {
    const config = { ...site, version: 'v1.4.0', environment: 'production', githubRepo: 'owner/repo' }
    renderWithApp(<AccountPanel onClose={() => {}} />, { context: { config } })
    expect(screen.getByRole('link', { name: 'v1.4.0' })).toBeInTheDocument()
    expect(screen.queryByText('staging')).not.toBeInTheDocument()
    expect(screen.queryByText('production')).not.toBeInTheDocument()
  })

  it('renames the caller and keeps the profile the backend answers with', async () => {
    const renamed = { ...profile, username: 'ada' }
    const putUser = vi.fn().mockResolvedValue(renamed)
    const setProfile = vi.fn()
    const api = { putUser } as unknown as Api
    renderWithApp(<AccountPanel onClose={() => {}} />, { context: { api, user, profile, setProfile } })

    const field = screen.getByLabelText('Username')
    expect(field).toHaveValue('calm-smiling-kestrel')
    await userEvent.clear(field)
    await userEvent.type(field, 'ada')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(putUser).toHaveBeenCalledWith({ username: 'ada' })
    expect(setProfile).toHaveBeenCalledWith(renamed)
  })

  it('says why a rename was refused', async () => {
    const putUser = vi.fn().mockRejectedValue(new ApiError(409, 'username already taken'))
    const api = { putUser } as unknown as Api
    renderWithApp(<AccountPanel onClose={() => {}} />, { context: { api, user, profile } })

    await userEvent.type(screen.getByLabelText('Username'), 'x')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('username already taken')
  })

  it('deletes the account after confirming, then signs out', async () => {
    const deleteUser = vi.fn().mockResolvedValue(undefined)
    const signOut = vi.fn().mockResolvedValue(undefined)
    const onClose = vi.fn()
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(true)
    const api = { deleteUser } as unknown as Api
    renderWithApp(<AccountPanel onClose={onClose} />, { context: { api, user, profile, signOut } })

    await userEvent.click(screen.getByRole('button', { name: 'Delete account' }))

    expect(confirm).toHaveBeenCalled()
    expect(deleteUser).toHaveBeenCalled()
    expect(signOut).toHaveBeenCalled()
    expect(onClose).toHaveBeenCalled()
    confirm.mockRestore()
  })

  it('stays open and says so when signing out fails, whether asked for or after deleting the account', async () => {
    const signOut = vi.fn().mockRejectedValue(new Error('still signed in'))
    const onClose = vi.fn()
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(true)
    const api = { deleteUser: vi.fn().mockResolvedValue(undefined) } as unknown as Api
    renderWithApp(<AccountPanel onClose={onClose} />, { context: { api, user, profile, signOut } })

    await userEvent.click(screen.getByRole('button', { name: 'Sign out' }))
    expect(await screen.findByText('still signed in')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign out' })).toBeEnabled()

    await userEvent.click(screen.getByRole('button', { name: 'Delete account' }))
    expect(await screen.findByText(/Your account is deleted, but/)).toBeInTheDocument()
    expect(onClose).not.toHaveBeenCalled()
    confirm.mockRestore()
  })

  it('keeps the account when the confirmation is dismissed', async () => {
    const deleteUser = vi.fn()
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false)
    const api = { deleteUser } as unknown as Api
    renderWithApp(<AccountPanel onClose={() => {}} />, { context: { api, user, profile } })

    await userEvent.click(screen.getByRole('button', { name: 'Delete account' }))

    expect(deleteUser).not.toHaveBeenCalled()
    confirm.mockRestore()
  })

  it('says when the profile could not be loaded', () => {
    renderWithApp(<AccountPanel onClose={() => {}} />, { context: { user, profileError: 'internal error' } })
    expect(screen.getByText('Profile unavailable')).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('internal error')
  })
})
