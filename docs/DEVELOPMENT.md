# Development reference

Architecture, commands, conventions and gotchas. The short version and the hard rules are in [CLAUDE.md](../CLAUDE.md).

The platform is Clays Spellen Planeet, with two games: Skip-Bo (`skipbo`) and Rummikub (`rummikub`). A Go WebSocket server holds the authoritative games; a React/TypeScript SPA in `web/` is built and embedded into the same binary (`//go:embed` in `web/embed.go`), shipped as one distroless Docker image. [PLATFORM.md](PLATFORM.md) describes the platform; [PLAN.md](PLAN.md) is the original Skip-Bo plan; the code and [protocol.md](protocol.md) win where they differ.

## Architecture

```
web/ (React SPA) <-- JSON over WebSocket /ws --> internal/server --> internal/room --> internal/games (contract)
                                                                                          |                ^
                                                                                          v                | implements
                                                                              internal/games/catalog --> internal/games/<id>

internal/protocol holds the wire types (used by server, room and games).
```

- `internal/games`: the contract every game implements; `catalog/` lists the games and `awards/` is shared. How a game plugs in: [PLATFORM.md](PLATFORM.md).
- `internal/games/skipbo`: pure engine, no I/O, seedable RNG. `Game` is the full unredacted state; `Game.ViewFor(seat)` returns the redacted `View`. Wilds are stored as `0` and `Game.Validate()` enforces card conservation (exactly 162 cards).
- `internal/games/rummikub`: the same idea for tiles. A tile is an id (0-105) and `Game.Validate()` checks that each one is in exactly one place (rack, table or pool). See its [CLAUDE.md](../internal/games/rummikub/CLAUDE.md) and [rummikub.md](rummikub.md).
- `internal/room`: `Manager` (room registry) plus one goroutine per `Room` that owns the lobby and game. All room state is touched only on that goroutine; connections go through `Session`. Handles reconnect tokens, the grace period, "away" seats played by the server, and idle cleanup.
- `internal/server`: HTTP and WebSocket plumbing: `/ws`, `/healthz`, optional `/card-backs/` (operator-mounted card-back images, `-card-backs`), a `/metrics` handler served only on the separate `-metrics-addr` listener, the SPA fallback, origin checks, size/rate limits, connection caps.
- `internal/protocol`: wire message types, strict decoding, error codes, protocol `Version`.
- `cmd/skipbo`: flags and env config, wiring, graceful shutdown.
- `web/src`: `games/<id>/` (everything specific to one game) and `games/registry.ts`, `net/` (WebSocket client + store), `protocol/` (TS mirror and server-generated fixtures), `routes/`, `screens/`, `components/`, `motion/`, `sound/`, `settings/`, `styles/` (tokens-based plain CSS).
- State flows one way: client sends intents, the server validates them against the game's engine, then sends each player a **complete snapshot** (not a diff) plus `event` hints. The client animates by diffing snapshots.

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
| Rummikub set cases  | `go test ./internal/games/rummikub -run TestSetCasesFile -update`                                  |

CI (`.github/workflows/ci.yml`) runs: `make test`, golangci-lint, the web checks above, a Docker build, and the e2e suite against the Docker image. Match these before pushing.

## Conventions

- **PR titles are Conventional Commits** (`feat`, `fix`, `perf`, `docs`, `chore`, `ci`, `test`, `refactor`, `build`, `style`; scopes used so far: `server`, `room`, `web`, `e2e`). PRs are squash-merged, so the title becomes the commit and is checked by `pr-title.yml`. Only `feat`, `fix` and `perf` cut a release. Details: [CONTRIBUTING.md](../CONTRIBUTING.md).
- Formatting: [.editorconfig](../.editorconfig) (tabs for Go and Makefile, 2 spaces elsewhere). Web uses Prettier (no semicolons, single quotes, trailing commas) and ESLint; Go uses `gofmt`.
- Go tests sit beside the code (`*_test.go`), use hand-rolled fakes (e.g. `fakeConn` in `internal/room`) and run with `-race`. Web tests sit beside the code (`*.test.ts(x)`) with Vitest globals, jsdom, Testing Library, and `fakeStore` from `web/src/net/testing.ts`.
- Logs are JSON `slog`. They carry room codes and seat numbers, **never nicknames or tokens**.

## Gotchas

- **Build order matters for e2e.** `bin/skipbo` embeds `web/dist` at compile time. If you `make build` before `cd web && npm run build`, the binary serves a placeholder page and e2e tests time out after 2 minutes. `make e2e` does it in the right order.
- `npm run build` empties `web/dist`, which deletes the tracked `web/dist/.gitkeep`. Restore it with `git checkout web/dist/.gitkeep` before committing.
- The Makefile uses an explicit package list (`./cmd/... ./internal/... ./web`) because `./...` would pick up Go files in `web/node_modules`.
- E2E is deterministic by design: the server runs with a fixed seed and short-game testing flags (see `e2e/playwright.config.ts`), Playwright runs 1 worker with reduced motion. Set `E2E_BASE_URL` to test an already running server.
- The dev gallery at `/dev/gallery` renders every component from the fixtures without a backend.
- Testing flags (`-seed`, `-stock-size`, `-rummikub-rack`, `-rummikub-meld`, `-turn-timeout`) have no environment variables on purpose.
- `web/src/games/rummikub/set-cases.json` is generated by the Go tests; the web tests read it. Don't hand-edit it.
- The repository, module, binary, image, `SKIPBO_*` variables, `skipbo_*` metrics and `skipbo.*` storage keys keep the old name for both games.
- `/healthz` is unauthenticated. `/metrics` is off by default and lives on the separate `-metrics-addr` listener; keep it on loopback/private.
