import { Given, Then, When } from 'quickpickle'
// @ts-expect-error -- plain JS with no declarations
import worker from '../worker/index.js'

const SITES: Record<string, string> = { production: 'https://example.com', staging: 'https://stag.example.com' }
const SHELL = '<!doctype html><html><head><title>Example</title></head></html>'

// The backend answers with private notes too, so these scenarios fail if the Worker trusts it.
Given('ann has a {word} note {string}', (world, visibility: string, id: string) => {
  world.notes = [...(world.notes ?? []), { id, title: id, body: '', visibility }]
})

When('a robot opens {} on the {word} site', async (world, path: string, site: string) => {
  const notes: { id: string }[] = world.notes ?? []
  vi.stubGlobal('fetch', async (request: Request) => {
    const { pathname } = new URL(request.url)
    if (pathname === '/notes') return Response.json({ notes, hasMore: false })
    const note = notes.find((n) => pathname === `/notes/${n.id}`)
    return note ? Response.json(note) : Response.json({ error: 'note not found' }, { status: 404 })
  })
  const assets = async (input: Request | URL) =>
    new URL(input instanceof Request ? input.url : input).pathname === '/config.json'
      ? Response.json({ backendUrl: 'https://api.example.run.app', siteUrl: SITES.production, siteName: 'Example' })
      : new Response(SHELL)
  const response: Response = await worker.fetch(new Request(SITES[site] + path), { ASSETS: { fetch: assets } })
  vi.unstubAllGlobals()
  world.headers = response.headers
  world.page = await response.text()
})

Then('the page title is {string}', (world, title: string) => {
  expect(/<title>(.*)<\/title>/.exec(world.page)?.[1]).toBe(title)
})

Then('the page lists {string}', (world, paths: string) => {
  const listed = [...world.page.matchAll(/<loc>(.*?)<\/loc>/g)].map(([, url]) => new URL(url).pathname)
  expect(listed.join(', ')).toBe(paths)
})

Then('indexing is {word}', (world, indexing: string) => {
  const refused = world.headers.get('X-Robots-Tag') === 'noindex' || world.page.includes('Disallow: /')
  expect(refused ? 'refused' : 'allowed').toBe(indexing)
})
