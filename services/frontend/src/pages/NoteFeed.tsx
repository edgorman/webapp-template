import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useApp } from '../context/AppContext'
import { errorMessage, type Note, notePath } from '../lib/api'
import { formatDate, snippetFrom } from '../lib/format'

type State =
  | { phase: 'loading' }
  | { phase: 'error'; message: string }
  | { phase: 'ready'; items: Note[]; hasMore: boolean; loadingMore: boolean; loadMoreError?: string }

export function NoteFeed({ pageSize = 10 }: { pageSize?: number }) {
  const { api } = useApp()
  const [state, setState] = useState<State>({ phase: 'loading' })

  useEffect(() => {
    let current = true
    api
      .listNotes({ limit: pageSize })
      .then((page) => current && setState({ phase: 'ready', items: page.notes, hasMore: page.hasMore, loadingMore: false }))
      .catch((e: unknown) => current && setState({ phase: 'error', message: errorMessage(e, 'Failed to load the feed') }))
    return () => {
      current = false
    }
  }, [api, pageSize])

  const loadMore = () => {
    if (state.phase !== 'ready' || state.loadingMore) return
    const last = state.items.at(-1)
    setState({ ...state, loadingMore: true, loadMoreError: undefined })

    api
      .listNotes({ limit: pageSize, startAfter: last?.createdAt, startAfterId: last?.id })
      .then((page) =>
        setState((prev) =>
          prev.phase === 'ready'
            ? { phase: 'ready', items: [...prev.items, ...page.notes], hasMore: page.hasMore, loadingMore: false }
            : prev,
        ),
      )
      .catch((e: unknown) =>
        setState((prev) =>
          prev.phase === 'ready'
            ? { ...prev, loadingMore: false, loadMoreError: errorMessage(e, 'Failed to load more notes') }
            : prev,
        ),
      )
  }

  if (state.phase === 'loading') return <p className="text-muted">Loading…</p>
  if (state.phase === 'error') return <p role="alert">{state.message}</p>
  if (state.items.length === 0) return <p className="text-muted">No notes yet. Be the first to write something.</p>

  return (
    <>
      <div>
        {state.items.map((item, i) => (
          <NoteRow key={item.id} item={item} delayMs={i * 20} />
        ))}
      </div>
      {(state.hasMore || state.loadMoreError) && (
        <div className="feed-load-more">
          {state.loadMoreError && <p role="alert">{state.loadMoreError}</p>}
          {state.hasMore && (
            <button type="button" className="btn btn-ghost" onClick={loadMore} disabled={state.loadingMore}>
              {state.loadingMore ? 'Loading…' : 'Load more'}
            </button>
          )}
        </div>
      )}
    </>
  )
}

function NoteRow({ item, delayMs }: { item: Note; delayMs: number }) {
  return (
    <Link to={notePath(item)} className="feed-row" style={{ animationDelay: `${delayMs}ms` }}>
      <div className="feed-row-meta">
        <span className="text-muted feed-row-date">{formatDate(item.createdAt)}</span>
        {item.authorUsername && <span className="text-muted feed-row-author">{item.authorUsername}</span>}
        {item.visibility !== 'public' && <span className="tag tag-outline">{item.visibility}</span>}
      </div>
      <h2 className="feed-title">{item.title || '(untitled)'}</h2>
      <p className="text-muted feed-snippet">{snippetFrom(String(item.body))}</p>
    </Link>
  )
}
