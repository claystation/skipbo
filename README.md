# Clays Spellen Planeet

A browser-based platform for multiplayer table games with live updates. It has two games, both on the home page:

| Game     | Name on screen         | Players | Address     |
| -------- | ---------------------- | ------- | ----------- |
| Skip-Bo  | Clays SkipBo Paradijs  | 2 to 4  | `/skipbo`   |
| Rummikub | Clays Cijfer Polonaise | 2 to 4  | `/rummikub` |

A Go server (authoritative game engines, WebSocket) plus a React frontend, shipped as a single binary / Docker image. How a game plugs in is in [`docs/PLATFORM.md`](docs/PLATFORM.md).

## Rules summary

### Skip-Bo (Clays SkipBo Paradijs)

- 162 cards: 12 × each number 1–12, plus 18 Skip-Bo wilds.
- Each player has a 30-card stock pile (top face up; the host can pick the **Quick** rules in the lobby for a 15-card stock, kept for rematches), a 5-card hand and 4 personal discard piles. First to empty their stock pile wins.
- Four shared build piles go from 1 up to 12; a wild takes the next number. A completed pile is recycled into the draw pile.
- On your turn, draw to 5, then play cards from your hand, stock top or discard tops onto build piles. End the turn by discarding one hand card. Emptying your hand mid-turn draws 5 more.

### Rummikub (Clays Cijfer Polonaise)

- 106 tiles: numbers 1–13 in four colours, two of each, plus 2 jokers.
- Each player starts with 14 tiles (**Quick** rules: 10). The rest is the face-down pool. First to empty their rack wins.
- A set is a group (3 or 4 tiles with the same number, all different colours) or a run (3 or more consecutive numbers in one colour). A joker stands for any tile.
- On your turn, either play (lay or rearrange sets on the table, adding at least one of your own tiles, and leave every set valid) or draw one tile. With an empty pool you pass instead of drawing.
- Your first play must be new sets from your own rack, worth at least 30 points together.
- If the pool is empty and everyone passes in a row, the lowest rack total wins.

The full rules, with the house choices and scoring, are in [`docs/rummikub.md`](docs/rummikub.md).

## Development

Requires Go 1.24+ and Node 22+ (for the frontend).

```bash
make run     # start the server on :8080 (override with PORT)
make build   # build bin/skipbo
make test    # go test -race on our packages
make lint    # go vet + golangci-lint
```

### Server flags

