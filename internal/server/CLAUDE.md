# internal/server: HTTP and WebSocket plumbing

Thin layer in front of `internal/room`. It owns connections, limits and static files; it knows nothing about game rules. The room layer's rules are in `../room/CLAUDE.md`.

## Connection lifecycle (`client.go`, `server.go`, `hub.go`)

`serveWS`: admit (connection cap, HTTP 503 when full) -> `websocket.Accept` with `OriginPatterns` -> register -> a read loop in the handler goroutine, plus a writer goroutine and a pinger. A `Hub` creates one `Session` per connection; the read loop calls `Session.Handle` one message at a time and `Session.Close` once at the end.

- `Sender.Send` **never blocks**: it queues onto a bounded buffer (`SendBuffer`, default 64), and a client too slow to drain it is dropped. Don't add blocking writes.
- Origin check: a browser's `Origin` must match the `Host` or an entry in `AllowedOrigins` (403 otherwise). Requests without an `Origin` header (non-browser clients) skip the check.
- `Shutdown` refuses new sockets, closes open ones with "going away" and waits for handlers. Keep new goroutines tied to the connection context so it can finish.

## Limits (`config.go`, `limit.go`)

Defaults: 2 KiB messages (larger closes the connection), 10 msg/s with burst 30 per connection, 2000 open sockets. `limiter` is a token bucket and **not safe for concurrent use**; each connection owns one. `withDefaults` repairs zero values that would panic a ticker or refuse every message; extend it when you add a tunable with that failure mode. The documented limits are in `docs/protocol.md`; update both together.

## Decoding

Strict decoding lives in `internal/protocol`: unknown fields, unknown types and absurd indexes are `bad_request`. Don't loosen it here, and don't pass client data to the room layer without it.

## Static files (`static.go`)

Serves the embedded SPA. Extensionless paths fall back to `index.html` so client routes survive a refresh; missing assets still 404. Non-GET/HEAD gets 405. If `web/dist/index.html` is missing (frontend not built) a placeholder page from `placeholder/` is served instead.

## Card backs (`cardbacks.go`)

Opt-in (`Config.CardBacksDir`, flag `-card-backs`): `GET /card-backs/index.json` lists image files and `/card-backs/<name>` serves one, from an operator-mounted directory. Files are opened through `os.Root`, so a symlink may not leave the directory, and only regular files with an image extension are exposed (a FIFO must never be opened). The listing is cached for 2 s because it is unauthenticated. Responses are sandboxed (CSP) and `nosniff` since the files are untrusted.

## Observability (`metrics.go`)

`/healthz` is unauthenticated. `/metrics` is served only by `Server.MetricsHandler()` on the separate `-metrics-addr` listener (off by default), never by `ServeHTTP`; don't put anything sensitive on it. Logs are JSON `slog` with room codes and seat numbers only, **never nicknames or tokens**. Metrics come from `Hub.Stats()`, which every hub must implement. Names keep the `skipbo_` prefix for all games; the three game metrics carry a `game` label.

## Testing

Tests sit beside the code and run with `-race`: `ws_test.go` (real sockets), `abuse_test.go` (limits and hostile input), `limit_test.go`, `rooms_test.go`, `game_test.go`, `rummikub_test.go`, `server_test.go`, `metrics_test.go`, `cardbacks_test.go`. One test: `go test ./internal/server -run TestName -count=1`. Prefer the existing real-socket helpers over mocking the WebSocket library.
