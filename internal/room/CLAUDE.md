# internal/room: rooms, seats and the game

Owns rooms, seats, reconnect tokens and the running game. The HTTP/WebSocket layer in front of it is covered in `../server/CLAUDE.md`.

## The actor model

- **One goroutine per `Room`** (`Room.run`) executes functions from the `cmds` channel. All room state (`members`, `phase`, `game`, timers) is read and written only there. The code below the `---- everything below runs on the room goroutine ----` marker in `room.go` assumes that.
- Get onto the goroutine with `exec(fn)` (waits; returns false if the room stopped) or `post(fn)` (no wait; used by timers). `stop()` is safe from any goroutine. `Manager.mu` guards only the room registry.
- `Session` is one connection's handle. Its methods are called from that connection's single read-loop goroutine; they hand work to the room via `exec`.
- `Sender.Send` **must never block** (the server drops slow clients) and `Close` must not wait for the peer. Test fakes keep that promise too.
- Events are emitted **before** the `game_state` that results from them, in order. `game_state` and `room_state` are built **per recipient** (`ViewFor(seat)`); never broadcast one shared view.
- Every refusal is a `*protocol.Error` from `reject(code, msg)`; engine errors are translated in `moveError` (`play.go`). Don't invent codes here; they live in `internal/protocol` and `docs/protocol.md`.
- Presence: a dropped connection keeps its seat for `GraceTimeout`; after that the seat is `away` and `autoplay` plays for it (first hand card to the first discard pile, or pass). `leave` mid-game forfeits at once and the token stops working. A rejoin replaces the old connection, and stale `out` values are ignored (see the `m.out != out` checks). Keep that when touching lifecycle code.
- Rooms with nobody connected are deleted after `IdleTimeout`; a finished room immediately.
- Tests: `fakeConn` records messages; use short `GraceTimeout` / `IdleTimeout`, and `Config.Seed` / `Config.StockSize` for deterministic short games. Always run with `-race`.