| Flag            | Variable                 | Default | Meaning                                                                                                                                 |
| --------------- | ------------------------ | ------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `-addr`         | `PORT`                   | `:8080` | Listen address (`bin/skipbo -addr :9000`).                                                                                               |
| `-origins`      | `SKIPBO_ALLOWED_ORIGINS` | none    | Comma-separated extra origin hosts (e.g. `play.example.com,*.example.org`) allowed to open WebSockets. The page's own origin is always allowed. |
| `-log-level`    | `SKIPBO_LOG_LEVEL`       | `info`  | `debug`, `info`, `warn` or `error`.                                                                                                      |
| `-metrics-addr` | `SKIPBO_METRICS_ADDR`    | off     | Serve `/metrics` on this separate listen address.                                                                                        |
| `-card-backs`   | `SKIPBO_CARD_BACKS_DIR`  | none    | Directory of your own card-back images (see [`docs/deployment.md`](docs/deployment.md#custom-card-backs)).                              |
| `-grace`        |                          | `1m`    | How long a disconnected player keeps their seat before the server plays their turns.                                                     |
| `-idle`         |                          | `10m`   | How long a room with nobody present is kept (a connected player counts only while the server is not playing for them).                   |
| `-max-rooms`    |                          | `1000`  | Cap on open rooms (`0` = unlimited).                                                                                                     |
| `-max-conns`    |                          | `2000`  | Cap on open WebSockets (`0` = unlimited).                                                                                                |

Testing only, never in production (flags only, no environment variables):

| Flag             | Meaning                                                                  |
| ---------------- | ------------------------------------------------------------------------ |
| `-seed`          | Fixed shuffle seed for every game (`0` = random).                        |
| `-stock-size`    | Skip-Bo stock pile size, overriding the host's preset (`0` = preset).    |
| `-rummikub-rack` | Rummikub tiles per rack at the deal, overriding the preset (`0` = preset). |
| `-rummikub-meld` | Rummikub opening meld points (`0` = 30).                                 |
| `-turn-timeout`  | Turn length in rooms with the turn timer on (`0` = the game's own).      |

The wire format is in [`docs/protocol.md`](docs/protocol.md).

Observability: logs are JSON on stdout (`log/slog`, level via `-log-level` / `SKIPBO_LOG_LEVEL`: debug, info, warn, error) and carry the room code and seat numbers, never nicknames or tokens. `GET /healthz` returns `{"status":"ok"}`; `/healthz` is unauthenticated. `/metrics` is **off by default**: pass `-metrics-addr 127.0.0.1:9090` (in Docker `-metrics-addr :9090` with `-p 127.0.0.1:9090:9090`; or `SKIPBO_METRICS_ADDR`) to serve Prometheus-format gauges and counters (`skipbo_connections_active`, `skipbo_rooms_active`, and `skipbo_games_active`, `skipbo_games_started_total`, `skipbo_games_finished_total`) on that separate listener. It is never served on the public port; bind it to loopback or a private network, as it is unauthenticated. The three game metrics carry a `game` label (for example `skipbo_games_active{game="skipbo"}`) and list every game the server offers, also at 0, in catalog order; rooms and connections are unlabelled. Logs for a game's start and finish carry the same `game` id.

Frontend (in `web/`, proxies `/ws` and `/healthz` to the Go server on `:8080`, override with `SKIPBO_BACKEND`):

```bash
cd web && npm ci
npm run dev   # Vite dev server with HMR
npm run lint && npm run typecheck && npm test && npm run build
```

End-to-end tests (in `e2e/`, Playwright) open 2–4 browser contexts in one room and play seeded games to the end, plus reload-mid-game, phone-viewport, reaction, room-rules and turn-timer checks. `make e2e` builds everything and runs them (once: `cd e2e && npm ci && npx playwright install chromium`). To target a running server instead, set `E2E_BASE_URL`; start it with the testing flags used in `.github/workflows/ci.yml`, so games and turn timers stay short.

CI (`.github/workflows/ci.yml`) runs the Go checks, the frontend checks, a Docker build (no push) and the E2E suite against that image on every PR.

Commit and PR-title conventions and the release process are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Deployment

```bash
docker run -d -p 8080:8080 ghcr.io/claystation/skipbo:latest
```

The image is published with each release; to build it yourself, run `docker build -t skipbo .`. Configuration, running behind a TLS-terminating reverse proxy (Caddy and nginx examples, including the WebSocket upgrade) and the release process are in [`docs/deployment.md`](docs/deployment.md).

### Custom card backs

To use your own artwork for the back of the Skip-Bo cards, keep the images outside the repo and mount the directory at `/card-backs`:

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
cmd/skipbo               entry point: flags, wiring, shutdown
internal/games           the contract every game implements
internal/games/catalog   the list of games
internal/games/awards    shared award assignment
internal/games/skipbo    Skip-Bo engine (no I/O)
internal/games/rummikub  Rummikub engine (no I/O)
internal/protocol        wire messages
internal/room            rooms and lobby
internal/server          HTTP / WebSocket
web/                     frontend (Vite + React + TS)
web/src/games/<id>       UI of one game (`skipbo`, `rummikub`)
docs/                    platform, development, protocol, rules and deployment
design/                  design notes
e2e/                     Playwright end-to-end tests
```

The repository, binary, image and `SKIPBO_*` variables are still called `skipbo`; see [`docs/PLATFORM.md`](docs/PLATFORM.md#kept-on-purpose).

## License

[MIT](LICENSE)
