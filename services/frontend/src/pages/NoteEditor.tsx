import { useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { GoogleSignInButton } from '../components/GoogleSignInButton'
import { useApp } from '../context/AppContext'
import { ApiError, errorMessage, isAuthor, notePath, type NoteRequest, visibilityValues } from '../lib/api'

type State =
  | { phase: 'loading' }
  | { phase: 'not-found' }
  | { phase: 'forbidden' }
  | { phase: 'error'; message: string }
  | { phase: 'ready' }

const EMPTY: NoteRequest = { title: '', body: '', visibility: 'public' }

function label(value: string): string {
  return value.charAt(0).toUpperCase() + value.slice(1)
}

// Keyed by note, because React Router keeps one editor mounted between /note/:id/edit and /note/new.
export function NoteEditor() {
  const { id } = useParams<{ id: string }>()
  return <Editor key={id ?? ''} id={id} />
}

function Editor({ id }: { id?: string }) {
  const { api, user, profile, profileError, authError, authReady, renderSignInButton } = useApp()
  const navigate = useNavigate()
  const [state, setState] = useState<State>(id ? { phase: 'loading' } : { phase: 'ready' })
  const [draft, setDraft] = useState<NoteRequest>(EMPTY)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // A rename or a renewed session replaces the profile, and loading again would discard unsaved edits.
  const loadedFor = useRef<string | null>(null)

  useEffect(() => {
    if (!id || !profile || loadedFor.current === profile.id) return
    loadedFor.current = null
    let current = true
    api
      .getNote(id)
      .then((item) => {
        if (!current) return
        if (!isAuthor(profile, item.authorUsername)) return setState({ phase: 'forbidden' })
        loadedFor.current = profile.id
        setDraft({ title: item.title, body: item.body, visibility: item.visibility })
        setState({ phase: 'ready' })
      })
      .catch((e: unknown) => {
        if (!current) return
        if (e instanceof ApiError && e.status === 404) return setState({ phase: 'not-found' })
        setState({ phase: 'error', message: errorMessage(e, 'Failed to load note') })
      })
    return () => {
      current = false
    }
  }, [api, id, profile])

  if (!user) {
    return (
      <div className="page center-note">
        <p className="text-muted">Sign in to write a note.</p>
        {authError && <p role="alert">{authError}</p>}
        <GoogleSignInButton ready={authReady} onRender={renderSignInButton} />
      </div>
    )
  }
  if (id && !profile && profileError) {
    return (
      <div className="page">
        <p role="alert" className="center-note">{profileError}</p>
        <Link to="/">← Back to feed</Link>
      </div>
    )
  }
  if (state.phase === 'loading' || (id && !profile)) {
    return (
      <div className="page">
        <p className="text-muted center-note">Loading…</p>
      </div>
    )
  }
  if (state.phase !== 'ready') {
    const message =
      state.phase === 'not-found' ? 'Note not found.'
      : state.phase === 'forbidden' ? "You don't have permission to edit this note."
      : state.message
    return (
      <div className="page">
        <p role="alert" className="center-note">{message}</p>
        <Link to="/">← Back to feed</Link>
      </div>
    )
  }

  const save = () => {
    setSaving(true)
    setError(null)
    const write = id ? api.updateNote(id, draft) : api.createNote(draft)
    write
      .then((item) => navigate(notePath(item), { replace: true }))
      .catch((e: unknown) => {
        setError(errorMessage(e, 'Failed to save'))
        setSaving(false)
      })
  }

  const remove = () => {
    if (!id || !window.confirm('Delete this note? This cannot be undone.')) return
    setSaving(true)
    setError(null)
    api
      .deleteNote(id)
      .then(() => navigate('/', { replace: true }))
      .catch((e: unknown) => {
        setError(errorMessage(e, 'Failed to delete'))
        setSaving(false)
      })
  }

  return (
    <div className="page">
      <header className="page-header">
        <span className="page-kicker text-muted">{id ? 'Edit note' : 'New note'}</span>
        <h1 className="title-editor">{id ? 'Edit note' : 'Write something'}</h1>
      </header>

      <div className="field">
        <label htmlFor="note-title">Title</label>
        <input
          id="note-title"
          className="input"
          maxLength={200}
          placeholder="Untitled note"
          value={draft.title}
          onChange={(e) => setDraft({ ...draft, title: e.target.value })}
        />
      </div>

      <div className="app-pane field">
        <textarea
          className="app-editor"
          aria-label="Body"
          maxLength={100000}
          placeholder="Write something..."
          value={draft.body}
          onChange={(e) => setDraft({ ...draft, body: e.target.value })}
        />
      </div>

      <div className="seg field" role="radiogroup" aria-label="Visibility">
        {visibilityValues.map((value) => (
          <label key={value} className="seg-opt">
            <input
              type="radio"
              name="visibility"
              checked={draft.visibility === value}
              onChange={() => setDraft({ ...draft, visibility: value })}
            />
            {label(value)}
          </label>
        ))}
      </div>

      {error && (
        <p role="alert" className="field">
          {error}
        </p>
      )}

      <div className="editor-actions">
        <button type="button" className="btn btn-primary" onClick={save} disabled={saving}>
          {saving ? 'Saving…' : id ? 'Save' : 'Publish'}
        </button>
        {id && (
          <button type="button" className="btn btn-ghost" onClick={remove} disabled={saving}>
            Delete
          </button>
        )}
      </div>
    </div>
  )
}
