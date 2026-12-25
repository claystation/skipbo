# Skip-Bo Online

Browser multiplayer Skip-Bo (2-4 players). A Go WebSocket server holds the authoritative game; a React/TypeScript SPA in `web/` is built and embedded into the same binary (`//go:embed` in `web/embed.go`), shipped as one distroless Docker image. Rules and roadmap: [README](README.md), [docs/PLAN.md](docs/PLAN.md) (original plan and roadmap; the code and `docs/protocol.md` win where they differ).

## Architecture

```
web/ (React SPA) <-- JSON over WebSocket /ws --> internal/server --> internal/room --> internal/games/skipbo
                                                      \-- internal/protocol (wire types, used by server+room)
```

- `internal/games/skipbo`: pure engine, no I/O, seedable RNG. `Game` is the full unredacted state; `Game.ViewFor(seat)` returns the redacted `View`. Wilds are stored as `0` and `Game.Validate()` enforces card conservation (exactly 162 cards).
- `internal/room`: `Manager` (room registry) plus one goroutine per `Room` that owns the lobby and game. All room state is touched only on that goroutine; connections go through `Session`. Handles reconnect tokens, the grace period, "away" seats played by the server, and idle cleanup.
- `internal/server`: HTTP and WebSocket plumbing: `/ws`, `/healthz`, optional `/card-backs/` (operator-mounted card-back images, `-card-backs`), a `/metrics` handler served only on the separate `-metrics-addr` listener, the SPA fallback, origin checks, size/rate limits, connection caps.
- `internal/protocol`: wire message types, strict decoding, error codes, protocol `Version`.
- `cmd/skipbo`: flags and env config, wiring, graceful shutdown.
- `web/src`: `net/` (WebSocket client + store), `protocol/` (TS mirror and server-generated fixtures), `screens/`, `components/`, `interaction/`, `motion/`, `sound/`, `settings/`, `styles/` (tokens-based plain CSS).
- State flows one way: client sends intents, the server validates them against the engine, then sends each player a **complete snapshot** (not a diff) plus `event` hints. The client animates by diffing snapshots.

## Commands

Go 1.24, Node 22. Run from the repo root unless noted.

| Task                | Command                                                                                            |
| ------------------- | -------------------------------------------------------------------------------------------------- |
| Run server (:8080)  | `make run` (`PORT` or `-addr` to change; flags listed in the README)                               |
| Build binary        | `make build` (writes `bin/skipbo`)                                                                 |
| Go tests (race)     | `make test`                                                                                        |
| One Go test         | `go test ./internal/games/skipbo -run TestName -count=1`                                           |
| Go lint             | `make lint` (`go vet` + `golangci-lint`; needs it installed, CI pins v2.5)                         |
| Go format           | `make fmt`                                                                                         |
| Frontend dev (HMR)  | `cd web && npm ci && npm run dev` (proxies `/ws` etc. to `SKIPBO_BACKEND`, default `:8080`)        |
| Frontend checks     | `cd web && npm run lint && npm run format:check && npm run typecheck && npm test && npm run build` |
| One web test        | `cd web && npx vitest run src/path/file.test.tsx` (`-t "name"` to filter)                          |
| Format web          | `cd web && npm run format`                                                                         |
| E2E (full)          | `make e2e` (first time: `cd e2e && npm ci && npx playwright install chromium`)                     |
| One e2e test        | `cd e2e && npx playwright test -g "2 browsers"` (needs a fresh `bin/skipbo`, see below)            |
| Regenerate fixtures | `go test ./internal/protocol -update`                                                              |

CI (`.github/workflows/ci.yml`) runs: `make test`, golangci-lint, the web checks above, a Docker build, and the e2e suite against the Docker image. Match these before pushing.

## Conventions

