import { defineConfig, devices } from '@playwright/test'

// Against a running server (e.g. the Docker image in CI) set E2E_BASE_URL.
// Otherwise the config starts the binary built by `make build` itself.
const external = process.env.E2E_BASE_URL
const port = 18080

export default defineConfig({
  testDir: 'tests',
  // A game is played by several pages at once; keep tests serial so they don't
  // fight over CPU and the server's fixed seed stays predictable.
  workers: 1,
  timeout: 120_000,
  expect: { timeout: 10_000 },
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: external ?? `http://localhost:${port}`,
    ...devices['Desktop Chrome'],
    // Flights and toasts are skipped under reduced motion, which keeps the bots fast.
    reducedMotion: 'reduce',
    trace: 'retain-on-failure',
  },
  webServer: external
    ? undefined
    : {
        command: `../bin/skipbo -addr :${port} -seed 1 -stock-size 3`,
        url: `http://localhost:${port}/healthz`,
        // A stale server could be running with other seed/stock flags.
        reuseExistingServer: false,
        timeout: 30_000,
      },
})
