import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { CurrentUser } from '../lib/api'
import { renderWithApp } from '../testUtils'
import { NavBar } from './NavBar'

const author = { id: 'uid-1', email: 'a@b.com', name: 'Ada Lovelace' }
const profile: CurrentUser = {
  id: 'uid-1',
  username: 'calm-smiling-kestrel',
  bio: '',
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
}

describe('NavBar', () => {
  it('renders the brand and theme toggle, with no account panel open by default', () => {
    renderWithApp(<NavBar />)
    expect(screen.getByRole('link', { name: 'Example App' })).toHaveAttribute('href', '/')
    expect(screen.getByRole('button', { name: 'Toggle dark mode' })).toBeInTheDocument()
    expect(screen.queryByRole('dialog', { name: 'Account' })).not.toBeInTheDocument()
  })

  it('toggles the theme when the icon button is clicked', async () => {
    const toggleTheme = vi.fn()
    renderWithApp(<NavBar />, { context: { toggleTheme } })

    await userEvent.click(screen.getByRole('button', { name: 'Toggle dark mode' }))
    expect(toggleTheme).toHaveBeenCalledTimes(1)
  })

  it('opens the account panel with New note and Sign out when signed in', async () => {
    const signOut = vi.fn().mockResolvedValue(undefined)
    renderWithApp(<NavBar />, { context: { user: author, profile, signOut } })

    await userEvent.click(screen.getByRole('button', { name: 'Account' }))
    const dialog = screen.getByRole('dialog', { name: 'Account' })
    expect(dialog).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'New note' })).toHaveAttribute('href', '/note/new')

    await userEvent.click(screen.getByRole('button', { name: 'Sign out' }))
    expect(signOut).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('dialog', { name: 'Account' })).not.toBeInTheDocument()
  })

  it('identifies the caller by username, with their email beneath it', async () => {
    renderWithApp(<NavBar />, { context: { user: author, profile } })

    await userEvent.click(screen.getByRole('button', { name: 'Account' }))

    expect(screen.getAllByText('calm-smiling-kestrel')[0]).toBeInTheDocument()
    expect(screen.getByText('a@b.com')).toBeInTheDocument()
    expect(screen.queryByText('Ada Lovelace')).not.toBeInTheDocument()
  })

  it('takes the account button initial from the username', async () => {
    renderWithApp(<NavBar />, { context: { user: author, profile } })

    expect(screen.getByRole('button', { name: 'Account' })).toHaveTextContent('C')
  })

  it('offers the Google sign-in button in the panel when signed out', async () => {
    const renderSignInButton = vi.fn()
    renderWithApp(<NavBar />, { context: { renderSignInButton } })

    await userEvent.click(screen.getByRole('button', { name: 'Account' }))
    expect(screen.getByText('Sign in to write and manage what you publish.')).toBeInTheDocument()
    expect(renderSignInButton).toHaveBeenCalled()
  })

  it('closes the panel on backdrop click', async () => {
    renderWithApp(<NavBar />, { context: { user: author } })

    await userEvent.click(screen.getByRole('button', { name: 'Account' }))
    expect(screen.getByRole('dialog', { name: 'Account' })).toBeInTheDocument()

    const backdrop = screen.getByRole('dialog', { name: 'Account' }).parentElement!
    await userEvent.click(backdrop)
    expect(screen.queryByRole('dialog', { name: 'Account' })).not.toBeInTheDocument()
  })
})
