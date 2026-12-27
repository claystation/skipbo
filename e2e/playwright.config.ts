import { defineConfig, devices } from '@playwright/test'

// Against a running server (e.g. the Docker image in CI) set E2E_BASE_URL.
// Otherwise the config starts the binary built by `make build` itself.
const external = process.env.E2E_BASE_URL
// A random high port per run, shared with the worker processes through the
// environment (they load this file again). Set E2E_PORT to pin it.
// Below Linux's ephemeral range (32768+), so outgoing connections don't collide.
process.env.E2E_PORT ||= String(10_000 + Math.floor(Math.random() * 20_000))
const port = Number(process.env.E2E_PORT)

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
        command: `../bin/skipbo -addr :${port} -seed 1 -stock-size 3 -turn-timeout 2s -rummikub-rack 24 -rummikub-meld 1`,
        url: `http://localhost:${port}/healthz`,
        // A stale server could be running with other seed/stock flags.
        reuseExistingServer: false,
        timeout: 30_000,
      },
})
