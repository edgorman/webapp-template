import { statSync } from 'node:fs'
import { defineConfig } from '@playwright/test'

const preinstalled = `${process.env.PLAYWRIGHT_BROWSERS_PATH}/chromium`

export default defineConfig({
  testDir: 'e2e',
  testMatch: '*.e2e.ts',
  timeout: 30_000,
  expect: { timeout: 15_000 },
  reporter: process.env.CI ? [['github'], ['list']] : 'list',
  use: {
    baseURL: process.env.SMOKE_BASE_URL,
    launchOptions: statSync(preinstalled, { throwIfNoEntry: false })?.isFile() ? { executablePath: preinstalled } : {},
  },
})
