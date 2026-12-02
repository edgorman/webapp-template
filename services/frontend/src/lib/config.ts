export interface RuntimeConfig {
  backendUrl?: string
  version?: string
  environment?: string
  siteUrl: string
  siteName: string
  githubRepo?: string
}

export const DEFAULT_SITE_NAME = 'My App'

function nonEmpty(value: unknown): string | undefined {
  return typeof value === 'string' && value ? value : undefined
}

export async function resolveConfig(fetchImpl: typeof fetch = fetch): Promise<RuntimeConfig> {
  let config: Record<string, unknown> = {}
  try {
    const response = await fetchImpl('/config.json')
    if (response.ok) config = (await response.json()) as Record<string, unknown>
  } catch {
  }
  return {
    backendUrl: nonEmpty(config.backendUrl) ?? import.meta.env.VITE_BACKEND_URL,
    version: nonEmpty(config.version),
    environment: nonEmpty(config.environment),
    siteUrl: nonEmpty(config.siteUrl) ?? window.location.origin,
    siteName: nonEmpty(config.siteName) ?? DEFAULT_SITE_NAME,
    githubRepo: nonEmpty(config.githubRepo),
  }
}
