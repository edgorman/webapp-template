/// <reference types="vitest/config" />
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { quickpickle } from 'quickpickle'

// In development Vite stands in for the Worker: /api goes to the local backend with the prefix
// stripped, as worker/index.js does in deployed environments.
const backend = process.env.BACKEND_URL ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': { target: backend, changeOrigin: true, rewrite: (path) => path.replace(/^\/api/, '') },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    projects: [
      { extends: true, test: { name: 'unit', setupFiles: ['./src/setupTests.ts'] } },
      {
        extends: true,
        // No tag may switch a scenario off (docs/decisions/0008-behaviour-contract.md). An empty list would keep the defaults.
        plugins: [quickpickle({ todoTags: '', skipTags: '', failTags: '', softFailTags: '' })],
        test: {
          name: 'features',
          include: ['features/**/*.feature'],
          setupFiles: ['./src/setupTests.ts', './features/steps.ts'],
          // Its build imports a path Node can't resolve and Vite can.
          server: { deps: { inline: ['quickpickle'] } },
        },
      },
    ],
  },
})
