# e2e: Playwright end-to-end tests

Real browsers play real games against the real binary. Tests live in `tests/game.spec.ts`; shared bot logic is in `tests/helpers.ts`. Playwright is pinned to an exact version in `package.json`.

## What runs

Nine tests: 2, 3 and 4 browsers each play a seeded game to the end and then start a rematch (the 2-browser one plays the rematch out too), one player reloads mid-game and gets their seat back, a phone-sized viewport finishes a game, a reaction sent by one player reaches the other, and the host's Quick rules show for the guest and on the table, a player who runs out of time has the turn played for them, and one player goes from the home page to a Skip-Bo room while another joins it by code.

## Running

- Everything: `make e2e` from the repo root (builds `web/dist`, then the binary, then runs the suite). First time: `cd e2e && npm ci && npx playwright install chromium`.
- One test: `cd e2e && npx playwright test -g "2 browsers"`.
- Against an already running server: set `E2E_BASE_URL`, and start that server with `-seed 1 -stock-size 3 -turn-timeout 2s`. CI does this against the Docker image.
- Type check: `npm run typecheck`. CI runs it before the tests.

## Build order (the usual cause of failures)

Without `E2E_BASE_URL`, `playwright.config.ts` launches `../bin/skipbo` itself. The binary embeds `web/dist` at compile time, so it must be built **after** the frontend: `cd web && npm run build`, then `make build`. A binary built first serves only a placeholder page, and every test then times out after 2 minutes (the config's `timeout` is 120 s).

## Design rules

- **Deterministic by construction.** The server runs with a fixed seed and a 3-card stock so games are short and repeatable. Don't add assertions that depend on a different seed or stock size without changing the config and CI together.
- **One worker, reduced motion.** Tests run serially (several pages share the CPU and the seeded server) and use `reducedMotion: 'reduce'` so flights and toasts don't slow the bots. `reuseExistingServer` is false so a stale server with other flags can't be picked up.
- **Each player is an isolated browser context** (`openPlayer`), with its own `localStorage`, like a different person's browser.
- **Bots read structured hooks, not copy.** Cards and piles expose `data-source` / `data-target` (where a card can be picked up or dropped), `data-value` (card number, 0 = Skip-Bo; an empty build pile has none), `data-legal` (valid drop target), and the table has `data-testid="my-cards"` / `data-my-turn`; the lobby's room code is `data-testid="room-code"`. Aria labels stay for accessibility assertions only, so a copy tweak cannot silently stop the bots. One `page.evaluate` round trip per decision. If you rename a hook in `web/`, update `helpers.ts` in the same change.
- **A stuck bot fails fast.** Each bot gives up after 60 s without progress (the deadline moves on every turn and every wake-up), with a message naming the player and their state, and stops the other bots. The server port is random per run (`E2E_PORT` pins it).
- Wait with `expect(...)` or `expect.poll`, never fixed sleeps.

## Debugging a failure

- The config keeps a trace on failure (`retain-on-failure`): open it with `npx playwright show-trace test-results/<test>/trace.zip`. For a quick local run add `--trace off`.
- CI uploads `e2e/playwright-report` and `e2e/test-results` as the `playwright-report` artifact, and prints the server's logs (`docker logs skipbo`).
- If every test times out, suspect the build order above before the test code.
