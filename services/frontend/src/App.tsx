import { Component, type ReactNode } from 'react'
import { Link, Route, Routes, useLocation } from 'react-router-dom'
import { NavBar } from './components/NavBar'
import { useApp } from './context/AppContext'
import { AppProvider } from './context/AppProvider'
import type { RuntimeConfig } from './lib/config'
import { releaseUrl } from './lib/format'
import { Landing } from './pages/Landing'
import { NoteEditor } from './pages/NoteEditor'
import { NoteView } from './pages/NoteView'

function NotFound() {
  return (
    <div className="page">
      <p className="center-note">Page not found.</p>
      <Link to="/">← Back to feed</Link>
    </div>
  )
}

interface BoundaryProps {
  pathname: string
  children: ReactNode
}

class PageErrorBoundary extends Component<BoundaryProps, { failed: boolean; pathname: string }> {
  state = { failed: false, pathname: this.props.pathname }

  static getDerivedStateFromError() {
    return { failed: true }
  }

  static getDerivedStateFromProps(props: BoundaryProps, state: { pathname: string }) {
    return props.pathname === state.pathname ? null : { failed: false, pathname: props.pathname }
  }

  componentDidCatch(error: unknown) {
    console.error(error)
  }

  render() {
    if (!this.state.failed) return this.props.children
    return (
      <div className="page">
        <p role="alert" className="center-note">
          Something went wrong showing this page.
        </p>
        <Link to="/">← Back to feed</Link>
      </div>
    )
  }
}

function Footer() {
  const { config } = useApp()
  if (!config.githubRepo) return null
  return (
    <footer className="site-footer text-muted">
      <a href={`https://github.com/${config.githubRepo}`}>GitHub</a>
      {config.version && <a href={releaseUrl(config.githubRepo, config.version)}>{config.version}</a>}
    </footer>
  )
}

function App({ config }: { config: RuntimeConfig }) {
  const { pathname } = useLocation()
  return (
    <AppProvider config={config}>
      <NavBar />
      <PageErrorBoundary pathname={pathname}>
        <Routes>
          <Route path="/" element={<Landing />} />
          <Route path="/note/new" element={<NoteEditor />} />
          <Route path="/note/:id" element={<NoteView />} />
          <Route path="/note/:id/edit" element={<NoteEditor />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </PageErrorBoundary>
      <Footer />
    </AppProvider>
  )
}

export default App
