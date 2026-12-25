# Clays SkipBo Paradijs

A browser-based multiplayer Skip-Bo for 2–4 players with live updates. Go server (authoritative game engine, WebSocket) plus a React frontend, shipped as a single binary / Docker image. See [`docs/PLAN.md`](docs/PLAN.md) for the roadmap.

## Rules summary

- 162 cards: 12 × each number 1–12, plus 18 Skip-Bo wilds.
- Each player has a 30-card stock pile (top face up; the host can pick the **Quick** rules in the lobby for a 15-card stock, kept for rematches), a 5-card hand and 4 personal discard piles. First to empty their stock pile wins.
- Four shared build piles go from 1 up to 12; a wild takes the next number. A completed pile is recycled into the draw pile.
- On your turn, draw to 5, then play cards from your hand, stock top or discard tops onto build piles. End the turn by discarding one hand card. Emptying your hand mid-turn draws 5 more.

## Development

Requires Go 1.24+ and Node 22+ (for the frontend).

```bash
make run     # start the server on :8080 (override with PORT)
make build   # build bin/skipbo
make test    # go test -race on our packages
make lint    # go vet + golangci-lint
```

Configuration: `PORT` / `-addr` (`bin/skipbo -addr :9000`) set the listen address; `SKIPBO_ALLOWED_ORIGINS` / `-origins` is a comma-separated list of extra origin hosts (e.g. `play.example.com,*.example.org`) allowed to open WebSockets. The page's own origin is always allowed. `-grace` (default 1m) is how long a disconnected player keeps their seat before the server plays their turns, and `-idle` (default 10m) how long a room with nobody present is kept (a connected player counts only while the server is not playing for them). `-max-rooms` and `-max-conns` cap open rooms and WebSockets. `-card-backs` / `SKIPBO_CARD_BACKS_DIR` points at a directory of your own card-back images (a random one per card back shown; see [`docs/deployment.md`](docs/deployment.md#custom-card-backs)). The wire format is in [`docs/protocol.md`](docs/protocol.md).

Observability: logs are JSON on stdout (`log/slog`, level via `-log-level` / `SKIPBO_LOG_LEVEL`: debug, info, warn, error) and carry the room code and seat numbers, never nicknames or tokens. `GET /healthz` returns `{"status":"ok"}`; `/healthz` is unauthenticated. `/metrics` is **off by default**: pass `-metrics-addr 127.0.0.1:9090` (in Docker `-metrics-addr :9090` with `-p 127.0.0.1:9090:9090`; or `SKIPBO_METRICS_ADDR`) to serve Prometheus-format gauges and counters (`skipbo_connections_active`, `skipbo_rooms_active`, and `skipbo_games_active`, `skipbo_games_started_total`, `skipbo_games_finished_total`) on that separate listener. It is never served on the public port; bind it to loopback or a private network, as it is unauthenticated. The three game metrics carry a `game` label (for example `skipbo_games_active{game="skipbo"}`) and list every game the server offers, also at 0, in catalog order; rooms and connections are unlabelled. Logs for a game's start and finish carry the same `game` id.

Frontend (in `web/`, proxies `/ws` and `/healthz` to the Go server on `:8080`, override with `SKIPBO_BACKEND`):

```bash
cd web && npm ci
npm run dev   # Vite dev server with HMR
npm run lint && npm run typecheck && npm test && npm run build
```

End-to-end tests (in `e2e/`, Playwright) open 2–4 browser contexts in one room and play a seeded game to the end, plus reload-mid-game, phone-viewport, reaction, room-rules and turn-timer checks. `make e2e` builds everything and runs them (once: `cd e2e && npm ci && npx playwright install chromium`). To target a running server instead, set `E2E_BASE_URL`; start it with `-seed 1 -stock-size 3 -turn-timeout 2s` so games and turn timers stay short.

CI (`.github/workflows/ci.yml`) runs the Go checks, the frontend checks, a Docker build (no push) and the E2E suite against that image on every PR.

Commit and PR-title conventions and the release process are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Deployment

```bash
docker run -d -p 8080:8080 ghcr.io/claystation/skipbo:latest
```

The image is published with each release; until the first one is out, build it yourself with `docker build -t skipbo .`. Configuration, running behind a TLS-terminating reverse proxy (Caddy and nginx examples, including the WebSocket upgrade) and the release process are in [`docs/deployment.md`](docs/deployment.md).

### Custom card backs

To use your own artwork for the back of the cards, keep the images outside the repo and mount the directory at `/card-backs`:

```bash
docker run -d -p 8080:8080 -v /srv/skipbo/card-backs:/card-backs:ro ghcr.io/claystation/skipbo:latest
```

With Docker Compose, add `volumes: ["./card-backs:/card-backs:ro"]` to the service (there is a commented example in `docker-compose.yml`). Without Docker, run `bin/skipbo -card-backs ./my-backs` or set `SKIPBO_CARD_BACKS_DIR`.

- Supported files: `.png`, `.jpg`, `.jpeg`, `.webp`, `.gif`, `.avif`, `.svg`; portrait, ideally 5:7 like a playing card (images are scaled to cover the card).
- With several images, a random one is picked **each time a card back is shown**, not once per game. With one image, every back uses it. With none (or no mount), the built-in design is used.
- Add or remove images at any time; no restart is needed. Players see the change after reloading the page.
- The files must be readable by the container's non-root user (`chmod a+r`). Symlinks work only if they stay inside the directory.
- The file names are visible to anyone who opens the site.

More detail: [`docs/deployment.md`](docs/deployment.md#custom-card-backs).

## Layout

```
cmd/skipbo             entry point
internal/games/skipbo  pure game engine (no I/O)
internal/room          rooms and lobby
internal/server        HTTP / WebSocket
web/                   frontend (Vite + React + TS)
docs/                  plan, protocol and deployment
e2e/                   Playwright end-to-end tests
```

## License

[MIT](LICENSE)
