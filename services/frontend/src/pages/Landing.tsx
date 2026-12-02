import { PageMeta } from '../components/PageMeta'
import { NoteFeed } from '../gen/pages/NoteFeed'

export function Landing() {
  return (
    <div className="page">
      <PageMeta path="/" />
      <header className="page-header">
        <span className="page-kicker text-muted">Feed</span>
        <h1 className="title-feed">Recent notes</h1>
      </header>
      <NoteFeed />
    </div>
  )
}
