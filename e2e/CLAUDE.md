# e2e: Playwright end-to-end tests

Real browsers play real games against the real binary. Tests live in `tests/game.spec.ts`; shared bot logic is in `tests/helpers.ts`. Playwright is pinned to an exact version in `package.json`.

## What runs

Six tests: 2, 3 and 4 browsers each play a seeded game to the end and then start a rematch (the 2-browser one plays the rematch out too), one player reloads mid-game and gets their seat back, a phone-sized viewport finishes a game, and a reaction sent by one player reaches the other.

## Running

- Everything: `make e2e` from the repo root (builds `web/dist`, then the binary, then runs the suite). First time: `cd e2e && npm ci && npx playwright install chromium`.
- One test: `cd e2e && npx playwright test -g "2 browsers"`.
- Against an already running server: set `E2E_BASE_URL`, and start that server with `-seed 1 -stock-size 3`. CI does this against the Docker image.
- Type check: `npm run typecheck`. CI runs it before the tests.

## Build order (the usual cause of failures)

Without `E2E_BASE_URL`, `playwright.config.ts` launches `../bin/skipbo` itself. The binary embeds `web/dist` at compile time, so it must be built **after** the frontend: `cd web && npm run build`, then `make build`. A binary built first serves only a placeholder page, and every test then times out after 2 minutes (the config's `timeout` is 120 s).

## Design rules

- **Deterministic by construction.** The server runs with a fixed seed and a 3-card stock so games are short and repeatable. Don't add assertions that depend on a different seed or stock size without changing the config and CI together.
- **One worker, reduced motion.** Tests run serially (several pages share the CPU and the seeded server) and use `reducedMotion: 'reduce'` so flights and toasts don't slow the bots. `reuseExistingServer` is false so a stale server with other flags can't be picked up.
- **Each player is an isolated browser context** (`openPlayer`), with its own `localStorage`, like a different person's browser.
- **Bots read only what a user could.** They use roles, accessible names and the `data-source` / `data-target` / `.is-turn` / `.is-legal` hooks, and make one `page.evaluate` round trip per decision. Prefer that over text selectors tied to UI copy. If you rename a label or a hook in `web/`, update `helpers.ts` in the same change.
- Wait with `expect(...)` or `expect.poll`, never fixed sleeps.

## Debugging a failure

- The config keeps a trace on failure (`retain-on-failure`): open it with `npx playwright show-trace test-results/<test>/trace.zip`. For a quick local run add `--trace off`.
- CI uploads `e2e/playwright-report` and `e2e/test-results` as the `playwright-report` artifact, and prints the server's logs (`docker logs skipbo`).
- If every test times out, suspect the build order above before the test code.
