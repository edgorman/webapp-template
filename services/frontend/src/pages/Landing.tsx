import { PageMeta } from '../components/PageMeta'
import { useApp } from '../context/AppContext'
import { NoteFeed } from './NoteFeed'

export function Landing() {
  const { user } = useApp()
  return (
    <div className="page">
      <PageMeta path="/" />
      <header className="page-header">
        <span className="page-kicker text-muted">Feed</span>
        <h1 className="title-feed">Recent notes</h1>
      </header>
      {/* Who is signed in decides which notes are listed. */}
      <NoteFeed key={user?.id ?? ''} />
    </div>
  )
}
