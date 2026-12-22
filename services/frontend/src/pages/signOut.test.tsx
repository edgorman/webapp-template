import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { AppContext } from '../context/AppContext'
import { ApiError, type Api } from '../lib/api'
import { fakeAppContext, note } from '../testUtils'
import { Landing } from './Landing'
import { NoteView } from './NoteView'

const diary = note({ title: 'diary', visibility: 'private' })
const api = {
  listNotes: vi.fn().mockResolvedValueOnce({ notes: [diary], hasMore: false }).mockResolvedValue({ notes: [], hasMore: false }),
  getNote: vi.fn().mockResolvedValueOnce(diary).mockRejectedValue(new ApiError(404, 'note not found')),
} as unknown as Api

it.each([
  ['feed', Landing, /No notes yet/],
  ['note page', NoteView, /Note not found/],
])('the %s drops a private note when its owner signs out', async (_, Page, after) => {
  const as = (user: { id: string; email: string; name: string } | null) => (
    <MemoryRouter initialEntries={['/note/note1']}>
      <AppContext.Provider value={fakeAppContext({ api, user })}>
        <Routes>
          <Route path="/note/:id" element={<Page />} />
        </Routes>
      </AppContext.Provider>
    </MemoryRouter>
  )
  const { rerender } = render(as({ id: 'uid-1', email: 'a@b.com', name: 'Ada' }))
  expect(await screen.findByText('diary')).toBeInTheDocument()

  rerender(as(null))
  expect(screen.queryByText('diary')).not.toBeInTheDocument()
  expect(await screen.findByText(after)).toBeInTheDocument()
})
