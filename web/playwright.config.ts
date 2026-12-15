import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  timeout: 90_000,
  fullyParallel: false,
  workers: 1,
  use: {
    baseURL: process.env.NUWA_WEB_URL ?? 'http://127.0.0.1:3000',
    // Authenticated E2E injects a real local admin token. Do not persist it in
    // Playwright traces, even on failure.
    trace: 'off',
    screenshot: 'only-on-failure',
  },
  reporter: [['list']],
})
