# internal/room and internal/server

`internal/room` owns rooms, seats, tokens and the game. `internal/server` is the HTTP/WebSocket plumbing in front of it. Both are covered here. Keep this file in sync when either changes.

## internal/room: the actor model

- **One goroutine per `Room`** (`Room.run`) executes functions from the `cmds` channel. All room state (`members`, `phase`, `game`, timers) is read and written only there. The code below the `---- everything below runs on the room goroutine ----` marker in `room.go` assumes that.
- Get onto the goroutine with `exec(fn)` (waits; returns false if the room stopped) or `post(fn)` (no wait; used by timers). `stop()` is safe from any goroutine. `Manager.mu` guards only the room registry.
- `Session` is one connection's handle. Its methods are called from that connection's single read-loop goroutine; they hand work to the room via `exec`.
- `Sender.Send` **must never block** (the server drops slow clients) and `Close` must not wait for the peer. Test fakes keep that promise too.
- Events are emitted **before** the `game_state` that results from them, in order. `game_state` and `room_state` are built **per recipient** (`ViewFor(seat)`); never broadcast one shared view.
- Every refusal is a `*protocol.Error` from `reject(code, msg)`; engine errors are translated in `moveError` (`play.go`). Don't invent codes here; they live in `internal/protocol` and `docs/protocol.md`.
- Presence: a dropped connection keeps its seat for `GraceTimeout`; after that the seat is `away` and `autoplay` plays for it (first hand card to the first discard pile, or pass). `leave` mid-game forfeits at once and the token stops working. A rejoin replaces the old connection, and stale `out` values are ignored (see the `m.out != out` checks). Keep that when touching lifecycle code.
- Rooms with nobody connected are deleted after `IdleTimeout`; a finished room immediately.
- Tests: `fakeConn` records messages; use short `GraceTimeout` / `IdleTimeout`, and `Config.Seed` / `Config.StockSize` for deterministic short games. Always run with `-race`.

## internal/server

- `serveWS`: admit (connection cap, 503) -> Accept with `OriginPatterns` (browser origin must match the Host or `AllowedOrigins`; non-browser clients without an `Origin` header pass) -> register -> a read loop in the handler goroutine, plus a writer goroutine and a pinger.
- Per-connection limits live in `Config` (`DefaultConfig`): 2 KiB messages, 10 msg/s with burst 30 (`limiter`, a token bucket not safe for concurrent use; each connection owns one), a 64-message send buffer. `withDefaults` repairs zero values that would panic a ticker or refuse every message; extend it when you add a tunable with such a failure mode.
- Decoding is strict (`internal/protocol`): unknown fields and types are `bad_request`. Don't loosen it.
- `static.go` serves the embedded SPA; extensionless paths fall back to `index.html` so client routes survive a refresh, and missing assets 404. Without `web/dist/index.html` a placeholder page is served instead.
- `/healthz` and `/metrics` are unauthenticated. Don't add anything sensitive to `/metrics`, and keep log fields to room codes and seat numbers (no nicknames, no tokens).
- Tests: `ws_test.go` (real sockets), `abuse_test.go` (limits and hostile input), `limit_test.go`, `rooms_test.go`, `game_test.go`.
