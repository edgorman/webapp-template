const DATE_FORMAT = new Intl.DateTimeFormat('en-US', {
  month: 'short',
  day: 'numeric',
  year: 'numeric',
})

export function formatDate(iso: string): string {
  return DATE_FORMAT.format(new Date(iso))
}

export function snippetFrom(body: string, max = 160): string {
  const plain = body.replace(/\s+/g, ' ').trim()
  if (plain.length <= max) return plain
  // The cut may fall inside an emoji, leaving half of it.
  return `${plain.slice(0, max - 1).replace(/[\uD800-\uDBFF]$/, '').trimEnd()}…`
}

export function releaseUrl(githubRepo: string, version: string): string {
  const kind = /^v\d/.test(version) ? 'releases/tag' : 'commit'
  return `https://github.com/${githubRepo}/${kind}/${version}`
}
