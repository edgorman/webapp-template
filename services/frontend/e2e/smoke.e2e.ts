import { expect, test } from '@playwright/test'

const feedRows = (page: import('@playwright/test').Page) => page.locator('a.feed-row')

// isVisible() doesn't wait, so a test that skips on an empty feed has to wait for it first.
const feedLoaded = (page: import('@playwright/test').Page) =>
  expect(feedRows(page).first().or(page.getByText(/No notes yet/))).toBeVisible()

test('the feed loads', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Recent notes' })).toBeVisible()
  await feedLoaded(page)
})

test('opening a note renders it', async ({ page }) => {
  await page.goto('/')
  await feedLoaded(page)
  const first = feedRows(page).first()
  test.skip(!(await first.isVisible()), 'no public notes on this deployment')
  const title = (await first.locator('.feed-title').textContent()) ?? ''
  await first.click()
  await expect(page).toHaveURL(/\/note\/[^/]+$/)
  await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible()
})

test('the sign-in button renders', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Account' }).click()
  const panel = page.getByRole('dialog', { name: 'Account' })
  await expect(panel.getByRole('alert')).toHaveCount(0)
  await expect(panel.locator('iframe[src*="accounts.google.com"]')).toBeVisible()
})

test('/robots.txt and /sitemap.xml answer', async ({ page, request }) => {
  expect((await request.get('/robots.txt')).ok()).toBe(true)

  const response = await request.get('/sitemap.xml')
  expect(response.ok()).toBe(true)
  const xml = await response.text()
  const root = await page.evaluate((text) => {
    const doc = new DOMParser().parseFromString(text, 'application/xml')
    return doc.querySelector('parsererror') ? null : doc.documentElement.localName
  }, xml)
  expect(root).toBe('urlset')
  expect(xml).toContain('<loc>')
})

test('the deployment is marked noindex outside production', async ({ request }) => {
  const response = await request.get('/')
  expect(response.ok()).toBe(true)
  expect(response.headers()['x-robots-tag']).toBe('noindex')
})

test('/api reaches the private backend through the Worker', async ({ request }) => {
  const response = await request.get('/api/health')
  expect(response.ok()).toBe(true)
  expect(await response.json()).toMatchObject({ status: 'ok' })
})
