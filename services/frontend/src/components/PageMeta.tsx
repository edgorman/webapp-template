import { useApp } from '../context/AppContext'

export function PageMeta({ title, description, path }: { title?: string; description?: string; path: string }) {
  const { config } = useApp()
  return (
    <>
      <title>{title ? `${title} · ${config.siteName}` : config.siteName}</title>
      <meta name="description" content={description ?? config.siteName} />
      <link rel="canonical" href={`${config.siteUrl}${path}`} />
    </>
  )
}
