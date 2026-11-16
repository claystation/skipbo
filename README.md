# Skip-Bo Online

A browser-based multiplayer Skip-Bo for 2–4 players with live updates. Go server (authoritative game engine, WebSocket) plus a React frontend, shipped as a single binary / Docker image. See [`docs/PLAN.md`](docs/PLAN.md) for the roadmap.

## Rules summary

- 162 cards: 12 × each number 1–12, plus 18 Skip-Bo wilds.
- Each player has a 30-card stock pile (top face up), a 5-card hand and 4 personal discard piles. First to empty their stock pile wins.
- Four shared build piles go from 1 up to 12; a wild takes the next number. A completed pile is recycled into the draw pile.
- On your turn, draw to 5, then play cards from your hand, stock top or discard tops onto build piles. End the turn by discarding one hand card. Emptying your hand mid-turn draws 5 more.

## Development

Requires Go 1.24+ and (once the frontend lands) Node 22+.

```bash
make run     # start the server on :8080 (override with PORT)
make build   # build bin/skipbo
make test    # go test -race on our packages
make lint    # go vet + golangci-lint
```

Configuration: `PORT` / `-addr` (`bin/skipbo -addr :9000`) set the listen address; `SKIPBO_ALLOWED_ORIGINS` / `-origins` is a comma-separated list of extra origin hosts (e.g. `play.example.com,*.example.org`) allowed to open WebSockets. The page's own origin is always allowed. `-grace` (default 1m) is how long a disconnected player keeps their seat before the server plays their turns, and `-idle` (default 10m) how long a room with nobody connected is kept. `-max-rooms` and `-max-conns` cap open rooms and WebSockets. The wire format is in [`docs/protocol.md`](docs/protocol.md).

Frontend (in `web/`, proxies `/ws` and `/healthz` to the Go server on `:8080`, override with `SKIPBO_BACKEND`):

```bash
cd web && npm ci
npm run dev   # Vite dev server with HMR
npm run lint && npm run typecheck && npm test && npm run build
```

CI (`.github/workflows/ci.yml`) runs the Go checks, the frontend checks and a Docker build (no push) on every PR.

Commit and PR-title conventions and the release process are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Layout

```
cmd/skipbo        entry point
internal/game     pure game engine (no I/O)
internal/room     rooms and lobby
internal/server   HTTP / WebSocket
web/              frontend (Vite + React + TS)
docs/             plan and protocol
```

## License

[MIT](LICENSE)
