import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { PageMeta } from '../components/PageMeta'
import { useApp } from '../context/AppContext'
import { ApiError, errorMessage, isAuthor, type Note, notePath } from '../lib/api'
import { formatDate, snippetFrom } from '../lib/format'

type State =
  | { phase: 'loading' }
  | { phase: 'not-found' }
  | { phase: 'error'; message: string }
  | { phase: 'ready'; item: Note }

function Message({ children, alert }: { children: string; alert?: boolean }) {
  return (
    <div className="page">
      <p className={alert ? 'center-note' : 'text-muted center-note'} role={alert ? 'alert' : undefined}>
        {children}
      </p>
      <Link to="/">← Back to feed</Link>
    </div>
  )
}

export function NoteView() {
  const { id } = useParams<{ id: string }>()
  const { api, user, profile } = useApp()
  const uid = user?.id
  const [loaded, setLoaded] = useState<{ id: string; uid?: string; state: State } | null>(null)
  const state: State = loaded && loaded.id === id && loaded.uid === uid ? loaded.state : { phase: 'loading' }

  useEffect(() => {
    if (!id) return
    let current = true
    const settle = (next: State) => current && setLoaded({ id, uid, state: next })
    api
      .getNote(id)
      .then((item) => settle({ phase: 'ready', item }))
      .catch((e: unknown) => {
        if (e instanceof ApiError && e.status === 404) return settle({ phase: 'not-found' })
        settle({ phase: 'error', message: errorMessage(e, 'Failed to load note') })
      })
    return () => {
      current = false
    }
  }, [api, id, uid])

  if (state.phase === 'loading') return <Message>Loading…</Message>
  if (state.phase === 'not-found') return <Message alert>Note not found.</Message>
  if (state.phase === 'error') return <Message alert>{state.message}</Message>

  const { item } = state
  const href = notePath(item)
  const title = item.title || '(untitled)'

  return (
    <div className="page">
      <PageMeta title={title} description={snippetFrom(String(item.body))} path={href} />
      <div className="note-toolbar">
        <Link to="/" className="text-muted back-link">
          ← Back to feed
        </Link>
        {isAuthor(profile, item.authorUsername) && (
          <Link to={`${href}/edit`} className="btn btn-secondary">
            Edit
          </Link>
        )}
      </div>
      <header className="note-header">
        <div className="note-meta">
          <span className="text-muted feed-row-date">{formatDate(item.createdAt)}</span>
          {item.visibility !== 'public' && <span className="tag tag-outline">{item.visibility}</span>}
        </div>
        <h1 className="title-note">{title}</h1>
        <span className="text-muted note-author">by {item.authorUsername || 'an unnamed author'}</span>
      </header>
      <hr className="hr" />
      <div className="note-body">{item.body}</div>
    </div>
  )
}