- **PR titles are Conventional Commits** (`feat`, `fix`, `perf`, `docs`, `chore`, `ci`, `test`, `refactor`, `build`, `style`; scopes used so far: `server`, `room`, `web`, `e2e`). PRs are squash-merged, so the title becomes the commit and is checked by `pr-title.yml`. Only `feat`, `fix` and `perf` cut a release. Details: [CONTRIBUTING.md](CONTRIBUTING.md).
- Formatting: [.editorconfig](.editorconfig) (tabs for Go and Makefile, 2 spaces elsewhere). Web uses Prettier (no semicolons, single quotes, trailing commas) and ESLint; Go uses `gofmt`.
- Go tests sit beside the code (`*_test.go`), use hand-rolled fakes (e.g. `fakeConn` in `internal/room`) and run with `-race`. Web tests sit beside the code (`*.test.ts(x)`) with Vitest globals, jsdom, Testing Library, and `fakeStore` from `web/src/net/testing.ts`.
- Logs are JSON `slog`. They carry room codes and seat numbers, **never nicknames or tokens**.

## Hard rules

- **Never leak hidden information.** Anything sent to a client goes through `game.View` / `ViewFor`. Do not serialize `game.Game`, other players' hands, draw-pile order, or hidden stock cards. One deliberate exception: once a game is over, `result` (stats and awards, see `docs/protocol.md`) may carry counts derived from hands (wilds left in hand, turns with nothing playable), never the cards themselves.
- **Clients send intents, never card values.** The server looks cards up itself and validates every move in the engine.
- **Wire-format changes touch four places together:** `internal/protocol/protocol.go` (source of truth), `docs/protocol.md`, `web/src/protocol/types.ts` (hand-written mirror), and fixtures (`go test ./internal/protocol -update`, then commit the diff in `web/src/protocol/fixtures/`). Bump `protocol.Version` only for breaking changes; additive fields/events are not breaking and clients must ignore unknown ones. The server itself rejects unknown fields.
- **Room state lives on the room goroutine.** Don't read or mutate it from connection goroutines; use `Session` / `Room.exec`. `Sender.Send` must never block.
- **Don't hand-edit** `CHANGELOG.md`, `.release-please-manifest.json` or version numbers; release-please owns them.
- Don't read or edit `design/export/Skip-Bo-design-v1.html` (about 9 MB, bundled and compressed). Use [design/NOTES.md](design/NOTES.md) and `web/src/styles/`.

## Gotchas

- **Build order matters for e2e.** `bin/skipbo` embeds `web/dist` at compile time. If you `make build` before `cd web && npm run build`, the binary serves a placeholder page and e2e tests time out after 2 minutes. `make e2e` does it in the right order.
- `npm run build` empties `web/dist`, which deletes the tracked `web/dist/.gitkeep`. Restore it with `git checkout web/dist/.gitkeep` before committing.
- The Makefile uses an explicit package list (`./cmd/... ./internal/... ./web`) because `./...` would pick up Go files in `web/node_modules`.
- E2E is deterministic by design: the server runs with `-seed 1 -stock-size 3 -turn-timeout 2s`, Playwright runs 1 worker with reduced motion. Set `E2E_BASE_URL` to test an already running server.
- The dev gallery at `/dev/gallery` renders every component from the fixtures without a backend.
- `/healthz` is unauthenticated. `/metrics` is off by default and lives on the separate `-metrics-addr` listener; keep it on loopback/private.

## Where to look

- Wire protocol, error codes, lifecycle, limits: [docs/protocol.md](docs/protocol.md)
- Deployment, reverse proxy (Caddy/nginx), release steps: [docs/deployment.md](docs/deployment.md)
- Design decisions and tokens: [design/NOTES.md](design/NOTES.md), [design/BRIEF.md](design/BRIEF.md)
- Server flags and observability: [README](README.md)
- How a game plugs into the platform (contract, layers, adding a game): [docs/PLATFORM.md](docs/PLATFORM.md)
- Rummikub rules as implemented: [docs/rummikub.md](docs/rummikub.md)
